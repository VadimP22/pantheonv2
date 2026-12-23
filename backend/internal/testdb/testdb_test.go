package testdb

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

var upMigrationRe = regexp.MustCompile(`^(\d+)_.*\.up\.sql$`)

func maxMigrationVersion(t *testing.T, dir string) int {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("прочитать каталог миграций: %v", err)
	}

	maxVersion := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		m := upMigrationRe.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		v, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("разобрать версию миграции %q: %v", e.Name(), err)
		}
		if v > maxVersion {
			maxVersion = v
		}
	}
	if maxVersion == 0 {
		t.Fatalf("в каталоге %q не найдено up-миграций", dir)
	}
	return maxVersion
}

func TestNewAppliesMigrations(t *testing.T) {
	db := New(t)

	if got := db.Stats().MaxOpenConnections; got != 1 {
		t.Fatalf("MaxOpenConnections = %d, ожидается 1", got)
	}

	var version int
	var dirty bool
	if err := db.QueryRow("SELECT version, dirty FROM schema_migrations LIMIT 1").Scan(&version, &dirty); err != nil {
		t.Fatalf("прочитать версию миграций: %v", err)
	}
	if dirty {
		t.Fatal("схема миграций помечена как dirty")
	}
	dir, err := migrationsDir()
	if err != nil {
		t.Fatalf("получить каталог миграций: %v", err)
	}
	if want := maxMigrationVersion(t, dir); version != want {
		t.Fatalf("версия миграций = %d, ожидается %d", version, want)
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
			t.Errorf("таблица %q отсутствует", table)
		}
	}
}

func TestNewIsolation(t *testing.T) {
	first := New(t)
	second := New(t)

	if _, err := first.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z) VALUES (?, ?, ?, ?, ?, ?)",
		"склад", "minecraft:overworld", "minecraft:chest", 0.0, 64.0, 0.0,
	); err != nil {
		t.Fatalf("вставить склад: %v", err)
	}

	var firstCount, secondCount int
	if err := first.QueryRow("SELECT COUNT(*) FROM stockpiles").Scan(&firstCount); err != nil {
		t.Fatalf("посчитать склады в первой базе: %v", err)
	}
	if err := second.QueryRow("SELECT COUNT(*) FROM stockpiles").Scan(&secondCount); err != nil {
		t.Fatalf("посчитать склады во второй базе: %v", err)
	}
	if firstCount != 1 || secondCount != 0 {
		t.Fatalf("изоляция нарушена: first=%d second=%d, ожидается 1 и 0", firstCount, secondCount)
	}
}

func TestMigrationsDirResolves(t *testing.T) {
	dir, err := migrationsDir()
	if err != nil {
		t.Fatalf("resolve migrations dir: %v", err)
	}

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("каталог миграций %q недоступен: %v", dir, err)
	}
	if !info.IsDir() {
		t.Fatalf("%q не является каталогом", dir)
	}
	if got, want := filepath.Base(dir), "migrations"; got != want {
		t.Fatalf("имя каталога миграций = %q, ожидается %q", got, want)
	}
	if got, want := filepath.Base(filepath.Dir(dir)), "backend"; got != want {
		t.Fatalf("родительский каталог = %q, ожидается %q", got, want)
	}
	maxMigrationVersion(t, dir)
}

func TestApplyMigrationsIsIdempotent(t *testing.T) {
	db := New(t)

	var versionBefore int
	var dirtyBefore bool
	if err := db.QueryRow("SELECT version, dirty FROM schema_migrations LIMIT 1").Scan(&versionBefore, &dirtyBefore); err != nil {
		t.Fatalf("прочитать версию до повтора: %v", err)
	}
	if dirtyBefore {
		t.Fatal("схема миграций помечена dirty до повтора")
	}

	if err := applyMigrations(db); err != nil {
		t.Fatalf("повторное применение миграций: %v", err)
	}

	var versionAfter int
	var dirtyAfter bool
	if err := db.QueryRow("SELECT version, dirty FROM schema_migrations LIMIT 1").Scan(&versionAfter, &dirtyAfter); err != nil {
		t.Fatalf("прочитать версию после повтора: %v", err)
	}
	if dirtyAfter {
		t.Fatal("схема миграций помечена dirty после повтора")
	}
	if versionAfter != versionBefore {
		t.Fatalf("версия миграций изменилась: %d -> %d", versionBefore, versionAfter)
	}

	dir, err := migrationsDir()
	if err != nil {
		t.Fatalf("получить каталог миграций: %v", err)
	}
	if want := maxMigrationVersion(t, dir); versionAfter != want {
		t.Fatalf("версия миграций = %d, ожидается %d", versionAfter, want)
	}
}
