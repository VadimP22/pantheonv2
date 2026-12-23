package markdown_files

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"backend/internal/testdb"
)

func TestConfigureSQLiteConcurrency(t *testing.T) {
	t.Run("файловая БД переходит в WAL", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "config.db")
		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatalf("открыть файловую БД: %v", err)
		}
		t.Cleanup(func() { _ = db.Close() })
		db.SetMaxOpenConns(1)

		if err := ConfigureSQLiteConcurrency(db); err != nil {
			t.Fatalf("ConfigureSQLiteConcurrency: %v", err)
		}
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
		if busyTimeout != 5000 {
			t.Fatalf("busy_timeout = %d, ожидается 5000", busyTimeout)
		}
	})

	t.Run("ошибка на закрытой БД", func(t *testing.T) {
		db := testdb.New(t)
		if err := db.Close(); err != nil {
			t.Fatalf("закрыть БД: %v", err)
		}

		err := ConfigureSQLiteConcurrency(db)
		if err == nil {
			t.Fatal("ConfigureSQLiteConcurrency не вернул ошибку на закрытой БД")
		}
		if !strings.Contains(err.Error(), "enable sqlite WAL") {
			t.Fatalf("неожиданная ошибка ConfigureSQLiteConcurrency: %v", err)
		}
	})
}
