package users

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/benchdb"
	repo "backend/repository/auth"
	svc "backend/services/users"
)

var benchUsersControllerResponseSink *httptest.ResponseRecorder

func benchUsersControllerBaseNow() time.Time {
	return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
}

func benchUsersControllerNewMux(b *testing.B) (*http.ServeMux, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	r := repo.New(db)
	ctrl := New(svc.New(r))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, db
}

func benchUsersControllerSeed(b *testing.B, db *sql.DB, count int) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида пользователей контроллера: %v", err)
	}
	defer tx.Rollback()

	createdAt := benchUsersControllerBaseNow().Format(time.RFC3339)
	for i := 0; i < count; i++ {
		if _, err := tx.Exec(
			"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, ?, ?)",
			fmt.Sprintf("user%d", i+1), "x", createdAt,
		); err != nil {
			b.Fatalf("вставить пользователя %d: %v", i+1, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид пользователей контроллера: %v", err)
	}
}

func BenchmarkUsersControllerCount(b *testing.B) {
	mux, db := benchUsersControllerNewMux(b)
	benchUsersControllerSeed(b, db, 100)
	req := httptest.NewRequest(http.MethodGet, "/api/users/count", nil)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchUsersControllerResponseSink = rec
	}
}
