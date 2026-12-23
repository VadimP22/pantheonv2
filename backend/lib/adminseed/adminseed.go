package adminseed

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	defaultNickname = "admin"
	defaultPassword = "admin"
)

func Run(db *sql.DB) error {
	var count int64
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if count > 0 {
		log.Printf("seed admin: users exist, skip")
		return nil
	}

	nickname := os.Getenv("ADMIN_NICKNAME")
	if nickname == "" {
		nickname = defaultNickname
	}
	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		password = defaultPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin admin seed tx: %w", err)
	}
	defer tx.Rollback()

	if err := tx.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if count > 0 {
		log.Printf("seed admin: users exist, skip")
		return nil
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := tx.Exec(
		"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, ?, ?)",
		nickname, string(hash), now,
	); err != nil {
		return fmt.Errorf("insert admin user: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit admin seed tx: %w", err)
	}

	if password == defaultPassword {
		log.Printf("ВНИМАНИЕ: администратор %q использует пароль по умолчанию; задайте ADMIN_PASSWORD", nickname)
	}
	log.Printf("seed admin: создан пользователь %q", nickname)
	return nil
}
