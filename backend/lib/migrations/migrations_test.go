package migrations

import (
	"database/sql"
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "modernc.org/sqlite"
)

func TestNewSourceRejectsMissingMigrationsDir(t *testing.T) {
	drv, err := NewSource(embed.FS{})
	if drv != nil {
		t.Fatalf("NewSource вернул драйвер, ожидается nil")
	}
	if err == nil {
		t.Fatal("NewSource: ожидалась ошибка")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("ошибка = %v, ожидается обёрнутая fs.ErrNotExist", err)
	}
}

func TestMigrationsDownUp(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "migrations.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("открыть тестовую БД: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)

	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		t.Fatalf("драйвер миграций: %v", err)
	}

	src, err := NewSource(os.DirFS(filepath.Join("..", "..")))
	if err != nil {
		t.Fatalf("источник миграций: %v", err)
	}

	m, err := migrate.NewWithInstance(SourceName, src, "sqlite", driver)
	if err != nil {
		t.Fatalf("инициализация миграций: %v", err)
	}

	var latest uint
	t.Run("применение всех миграций", func(t *testing.T) {
		if err := m.Up(); err != nil {
			t.Fatalf("up: %v", err)
		}
		version, dirty, err := m.Version()
		if err != nil {
			t.Fatalf("версия после up: %v", err)
		}
		if version == 0 {
			t.Fatal("версия миграций = 0")
		}
		if dirty {
			t.Fatal("база миграций помечена dirty")
		}
		latest = version
	})

	t.Run("откат всех миграций", func(t *testing.T) {
		if latest == 0 {
			t.Fatal("up не выполнен")
		}
		if err := m.Down(); err != nil {
			t.Fatalf("down: %v", err)
		}
		if _, _, err := m.Version(); !errors.Is(err, migrate.ErrNilVersion) {
			t.Fatalf("версия после down: err=%v, ожидается %v", err, migrate.ErrNilVersion)
		}
	})

	t.Run("повторное применение возвращает последнюю версию", func(t *testing.T) {
		if latest == 0 {
			t.Fatal("up не выполнен")
		}
		if err := m.Up(); err != nil {
			t.Fatalf("повторный up: %v", err)
		}
		version, dirty, err := m.Version()
		if err != nil {
			t.Fatalf("версия после повторного up: %v", err)
		}
		if version != latest {
			t.Fatalf("версия = %d, ожидается %d", version, latest)
		}
		if dirty {
			t.Fatal("база миграций помечена dirty после повторного up")
		}

		tables := []string{
			"stockpiles",
			"stockpile_resources",
			"item_localizations",
			"tasks",
			"seeded_languages",
			"projects",
			"project_tasks",
			"users",
			"sessions",
			"task_participants",
			"markdown_files",
			"announcements",
		}
		for _, table := range tables {
			var count int
			if err := db.QueryRow(
				"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", table,
			).Scan(&count); err != nil {
				t.Fatalf("проверить таблицу %q: %v", table, err)
			}
			if count != 1 {
				t.Fatalf("таблица %q отсутствует", table)
			}
		}
	})
}
