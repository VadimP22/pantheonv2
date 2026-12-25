package stockpile_resources

import (
	"database/sql"
	"math"
	"path/filepath"
	"runtime"
	"strings"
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

			if err := m.Migrate(14); err != nil {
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

			if err := m.Migrate(13); err != nil {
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
			if err := m.Migrate(14); err != nil {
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
	if err := m.Migrate(14); err != nil {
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

type migrationResourceRow struct {
	id          int64
	stockpileID int64
	itemID      string
	count       any
	kind        string
}

type migrationSeedCase struct {
	id   int64
	item string
	seed any
	want int64
}

func migration000015SeedCases() []migrationSeedCase {
	return []migrationSeedCase{
		{id: 10, item: "minecraft:negative", seed: int64(-7), want: 0},
		{id: 11, item: "minecraft:zero", seed: int64(0), want: 0},
		{id: 12, item: "minecraft:normal", seed: int64(42), want: 42},
		{id: 13, item: "minecraft:max", seed: int64(1_000_000_000), want: 1_000_000_000},
		{id: 14, item: "minecraft:over", seed: int64(1_000_000_001), want: 1_000_000_000},
		{id: 15, item: "minecraft:maxint64", seed: int64(math.MaxInt64), want: 1_000_000_000},
		{id: 16, item: "minecraft:real", seed: float64(100.5), want: 100},
		{id: 17, item: "minecraft:real-neg", seed: float64(-0.5), want: 0},
		{id: 18, item: "minecraft:real-over", seed: float64(1_000_000_000.5), want: 1_000_000_000},
		{id: 19, item: "minecraft:real-near", seed: float64(999_999_999.9), want: 999_999_999},
	}
}

func seedMigration000015Cases(t *testing.T, db *sql.DB, sp int64) []migrationSeedCase {
	t.Helper()
	cases := migration000015SeedCases()
	for _, tc := range cases {
		if _, err := db.Exec(
			"INSERT INTO stockpile_resources (id, stockpile_id, item_id, item_count) VALUES (?, ?, ?, ?)",
			tc.id, sp, tc.item, tc.seed,
		); err != nil {
			t.Fatalf("засеять ресурс %q: %v", tc.item, err)
		}
	}
	return cases
}

func readMigrationResourceRows(t *testing.T, db *sql.DB) []migrationResourceRow {
	t.Helper()
	rows, err := db.Query(
		"SELECT id, stockpile_id, item_id, item_count, typeof(item_count) FROM stockpile_resources ORDER BY id",
	)
	if err != nil {
		t.Fatalf("прочитать ресурсы: %v", err)
	}
	defer rows.Close()
	got := make([]migrationResourceRow, 0)
	for rows.Next() {
		var r migrationResourceRow
		if err := rows.Scan(&r.id, &r.stockpileID, &r.itemID, &r.count, &r.kind); err != nil {
			t.Fatalf("просканировать ресурс: %v", err)
		}
		got = append(got, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("итерация ресурсов: %v", err)
	}
	return got
}

func assertMigration000015Rows(t *testing.T, db *sql.DB, sp int64, cases []migrationSeedCase) {
	t.Helper()
	got := readMigrationResourceRows(t, db)
	if len(got) != len(cases) {
		t.Fatalf("строк = %d, ожидается %d: %+v", len(got), len(cases), got)
	}
	for i, tc := range cases {
		row := got[i]
		if row.id != tc.id || row.stockpileID != sp || row.itemID != tc.item {
			t.Fatalf("строка %d = %+v, ожидается id=%d stockpile=%d item=%q", i, row, tc.id, sp, tc.item)
		}
		count, ok := row.count.(int64)
		if !ok || row.kind != "integer" {
			t.Fatalf("ресурс %q: item_count=%v (%T) typeof=%q, ожидается integer", tc.item, row.count, row.count, row.kind)
		}
		if count != tc.want {
			t.Fatalf("ресурс %q: item_count=%d, ожидается %d", tc.item, count, tc.want)
		}
	}
}

func migrationResourceValue(t *testing.T, db *sql.DB, sp int64, item string) (int64, string) {
	t.Helper()
	var raw any
	var kind string
	if err := db.QueryRow(
		"SELECT item_count, typeof(item_count) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?",
		sp, item,
	).Scan(&raw, &kind); err != nil {
		t.Fatalf("прочитать ресурс %q: %v", item, err)
	}
	count, ok := raw.(int64)
	if !ok {
		t.Fatalf("ресурс %q: item_count=%v (%T), ожидается целое", item, raw, raw)
	}
	return count, kind
}

func assertMigration000015Schema(t *testing.T, db *sql.DB, wantCheck bool) {
	t.Helper()
	rows, err := db.Query("PRAGMA table_info(stockpile_resources)")
	if err != nil {
		t.Fatalf("PRAGMA table_info: %v", err)
	}
	type columnInfo struct {
		name    string
		typ     string
		notNull int
		dflt    sql.NullString
		pk      int
	}
	columns := make([]columnInfo, 0)
	for rows.Next() {
		var cid int
		var c columnInfo
		if err := rows.Scan(&cid, &c.name, &c.typ, &c.notNull, &c.dflt, &c.pk); err != nil {
			rows.Close()
			t.Fatalf("просканировать колонку: %v", err)
		}
		columns = append(columns, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatalf("итерация колонок: %v", err)
	}
	want := []columnInfo{
		{name: "id", typ: "INTEGER", notNull: 0, dflt: sql.NullString{}, pk: 1},
		{name: "stockpile_id", typ: "INTEGER", notNull: 1, dflt: sql.NullString{}, pk: 0},
		{name: "item_id", typ: "TEXT", notNull: 1, dflt: sql.NullString{}, pk: 0},
		{name: "item_count", typ: "INTEGER", notNull: 1, dflt: sql.NullString{String: "0", Valid: true}, pk: 0},
	}
	if len(columns) != len(want) {
		t.Fatalf("колонок = %d, ожидается %d: %+v", len(columns), len(want), columns)
	}
	for i := range want {
		if columns[i] != want[i] {
			t.Fatalf("колонка %d = %+v, ожидается %+v", i, columns[i], want[i])
		}
	}

	var tableSQL string
	if err := db.QueryRow(
		"SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'stockpile_resources'",
	).Scan(&tableSQL); err != nil {
		t.Fatalf("прочитать SQL таблицы: %v", err)
	}
	if !strings.Contains(tableSQL, "AUTOINCREMENT") {
		t.Fatalf("в SQL таблицы нет AUTOINCREMENT: %s", tableSQL)
	}
	if strings.Contains(tableSQL, "CHECK") != wantCheck {
		t.Fatalf("наличие CHECK = %v, ожидается %v: %s", strings.Contains(tableSQL, "CHECK"), wantCheck, tableSQL)
	}

	fkRows, err := db.Query("PRAGMA foreign_key_list(stockpile_resources)")
	if err != nil {
		t.Fatalf("PRAGMA foreign_key_list: %v", err)
	}
	fkCount := 0
	fkValid := false
	for fkRows.Next() {
		var id, seq int
		var table, from, to, onUpdate, onDelete, match string
		if err := fkRows.Scan(&id, &seq, &table, &from, &to, &onUpdate, &onDelete, &match); err != nil {
			fkRows.Close()
			t.Fatalf("просканировать внешний ключ: %v", err)
		}
		fkCount++
		if table == "stockpiles" && from == "stockpile_id" && to == "id" && onDelete == "CASCADE" {
			fkValid = true
		}
	}
	fkRows.Close()
	if err := fkRows.Err(); err != nil {
		t.Fatalf("итерация внешних ключей: %v", err)
	}
	if fkCount != 1 || !fkValid {
		t.Fatalf("внешние ключи: count=%d valid=%v, ожидается один stockpile_id -> stockpiles.id ON DELETE CASCADE", fkCount, fkValid)
	}
}

func assertMigration000015IndexExists(t *testing.T, db *sql.DB) {
	t.Helper()
	var count int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'ux_stockpile_resources_stockpile_item' AND tbl_name = 'stockpile_resources'",
	).Scan(&count); err != nil {
		t.Fatalf("проверить уникальный индекс: %v", err)
	}
	if count != 1 {
		t.Fatalf("уникальный индекс не найден: %d", count)
	}
}

func assertMigration000015DefaultAndAutoincrement(t *testing.T, db *sql.DB, sp int64, maxExistingID int64, item string) {
	t.Helper()
	res, err := db.Exec(
		"INSERT INTO stockpile_resources (stockpile_id, item_id) VALUES (?, ?)",
		sp, item,
	)
	if err != nil {
		t.Fatalf("вставить ресурс по умолчанию: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id ресурса по умолчанию: %v", err)
	}
	if id <= maxExistingID {
		t.Fatalf("id = %d, ожидается больше %d", id, maxExistingID)
	}
	count, kind := migrationResourceValue(t, db, sp, item)
	if count != 0 || kind != "integer" {
		t.Fatalf("ресурс по умолчанию: item_count=%d typeof=%q, ожидается 0 integer", count, kind)
	}
}

func assertMigration000015ForeignKeyBehavior(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(
		"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
		int64(999_999), "minecraft:orphan", 1,
	); err == nil {
		t.Fatal("вставка с несуществующим складом должна отклоняться")
	}
	cascadeSp := seedStockpile(t, db, "склад для каскада")
	seedResource(t, db, cascadeSp, "minecraft:cascade", 5)
	if _, err := db.Exec("DELETE FROM stockpiles WHERE id = ?", cascadeSp); err != nil {
		t.Fatalf("удалить склад для каскада: %v", err)
	}
	var count int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ?", cascadeSp,
	).Scan(&count); err != nil {
		t.Fatalf("посчитать ресурсы после каскадного удаления: %v", err)
	}
	if count != 0 {
		t.Fatalf("ресурсов после каскадного удаления = %d, ожидается 0", count)
	}
}

func TestMigration000015ClampsAndEnforcesCheck(t *testing.T) {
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
			if err := m.Migrate(14); err != nil {
				t.Fatalf("up до версии 14: %v", err)
			}
			sp := seedStockpile(t, db, "склад")
			seeds := seedMigration000015Cases(t, db, sp)
			if err := m.Migrate(15); err != nil {
				t.Fatalf("up до версии 15: %v", err)
			}
			version, dirty, err := m.Version()
			if err != nil {
				t.Fatalf("версия после up: %v", err)
			}
			if version != 15 || dirty {
				t.Fatalf("версия = %d dirty=%v, ожидается 15 false", version, dirty)
			}

			assertMigration000015Rows(t, db, sp, seeds)
			assertMigration000015Schema(t, db, true)
			assertMigration000015IndexExists(t, db)
			if _, err := db.Exec(
				"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
				sp, "minecraft:negative", 1,
			); err == nil {
				t.Fatal("вставка дубля после up должна отклоняться")
			}

			assertMigration000015DefaultAndAutoincrement(t, db, sp, 19, "minecraft:default")

			for _, boundary := range []struct {
				item  string
				count int64
			}{
				{item: "minecraft:boundary-zero", count: 0},
				{item: "minecraft:boundary-max", count: 1_000_000_000},
			} {
				if _, err := db.Exec(
					"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
					sp, boundary.item, boundary.count,
				); err != nil {
					t.Fatalf("вставка границы %s=%d: %v", boundary.item, boundary.count, err)
				}
				count, kind := migrationResourceValue(t, db, sp, boundary.item)
				if count != boundary.count || kind != "integer" {
					t.Fatalf("ресурс %q: item_count=%d typeof=%q, ожидается %d integer", boundary.item, count, kind, boundary.count)
				}
			}

			invalid := []struct {
				item  string
				count int64
			}{
				{item: "minecraft:invalid-negative", count: -1},
				{item: "minecraft:invalid-over", count: 1_000_000_001},
				{item: "minecraft:invalid-maxint64", count: math.MaxInt64},
			}
			for _, tc := range invalid {
				if _, err := db.Exec(
					"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
					sp, tc.item, tc.count,
				); err == nil {
					t.Fatalf("вставка %s=%d должна отклоняться CHECK", tc.item, tc.count)
				}
			}

			if tc.foreignKeys {
				assertMigration000015ForeignKeyBehavior(t, db)
			}
		})
	}
}

func TestMigration000015DownRemovesCheckAndPreservesData(t *testing.T) {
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
			if err := m.Migrate(14); err != nil {
				t.Fatalf("up до версии 14: %v", err)
			}
			sp := seedStockpile(t, db, "склад")
			seeds := seedMigration000015Cases(t, db, sp)
			if err := m.Migrate(15); err != nil {
				t.Fatalf("up до версии 15: %v", err)
			}
			if err := m.Migrate(14); err != nil {
				t.Fatalf("down до версии 14: %v", err)
			}
			version, dirty, err := m.Version()
			if err != nil {
				t.Fatalf("версия после down: %v", err)
			}
			if version != 14 || dirty {
				t.Fatalf("версия = %d dirty=%v, ожидается 14 false", version, dirty)
			}

			assertMigration000015Rows(t, db, sp, seeds)
			assertMigration000015Schema(t, db, false)
			assertMigration000015IndexExists(t, db)
			assertMigration000015DefaultAndAutoincrement(t, db, sp, 19, "minecraft:default")

			if _, err := db.Exec(
				"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
				sp, "minecraft:negative", 1,
			); err == nil {
				t.Fatal("после down вставка дубля должна отклоняться уникальным индексом")
			}

			invalid := []struct {
				item  string
				count int64
			}{
				{item: "minecraft:down-negative", count: -1},
				{item: "minecraft:down-over", count: 1_000_000_001},
			}
			for _, tc := range invalid {
				if _, err := db.Exec(
					"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
					sp, tc.item, tc.count,
				); err != nil {
					t.Fatalf("после down вставка %s=%d должна проходить: %v", tc.item, tc.count, err)
				}
			}

			if tc.foreignKeys {
				assertMigration000015ForeignKeyBehavior(t, db)
			}

			if err := m.Migrate(15); err != nil {
				t.Fatalf("повторный up до версии 15: %v", err)
			}
			version, dirty, err = m.Version()
			if err != nil {
				t.Fatalf("версия после повторного up: %v", err)
			}
			if version != 15 || dirty {
				t.Fatalf("версия = %d dirty=%v, ожидается 15 false", version, dirty)
			}
			for _, tc := range invalid {
				count, kind := migrationResourceValue(t, db, sp, tc.item)
				want := int64(0)
				if tc.count > 1_000_000_000 {
					want = 1_000_000_000
				}
				if count != want || kind != "integer" {
					t.Fatalf("после повторного up %s: item_count=%d typeof=%q, ожидается %d integer", tc.item, count, kind, want)
				}
			}
			assertMigration000015Schema(t, db, true)
		})
	}
}

func TestMigration000015EmptyTable(t *testing.T) {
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
			if err := m.Migrate(14); err != nil {
				t.Fatalf("up до версии 14: %v", err)
			}
			if err := m.Migrate(15); err != nil {
				t.Fatalf("up на пустой таблице: %v", err)
			}
			assertMigration000015Schema(t, db, true)
			assertMigration000015IndexExists(t, db)
			if err := m.Migrate(14); err != nil {
				t.Fatalf("down на пустой таблице: %v", err)
			}
			assertMigration000015Schema(t, db, false)
			assertMigration000015IndexExists(t, db)
		})
	}
}
