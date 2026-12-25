package stockpile_resources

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

	regrepo "backend/repository/item_registry"
	resourcesrepo "backend/repository/stockpile_resources"
	stockpilesrepo "backend/repository/stockpiles"
	svcstockpiles "backend/services/stockpiles"
)

const testBusyTimeoutMS = 5000

func sqliteTestDSN(path string, busyTimeoutMS int) string {
	return fmt.Sprintf("%s?_pragma=busy_timeout(%d)", path, busyTimeoutMS)
}

func concurrentResourcesMigrationsDir(t *testing.T) string {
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

func applyConcurrentResourcesMigrations(t *testing.T, db *sql.DB) {
	t.Helper()
	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		t.Fatalf("драйвер миграций: %v", err)
	}
	sourceURL := "file://" + filepath.ToSlash(concurrentResourcesMigrationsDir(t))
	m, err := migrate.NewWithDatabaseInstance(sourceURL, "sqlite", driver)
	if err != nil {
		t.Fatalf("инициализация миграций: %v", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("применить миграции: %v", err)
	}
}

func openConcurrentResourcesDB(t *testing.T) (string, *sql.DB) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "concurrent.db")
	db, err := sql.Open("sqlite", sqliteTestDSN(path, testBusyTimeoutMS))
	if err != nil {
		t.Fatalf("открыть БД: %v", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	t.Cleanup(func() { _ = db.Close() })
	applyConcurrentResourcesMigrations(t, db)
	return path, db
}

func openConcurrentResourcesHandle(t *testing.T, path string) *sql.DB {
	t.Helper()
	return openConcurrentResourcesHandleTimeout(t, path, testBusyTimeoutMS)
}

func openConcurrentResourcesHandleTimeout(t *testing.T, path string, busyTimeoutMS int) *sql.DB {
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

func newConcurrentResourceService(db *sql.DB) *StockpileResourcesService {
	return New(resourcesrepo.New(db), stockpilesrepo.New(db), regrepo.New(db))
}

func TestConcurrentResourceDepositWithdrawFileDB(t *testing.T) {
	path, admin := openConcurrentResourcesDB(t)
	seedItem(t, admin, "minecraft:stick", "Палка")
	sp := seedStockpile(t, admin)
	const old = "2000-01-01T00:00:00Z"
	if _, err := admin.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
		t.Fatalf("обновить updated_at: %v", err)
	}

	const handles = 4
	svcs := make([]*StockpileResourcesService, handles)
	for i := 0; i < handles; i++ {
		db := openConcurrentResourcesHandle(t, path)
		svcs[i] = newConcurrentResourceService(db)
	}

	const goroutines = 20
	const per = 5
	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := svcs[i%handles].Deposit(sp, "minecraft:stick", per); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("конкурентный Deposit: %v", err)
	}

	rec, err := resourcesrepo.New(admin).GetByStockpileAndItem(sp, "minecraft:stick")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem: %v", err)
	}
	if want := int64(goroutines * per); rec.ItemCount != want {
		t.Fatalf("ItemCount = %d, ожидается %d", rec.ItemCount, want)
	}
	var rows int
	if err := admin.QueryRow(
		"SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?", sp, "minecraft:stick",
	).Scan(&rows); err != nil {
		t.Fatalf("посчитать строки: %v", err)
	}
	if rows != 1 {
		t.Fatalf("строк = %d, ожидается 1", rows)
	}
	var updatedAt string
	if err := admin.QueryRow("SELECT updated_at FROM stockpiles WHERE id = ?", sp).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at: %v", err)
	}
	if updatedAt == old {
		t.Fatal("updated_at склада не обновлён")
	}

	errs = make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i%2 == 0 {
				if err := svcs[i%handles].Withdraw(sp, "minecraft:stick", per); err != nil {
					errs <- err
				}
				return
			}
			if _, err := svcs[i%handles].Deposit(sp, "minecraft:stick", per); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("конкурентный Deposit/Withdraw: %v", err)
	}

	rec, err = resourcesrepo.New(admin).GetByStockpileAndItem(sp, "minecraft:stick")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem после смешанной фазы: %v", err)
	}
	if want := int64(goroutines * per); rec.ItemCount != want {
		t.Fatalf("ItemCount после смешанной фазы = %d, ожидается %d", rec.ItemCount, want)
	}
}

