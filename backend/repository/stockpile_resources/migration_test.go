package stockpile_resources

import (
	"database/sql"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func migrationTestDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("не удалось определить путь к тесту")
	}
	dir := filepath.Join(filepath.Dir(file), "..", "..", "migrations")
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatalf("вычислить путь миграций: %v", err)
	}
	return abs
}

func openMigrationTestDB(t *testing.T, foreignKeys bool) (*sql.DB, *migrate.Migrate) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "migration.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("открыть тестовую БД: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA foreign_keys = " + map[bool]string{true: "ON", false: "OFF"}[foreignKeys]); err != nil {
		t.Fatalf("установить foreign_keys: %v", err)
	}
	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		t.Fatalf("драйвер миграций: %v", err)
	}
	sourceURL := "file://" + filepath.ToSlash(migrationTestDir(t))
	m, err := migrate.NewWithDatabaseInstance(sourceURL, "sqlite", driver)
	if err != nil {
		t.Fatalf("инициализация миграций: %v", err)
	}
	if err := m.Steps(13); err != nil {
		t.Fatalf("миграции до версии 13: %v", err)
	}
	return db, m
}

func TestMigration000014DeduplicatesAndEnforcesUnique(t *testing.T) {
	cases := []struct {
		name        string
		foreignKeys bool
	}{
		{name: "внешние ключи выключены", foreignKeys: false},
		{name: "внешние ключи включены", foreignKeys: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, m := openMigrationTestDB(t, tc.foreignKeys)
			sp := seedStockpile(t, db, "склад")
			other := seedStockpile(t, db, "другой склад")

			firstA := seedResource(t, db, sp, "minecraft:stone", 5)
			seedResource(t, db, sp, "minecraft:stone", 3)
			seedResource(t, db, sp, "minecraft:stone", 2)
			firstB := seedResource(t, db, other, "minecraft:stick", 7)
			seedResource(t, db, other, "minecraft:stick", 1)
			single := seedResource(t, db, sp, "minecraft:dirt", 4)

			if err := m.Up(); err != nil {
				t.Fatalf("up до версии 14: %v", err)
			}

			type row struct {
				id    int64
				sp    int64
				item  string
				count int64
			}
			rows, err := db.Query("SELECT id, stockpile_id, item_id, item_count FROM stockpile_resources ORDER BY stockpile_id, item_id")
			if err != nil {
				t.Fatalf("прочитать ресурсы: %v", err)
			}
			got := make([]row, 0)
			for rows.Next() {
				var r row
				if err := rows.Scan(&r.id, &r.sp, &r.item, &r.count); err != nil {
					rows.Close()
					t.Fatalf("просканировать ресурс: %v", err)
				}
				got = append(got, r)
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				t.Fatalf("итерация ресурсов: %v", err)
			}

			want := []row{
				{id: single, sp: sp, item: "minecraft:dirt", count: 4},
				{id: firstA, sp: sp, item: "minecraft:stone", count: 10},
				{id: firstB, sp: other, item: "minecraft:stick", count: 8},
			}
			if len(got) != len(want) {
				t.Fatalf("строк после миграции = %d, ожидается %d: %+v", len(got), len(want), got)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("строка %d = %+v, ожидается %+v", i, got[i], want[i])
				}
			}

			if _, err := db.Exec(
				"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
				sp, "minecraft:stone", 99,
			); err == nil {
				t.Fatal("вставка дубля после up должна отклоняться")
			}

			if err := m.Steps(-1); err != nil {
				t.Fatalf("down с версии 14: %v", err)
			}
			if _, err := db.Exec(
				"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
				sp, "minecraft:stone", 99,
			); err != nil {
				t.Fatalf("после down вставка дубля должна работать: %v", err)
			}
			var duplicateID int64
			if err := db.QueryRow(
				"SELECT id FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ? AND item_count = 99",
				sp, "minecraft:stone",
			).Scan(&duplicateID); err != nil {
				t.Fatalf("найти дубль после down: %v", err)
			}
			if _, err := db.Exec("DELETE FROM stockpile_resources WHERE id = ?", duplicateID); err != nil {
				t.Fatalf("удалить дубль перед повторным up: %v", err)
			}
			if err := m.Up(); err != nil {
				t.Fatalf("повторный up до версии 14: %v", err)
			}
			if _, err := db.Exec(
				"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
				sp, "minecraft:stone", 1,
			); err == nil {
				t.Fatal("повторный up должен снова включить уникальность")
			}
		})
	}
}

func TestMigration000014EmptyTable(t *testing.T) {
	db, m := openMigrationTestDB(t, true)
	if err := m.Up(); err != nil {
		t.Fatalf("up на пустой таблице: %v", err)
	}
	var exists int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'ux_stockpile_resources_stockpile_item'",
	).Scan(&exists); err != nil {
		t.Fatalf("проверить индекс: %v", err)
	}
	if exists != 1 {
		t.Fatalf("уникальный индекс не создан: %d", exists)
	}
}
