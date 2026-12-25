package stockpiles

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	model "backend/model/stockpiles"
	repo "backend/repository/stockpiles"
)

const testBusyTimeoutMS = 5000

func sqliteTestDSN(path string, busyTimeoutMS int) string {
	return fmt.Sprintf("%s?_pragma=busy_timeout(%d)", path, busyTimeoutMS)
}

func concurrentStockpilesMigrationsDir(t *testing.T) string {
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

func applyConcurrentStockpilesMigrations(t *testing.T, db *sql.DB) {
	t.Helper()
	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		t.Fatalf("драйвер миграций: %v", err)
	}
	sourceURL := "file://" + filepath.ToSlash(concurrentStockpilesMigrationsDir(t))
	m, err := migrate.NewWithDatabaseInstance(sourceURL, "sqlite", driver)
	if err != nil {
		t.Fatalf("инициализация миграций: %v", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("применить миграции: %v", err)
	}
}

func openConcurrentStockpilesDB(t *testing.T) (string, *sql.DB) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "concurrent.db")
	db, err := sql.Open("sqlite", sqliteTestDSN(path, testBusyTimeoutMS))
	if err != nil {
		t.Fatalf("открыть БД: %v", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	t.Cleanup(func() { _ = db.Close() })
	applyConcurrentStockpilesMigrations(t, db)
	return path, db
}

func openConcurrentStockpilesHandle(t *testing.T, path string) *sql.DB {
	t.Helper()
	return openConcurrentStockpilesHandleTimeout(t, path, testBusyTimeoutMS)
}

func openConcurrentStockpilesHandleTimeout(t *testing.T, path string, busyTimeoutMS int) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", sqliteTestDSN(path, busyTimeoutMS))
	if err != nil {
		t.Fatalf("открыть дополнительную БД: %v", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestConcurrentStockpileDeleteAndUpdateFileDB(t *testing.T) {
	path, admin := openConcurrentStockpilesDB(t)
	res, err := admin.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES ('склад', 'overworld', 'minecraft:chest', 0, 0, 0, '')",
	)
	if err != nil {
		t.Fatalf("засеять склад: %v", err)
	}
	spID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id склада: %v", err)
	}
	if _, err := admin.Exec(
		"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
		spID, "minecraft:stone", 3,
	); err != nil {
		t.Fatalf("засеять ресурс: %v", err)
	}
	if _, err := admin.Exec(
		"INSERT INTO tasks (name, icon_item_name, is_checkbox, stockpile_id) VALUES ('задача', 'minecraft:stick', 1, ?)",
		spID,
	); err != nil {
		t.Fatalf("засеять задачу: %v", err)
	}

	const handles = 4
	svcs := make([]*StockpilesService, handles)
	for i := 0; i < handles; i++ {
		svcs[i] = New(repo.New(openConcurrentStockpilesHandle(t, path)))
	}

	var wg sync.WaitGroup
	errs := make(chan error, handles*2)
	start := make(chan struct{})
	for i := 0; i < handles; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			if _, err := svcs[i].Update(spID, model.UpdateStockpileInput{Name: ptr("новое имя")}); err != nil &&
				!errors.Is(err, ErrNotFound) {
				errs <- err
			}
		}(i)
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			if err := svcs[i].Delete(spID); err != nil {
				errs <- err
			}
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("конкурентный Delete/Update склада: %v", err)
	}

	var spDeleted, resourceTotal, resourceDeleted int
	var taskStockpile sql.NullInt64
	if err := admin.QueryRow("SELECT deleted FROM stockpiles WHERE id = ?", spID).Scan(&spDeleted); err != nil {
		t.Fatalf("посчитать склады: %v", err)
	}
	if err := admin.QueryRow("SELECT COUNT(*), COALESCE(SUM(deleted), 0) FROM stockpile_resources WHERE stockpile_id = ?", spID).Scan(&resourceTotal, &resourceDeleted); err != nil {
		t.Fatalf("посчитать ресурсы: %v", err)
	}
	if err := admin.QueryRow("SELECT stockpile_id FROM tasks LIMIT 1").Scan(&taskStockpile); err != nil {
		t.Fatalf("прочитать задачу: %v", err)
	}
	if spDeleted != 1 || resourceDeleted != resourceTotal || taskStockpile.Valid {
		t.Fatalf("spDeleted=%d resourceTotal=%d resourceDeleted=%d taskStockpile=%v", spDeleted, resourceTotal, resourceDeleted, taskStockpile)
	}
}