func TestConcurrentResourceDepositSingleRowFileDB(t *testing.T) {
	path, admin := openConcurrentResourcesDB(t)
	seedItem(t, admin, "minecraft:stick", "Палка")
	sp := seedStockpile(t, admin)
	const old = "2000-01-01T00:00:00Z"
	if _, err := admin.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
		t.Fatalf("обновить updated_at: %v", err)
	}

	const handles = 4
	svcs := make([]*StockpileResourcesService, handles)
	for i := 0; i < handles; i++ {
		db := openConcurrentResourcesHandle(t, path)
		svcs[i] = newConcurrentResourceService(db)
	}

	const goroutines = 20
	const per = 3
	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := svcs[i%handles].Deposit(sp, "minecraft:stick", per); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("конкурентный Deposit: %v", err)
	}

	var rows int
	var total int64
	if err := admin.QueryRow(
		"SELECT COUNT(*), COALESCE(SUM(item_count), 0) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?",
		sp, "minecraft:stick",
	).Scan(&rows, &total); err != nil {
		t.Fatalf("прочитать ресурсы: %v", err)
	}
	if rows != 1 {
		t.Fatalf("строк = %d, ожидается 1", rows)
	}
	if want := int64(goroutines * per); total != want {
		t.Fatalf("суммарный item_count = %d, ожидается %d", total, want)
	}
	var updatedAt string
	if err := admin.QueryRow("SELECT updated_at FROM stockpiles WHERE id = ?", sp).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at: %v", err)
	}
	if updatedAt == old {
		t.Fatal("updated_at склада не обновлён")
	}
}

func TestConcurrentStockpileDeleteWithResourceWritesFileDB(t *testing.T) {
	path, admin := openConcurrentResourcesDB(t)
	seedItem(t, admin, "minecraft:stick", "Палка")
	sp := seedStockpile(t, admin)
	if _, err := admin.Exec(
		"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
		sp, "minecraft:stick", 100,
	); err != nil {
		t.Fatalf("засеять ресурс: %v", err)
	}
	res, err := admin.Exec(
		"INSERT INTO tasks (name, icon_item_name, item_id, stockpile_id) VALUES ('задача', 'minecraft:stick', 'minecraft:stick', ?)",
		sp,
	)
	if err != nil {
		t.Fatalf("засеять задачу: %v", err)
	}
	taskID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id задачи: %v", err)
	}

	const handles = 4
	resSvcs := make([]*StockpileResourcesService, handles)
	spSvcs := make([]*svcstockpiles.StockpilesService, handles)
	for i := 0; i < handles; i++ {
		db := openConcurrentResourcesHandle(t, path)
		resSvcs[i] = newConcurrentResourceService(db)
		spSvcs[i] = svcstockpiles.New(stockpilesrepo.New(db))
	}

	const writers = 10
	const loops = 4
	var wg sync.WaitGroup
	errs := make(chan error, writers*loops+handles)
	start := make(chan struct{})
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			for j := 0; j < loops; j++ {
				if _, err := resSvcs[i%handles].Deposit(sp, "minecraft:stick", 1); err != nil {
					errs <- fmt.Errorf("Deposit: %w", err)
				}
			}
		}(i)
	}
	for i := 0; i < handles; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			if err := spSvcs[i].Delete(sp); !errors.Is(err, svcstockpiles.ErrConflict) {
				errs <- fmt.Errorf("Delete: ожидалась ErrConflict, получено %v", err)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("конкурентный Delete/Deposit: %v", err)
	}

	var spRows, resourceRows int
	var resourceCount int64
	var stockpileID sql.NullInt64
	if err := admin.QueryRow("SELECT COUNT(*) FROM stockpiles WHERE id = ?", sp).Scan(&spRows); err != nil {
		t.Fatalf("посчитать склады: %v", err)
	}
	if err := admin.QueryRow(
		"SELECT COUNT(*), COALESCE(SUM(item_count), 0) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?",
		sp, "minecraft:stick",
	).Scan(&resourceRows, &resourceCount); err != nil {
		t.Fatalf("прочитать ресурсы: %v", err)
	}
	if err := admin.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", taskID).Scan(&stockpileID); err != nil {
		t.Fatalf("прочитать задачу: %v", err)
	}
	if spRows != 1 || resourceRows != 1 || resourceCount != 140 || !stockpileID.Valid || stockpileID.Int64 != sp {
		t.Fatalf("spRows=%d resourceRows=%d resourceCount=%d taskStockpile=%v", spRows, resourceRows, resourceCount, stockpileID)
	}
}
