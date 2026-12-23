package markdown_files

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

func TestSQLiteConcurrencyConfiguration(t *testing.T) {
	t.Run("DSN задаёт WAL и busy_timeout", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "config.db")
		db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(1234)")
		if err != nil {
			t.Fatalf("открыть файловую БД: %v", err)
		}
		t.Cleanup(func() { _ = db.Close() })
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)

		New(db, t.TempDir())

		var mode string
		if err := db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
			t.Fatalf("прочитать journal_mode: %v", err)
		}
		if strings.ToLower(mode) != "wal" {
			t.Fatalf("journal_mode = %q, ожидается wal", mode)
		}
		var busyTimeout int
		if err := db.QueryRow("PRAGMA busy_timeout").Scan(&busyTimeout); err != nil {
			t.Fatalf("прочитать busy_timeout: %v", err)
		}
		if busyTimeout != 1234 {
			t.Fatalf("busy_timeout = %d, ожидается 1234", busyTimeout)
		}
	})

	t.Run("New не переопределяет параметры соединения", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "config.db")
		db, err := sql.Open("sqlite", dbPath+"?_pragma=busy_timeout(1234)")
		if err != nil {
			t.Fatalf("открыть файловую БД: %v", err)
		}
		t.Cleanup(func() { _ = db.Close() })
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)

		New(db, t.TempDir())

		var mode string
		if err := db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
			t.Fatalf("прочитать journal_mode: %v", err)
		}
		if strings.ToLower(mode) == "wal" {
			t.Fatalf("journal_mode = %q, New не должен включать WAL", mode)
		}
		var busyTimeout int
		if err := db.QueryRow("PRAGMA busy_timeout").Scan(&busyTimeout); err != nil {
			t.Fatalf("прочитать busy_timeout: %v", err)
		}
		if busyTimeout != 1234 {
			t.Fatalf("busy_timeout = %d, ожидается 1234", busyTimeout)
		}
	})
}
