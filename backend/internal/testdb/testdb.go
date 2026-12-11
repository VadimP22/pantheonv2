// Package testdb предоставляет тестовую базу данных SQLite в памяти
// с уже применёнными миграциями backend/migrations.
package testdb

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "modernc.org/sqlite"
)

// New открывает SQLite в памяти, применяет все миграции из backend/migrations
// и возвращает готовое к использованию соединение. База закрывается
// автоматически по завершении теста.
//
// База живёт в одном соединении (SetMaxOpenConns(1)), поэтому нельзя
// оставлять незакрытые *sql.Rows или *sql.Tx между запросами: следующий
// запрос заблокируется. Внешние ключи по умолчанию выключены (как и при
// запуске сервера в main.go) — тесту, которому нужны FK/cascade, следует
// выполнить "PRAGMA foreign_keys = ON" первым действием.
func New(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("testdb: открыть sqlite в памяти: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	// In-memory база SQLite существует в пределах одного соединения,
	// поэтому пул ограничивается одной связью.
	db.SetMaxOpenConns(1)

	if err := applyMigrations(db); err != nil {
		t.Fatalf("testdb: применить миграции: %v", err)
	}
	return db
}

// migrationsDir возвращает абсолютный путь к каталогу миграций backend/migrations.
// Путь вычисляется от расположения исходного файла, а не от рабочего каталога
// процесса: go test запускает каждый пакет со своим CWD.
func migrationsDir() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", errors.New("testdb: не удалось определить путь к исходному файлу")
	}

	// backend/internal/testdb/testdb.go -> backend/migrations.
	dir := filepath.Join(filepath.Dir(file), "..", "..", "migrations")
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("testdb: абсолютный путь к миграциям: %w", err)
	}
	return abs, nil
}

// applyMigrations применяет все миграции к базе тем же механизмом, что main.go.
func applyMigrations(db *sql.DB) error {
	dir, err := migrationsDir()
	if err != nil {
		return err
	}

	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		return fmt.Errorf("testdb: драйвер миграций: %w", err)
	}

	sourceURL := "file://" + filepath.ToSlash(dir)
	m, err := migrate.NewWithDatabaseInstance(sourceURL, "sqlite", driver)
	if err != nil {
		return fmt.Errorf("testdb: инициализация миграций: %w", err)
	}

	// m.Close() закрывает переданный *sql.DB (Sqlite.Close -> m.db.Close),
	// поэтому здесь его не вызываем: соединением управляет t.Cleanup в New.
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("testdb: применение миграций: %w", err)
	}
	return nil
}
