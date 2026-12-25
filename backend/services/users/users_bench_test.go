package users

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"backend/internal/benchdb"
	authrepo "backend/repository/auth"
)

var benchUsersCountSink int64

func benchUsersBaseNow() time.Time {
	return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
}

func benchUsersNewService(b *testing.B) (*UsersService, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(authrepo.New(db)), db
}

func benchUsersSeed(b *testing.B, db *sql.DB, count int) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида пользователей: %v", err)
	}
	defer tx.Rollback()

	createdAt := benchUsersBaseNow().Format(time.RFC3339)
	for i := 0; i < count; i++ {
		if _, err := tx.Exec(
			"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, ?, ?)",
			fmt.Sprintf("user%d", i+1), "x", createdAt,
		); err != nil {
			b.Fatalf("вставить пользователя %d: %v", i+1, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид пользователей: %v", err)
	}
}

func BenchmarkUsersServiceCount(b *testing.B) {
	svc, db := benchUsersNewService(b)
	benchUsersSeed(b, db, 100)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n, err := svc.Count()
		if err != nil {
			b.Fatalf("Count: %v", err)
		}
		benchUsersCountSink = n
	}
}
