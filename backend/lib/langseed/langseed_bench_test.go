package langseed

import (
	"database/sql"
	"io"
	"log"
	"testing"

	"backend/internal/benchdb"
)

var benchLangseedErrorSink error

func benchLangseedNewDB(b *testing.B) *sql.DB {
	b.Helper()

	db := benchdb.New(b)
	prev := log.Writer()
	log.SetOutput(io.Discard)
	b.Cleanup(func() {
		log.SetOutput(prev)
	})
	return db
}

func BenchmarkLangseedRun(b *testing.B) {
	b.Run("первый запуск", func(b *testing.B) {
		db := benchLangseedNewDB(b)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			tx, err := db.Begin()
			if err != nil {
				b.Fatalf("начать транзакцию сброса сида: %v", err)
			}
			if _, err := tx.Exec("DELETE FROM item_localizations"); err != nil {
				_ = tx.Rollback()
				b.Fatalf("очистить item_localizations: %v", err)
			}
			if _, err := tx.Exec("DELETE FROM seeded_languages"); err != nil {
				_ = tx.Rollback()
				b.Fatalf("очистить seeded_languages: %v", err)
			}
			if err := tx.Commit(); err != nil {
				b.Fatalf("зафиксировать сброс сида: %v", err)
			}
			b.StartTimer()

			err = Run(db)
			if err != nil {
				b.Fatalf("Run: %v", err)
			}
			benchLangseedErrorSink = err
		}
	})

	b.Run("повторный запуск", func(b *testing.B) {
		db := benchLangseedNewDB(b)
		if err := Run(db); err != nil {
			b.Fatalf("первичный Run: %v", err)
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := Run(db)
			if err != nil {
				b.Fatalf("Run: %v", err)
			}
			benchLangseedErrorSink = err
		}
	})
}
