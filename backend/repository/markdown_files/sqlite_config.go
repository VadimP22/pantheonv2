package markdown_files

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"modernc.org/sqlite"
)

func init() {
	sqlite.RegisterConnectionHook(func(conn sqlite.ExecQuerierContext, dsn string) error {
		_, err := conn.ExecContext(context.Background(), "PRAGMA busy_timeout = 5000", nil)
		return err
	})
}

func ConfigureSQLiteConcurrency(db *sql.DB) error {
	var mode string
	if err := db.QueryRow("PRAGMA journal_mode = WAL").Scan(&mode); err != nil {
		return fmt.Errorf("enable sqlite WAL: %w", err)
	}
	switch strings.ToLower(mode) {
	case "wal", "memory":
	default:
		return fmt.Errorf("unexpected sqlite journal_mode %q", mode)
	}
	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		return fmt.Errorf("set sqlite busy_timeout: %w", err)
	}
	return nil
}
