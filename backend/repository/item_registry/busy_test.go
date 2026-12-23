package item_registry

import (
	"context"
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
)

func registryMigrationsDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("не удалось определить путь к тесту")
	}
	abs, err := filepath.Abs(filepath.Join(filepath.Dir(file), "..", "..", "migrations"))
	if err != nil {
		t.Fatalf("вычислить путь миграций: %v", err)
	}
	return abs
}

func applyRegistryMigrations(t *testing.T, db *sql.DB) {
	t.Helper()
	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		t.Fatalf("драйвер миграций: %v", err)
	}
	m, err := migrate.NewWithDatabaseInstance("file://"+filepath.ToSlash(registryMigrationsDir(t)), "sqlite", driver)
	if err != nil {
		t.Fatalf("инициализация миграций: %v", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("применить миграции: %v", err)
	}
}

func openRegistryFileDB(t *testing.T) (string, *sql.DB) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "registry.db")
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("открыть БД: %v", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	t.Cleanup(func() { _ = db.Close() })
	applyRegistryMigrations(t, db)
	return path, db
}

func openRegistryHandle(t *testing.T, path string, busyTimeoutMS int) *sql.DB {
	t.Helper()
	dsn := fmt.Sprintf("%s?_pragma=busy_timeout(%d)", path, busyTimeoutMS)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("открыть дополнительную БД: %v", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestReadsRetryAndReturnConflictWhenBusy(t *testing.T) {
	path, admin := openRegistryFileDB(t)
	seedLocalization(t, admin, "ru", "minecraft:stick", "Палка")

	svcDB := openRegistryHandle(t, path, 0)
	r := New(svcDB)
	lockDB := openRegistryHandle(t, path, 0)
	lockConn, err := lockDB.Conn(context.Background())
	if err != nil {
		t.Fatalf("соединение для блокировки: %v", err)
	}
	defer lockConn.Close()
	if _, err := lockConn.ExecContext(context.Background(), "BEGIN EXCLUSIVE"); err != nil {
		t.Fatalf("взять эксклюзивную блокировку: %v", err)
	}
	released := false
	defer func() {
		if !released {
			_, _ = lockConn.ExecContext(context.Background(), "ROLLBACK")
		}
	}()

	cases := []struct {
		name string
		call func() error
	}{
		{"AllLocalizations", func() error { _, err := r.AllLocalizations(); return err }},
		{"GetByItemID", func() error { _, err := r.GetByItemID("ru", "minecraft:stick"); return err }},
		{"ExistsByItemID", func() error { _, err := r.ExistsByItemID("minecraft:stick"); return err }},
		{"LocalizationsSnapshot", func() error { _, err := r.LocalizationsSnapshot(); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !errors.Is(err, ErrConflict) {
				t.Fatalf("err = %v, ожидается ErrConflict", err)
			}
		})
	}

	if _, err := lockConn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("снять блокировку: %v", err)
	}
	released = true

	items, err := r.AllLocalizations()
	if err != nil || len(items) != 1 {
		t.Fatalf("AllLocalizations после снятия блокировки: items=%v err=%v", items, err)
	}
	if _, err := r.GetByItemID("ru", "minecraft:stick"); err != nil {
		t.Fatalf("GetByItemID после снятия блокировки: %v", err)
	}
	if exists, err := r.ExistsByItemID("minecraft:stick"); err != nil || !exists {
		t.Fatalf("ExistsByItemID после снятия блокировки: exists=%v err=%v", exists, err)
	}
	snap, err := r.LocalizationsSnapshot()
	if err != nil || len(snap) != 1 {
		t.Fatalf("LocalizationsSnapshot после снятия блокировки: snap=%v err=%v", snap, err)
	}
}

func TestLocalizationsSnapshotCachesAndResets(t *testing.T) {
	r, db := newRepo(t)
	seedLocalization(t, db, "ru", "minecraft:stick", "Палка")

	first, err := r.LocalizationsSnapshot()
	if err != nil || len(first) != 1 {
		t.Fatalf("первый снимок: %v err=%v", first, err)
	}
	first[0].ItemName = "изменено"

	seedLocalization(t, db, "ru", "minecraft:stone", "Камень")
	second, err := r.LocalizationsSnapshot()
	if err != nil {
		t.Fatalf("второй снимок: %v", err)
	}
	if len(second) != 1 {
		t.Fatalf("len(second) = %d, ожидается 1 (кэш до сброса)", len(second))
	}
	if second[0].ItemName != "Палка" {
		t.Fatalf("ItemName = %q, ожидается Палка (защитная копия)", second[0].ItemName)
	}

	r.ResetLocalizationsSnapshot()
	third, err := r.LocalizationsSnapshot()
	if err != nil {
		t.Fatalf("снимок после сброса: %v", err)
	}
	if len(third) != 2 {
		t.Fatalf("len(third) = %d, ожидается 2", len(third))
	}
}

func TestLocalizationsSnapshotConcurrent(t *testing.T) {
	r, db := newRepo(t)
	seedLocalization(t, db, "ru", "minecraft:stick", "Палка")
	seedLocalization(t, db, "ru", "minecraft:stone", "Камень")
	seedLocalization(t, db, "en", "minecraft:stick", "Stick")

	const workers = 20
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			items, err := r.LocalizationsSnapshot()
			if err != nil {
				errs <- err
				return
			}
			if len(items) != 3 {
				errs <- fmt.Errorf("len=%d, ожидается 3", len(items))
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("конкурентный снимок: %v", err)
	}
}
