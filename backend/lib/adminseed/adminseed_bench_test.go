package adminseed

import (
	"database/sql"
	"io"
	"log"
	"testing"
	"time"

	"backend/internal/benchdb"
)

var benchAdminseedErrorSink error

func benchAdminseedNewDB(b *testing.B) *sql.DB {
	b.Helper()

	db := benchdb.New(b)
	prev := log.Writer()
	log.SetOutput(io.Discard)
	b.Cleanup(func() {
		log.SetOutput(prev)
	})
	b.Setenv("ADMIN_NICKNAME", "root")
	b.Setenv("ADMIN_PASSWORD", "s3cret")
	return db
}

func BenchmarkAdminseedRun(b *testing.B) {
	b.Run("пустая таблица пользователей", func(b *testing.B) {
		db := benchAdminseedNewDB(b)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			tx, err := db.Begin()
			if err != nil {
				b.Fatalf("начать транзакцию сброса пользователей: %v", err)
			}
			if _, err := tx.Exec("DELETE FROM users"); err != nil {
				_ = tx.Rollback()
				b.Fatalf("очистить users: %v", err)
			}
			if err := tx.Commit(); err != nil {
				b.Fatalf("зафиксировать сброс пользователей: %v", err)
			}
			b.StartTimer()

			err = Run(db)
			if err != nil {
				b.Fatalf("Run: %v", err)
			}
			benchAdminseedErrorSink = err
		}
	})

	b.Run("пользователи уже существуют", func(b *testing.B) {
		db := benchAdminseedNewDB(b)

		tx, err := db.Begin()
		if err != nil {
			b.Fatalf("начать транзакцию сида пользователя: %v", err)
		}
		if _, err := tx.Exec(
			"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, ?, ?)",
			"existing", "x", time.Now().UTC().Format(time.RFC3339),
		); err != nil {
			_ = tx.Rollback()
			b.Fatalf("вставить пользователя: %v", err)
		}
		if err := tx.Commit(); err != nil {
			b.Fatalf("зафиксировать сид пользователя: %v", err)
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := Run(db)
			if err != nil {
				b.Fatalf("Run: %v", err)
			}
			benchAdminseedErrorSink = err
		}
	})
}
