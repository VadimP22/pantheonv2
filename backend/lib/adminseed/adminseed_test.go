package adminseed

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"backend/internal/testdb"
)

func countUsers(t *testing.T, db *sql.DB) int {
	t.Helper()

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("посчитать пользователей: %v", err)
	}
	return count
}

func TestRunSeedsFromEnv(t *testing.T) {
	t.Setenv("ADMIN_NICKNAME", "root")
	t.Setenv("ADMIN_PASSWORD", "s3cret")

	db := testdb.New(t)
	if err := Run(db); err != nil {
		t.Fatalf("Run: %v", err)
	}

	if got := countUsers(t, db); got != 1 {
		t.Fatalf("пользователей = %d, ожидается 1", got)
	}

	var nickname, hash, createdAt string
	if err := db.QueryRow(
		"SELECT nickname, password_hash, created_at FROM users",
	).Scan(&nickname, &hash, &createdAt); err != nil {
		t.Fatalf("прочитать администратора: %v", err)
	}
	if nickname != "root" {
		t.Fatalf("nickname = %q, ожидается root", nickname)
	}
	if hash == "s3cret" || !strings.HasPrefix(hash, "$2") {
		t.Fatalf("пароль не захеширован bcrypt: %q", hash)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("s3cret")); err != nil {
		t.Fatalf("хэш не соответствует паролю: %v", err)
	}
	if _, err := time.Parse(time.RFC3339, createdAt); err != nil {
		t.Fatalf("created_at = %q не RFC3339: %v", createdAt, err)
	}
}

func TestRunUsesDefaults(t *testing.T) {
	t.Setenv("ADMIN_NICKNAME", "")
	t.Setenv("ADMIN_PASSWORD", "")

	db := testdb.New(t)
	if err := Run(db); err != nil {
		t.Fatalf("Run: %v", err)
	}

	if got := countUsers(t, db); got != 1 {
		t.Fatalf("пользователей = %d, ожидается 1", got)
	}

	var nickname, hash string
	if err := db.QueryRow(
		"SELECT nickname, password_hash FROM users",
	).Scan(&nickname, &hash); err != nil {
		t.Fatalf("прочитать администратора: %v", err)
	}
	if nickname != "admin" {
		t.Fatalf("nickname = %q, ожидается admin", nickname)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("admin")); err != nil {
		t.Fatalf("хэш не соответствует паролю admin: %v", err)
	}
}

func TestRunSkipsWhenUsersExist(t *testing.T) {
	db := testdb.New(t)

	createdAt := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.Exec(
		"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, ?, ?)",
		"existing", "x", createdAt,
	); err != nil {
		t.Fatalf("подготовить пользователя: %v", err)
	}

	t.Setenv("ADMIN_NICKNAME", "other")
	t.Setenv("ADMIN_PASSWORD", "other")

	if err := Run(db); err != nil {
		t.Fatalf("Run: %v", err)
	}

	if got := countUsers(t, db); got != 1 {
		t.Fatalf("пользователей = %d, ожидается 1", got)
	}

	var nickname string
	if err := db.QueryRow("SELECT nickname FROM users").Scan(&nickname); err != nil {
		t.Fatalf("прочитать пользователя: %v", err)
	}
	if nickname != "existing" {
		t.Fatalf("nickname = %q, ожидается existing", nickname)
	}
}

func TestRunTwice(t *testing.T) {
	t.Setenv("ADMIN_NICKNAME", "root")
	t.Setenv("ADMIN_PASSWORD", "s3cret")

	db := testdb.New(t)

	if err := Run(db); err != nil {
		t.Fatalf("первый Run: %v", err)
	}
	if err := Run(db); err != nil {
		t.Fatalf("второй Run: %v", err)
	}

	if got := countUsers(t, db); got != 1 {
		t.Fatalf("пользователей = %d, ожидается 1", got)
	}

	var nickname string
	if err := db.QueryRow("SELECT nickname FROM users").Scan(&nickname); err != nil {
		t.Fatalf("прочитать пользователя: %v", err)
	}
	if nickname != "root" {
		t.Fatalf("nickname = %q, ожидается root", nickname)
	}
}

func TestRunRejectsPasswordLongerThanBcryptLimit(t *testing.T) {
	t.Setenv("ADMIN_NICKNAME", "root")
	t.Setenv("ADMIN_PASSWORD", strings.Repeat("a", 73))

	db := testdb.New(t)
	err := Run(db)
	if err == nil {
		t.Fatal("Run: ожидалась ошибка bcrypt")
	}
	if !errors.Is(err, bcrypt.ErrPasswordTooLong) {
		t.Fatalf("ошибка = %v, ожидается bcrypt.ErrPasswordTooLong", err)
	}
	if got := countUsers(t, db); got != 0 {
		t.Fatalf("пользователей = %d, ожидается 0", got)
	}
}
