// Package adminseed создаёт администратора при первом старте, если таблица
// users пуста. Учётные данные берутся из ADMIN_NICKNAME/ADMIN_PASSWORD.
package adminseed

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Учётные данные администратора по умолчанию.
const (
	defaultNickname = "admin"
	defaultPassword = "admin"
)

// Run засеивает администратора, если в таблице users нет ни одной записи.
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

	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.Exec(
		"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, ?, ?)",
		nickname, string(hash), now,
	); err != nil {
		return fmt.Errorf("insert admin user: %w", err)
	}

	log.Printf("seed admin: создан пользователь %q", nickname)
	return nil
}
