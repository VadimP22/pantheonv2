package item_completions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"backend/internal/testdb"
	repo "backend/repository/item_registry"
)

func completionsMigrationsDir(t *testing.T) string {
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

func openCompletionsFileDB(t *testing.T) (string, *sql.DB) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "completions.db")
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("открыть БД: %v", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	t.Cleanup(func() { _ = db.Close() })
	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		t.Fatalf("драйвер миграций: %v", err)
	}
	m, err := migrate.NewWithDatabaseInstance("file://"+filepath.ToSlash(completionsMigrationsDir(t)), "sqlite", driver)
	if err != nil {
		t.Fatalf("инициализация миграций: %v", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("применить миграции: %v", err)
	}
	return path, db
}

func openCompletionsHandle(t *testing.T, path string, busyTimeoutMS int) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", fmt.Sprintf("%s?_pragma=busy_timeout(%d)", path, busyTimeoutMS))
	if err != nil {
		t.Fatalf("открыть дополнительную БД: %v", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestCompletionsUnicodeRuneRanking(t *testing.T) {
	db := testdb.New(t)
	seedItem(t, db, "ru", "demo:cyrillic", "яяяa")
	seedItem(t, db, "ru", "demo:ascii", "zzzzza")
	seedItem(t, db, "ru", "a:zzz", "Совсем другое")
	svc := New(repo.New(db))

	got, err := svc.CompletionsWithNames("A", 10)
	if err != nil {
		t.Fatalf("CompletionsWithNames: %v", err)
	}
	want := []string{"demo:cyrillic", "demo:ascii", "a:zzz"}
	if len(got) != len(want) {
		t.Fatalf("len = %d, ожидается %d: %+v", len(got), len(want), got)
	}
	for i, wantID := range want {
		if got[i].ItemID != wantID {
			t.Fatalf("got[%d].ItemID = %q, ожидается %q (got=%+v)", i, got[i].ItemID, wantID, got)
		}
	}
	if got[0].ItemName != "яяяa" || got[1].ItemName != "zzzzza" || got[2].ItemName != "Совсем другое" {
		t.Fatalf("names = %+v", got)
	}
}

func TestMapRepoError(t *testing.T) {
	wrapped := fmt.Errorf("wrap: %w", repo.ErrConflict)
	if mapped := mapRepoError(wrapped); !errors.Is(mapped, ErrConflict) {
		t.Fatalf("mapRepoError(wrapped conflict) = %v, ожидается ErrConflict", mapped)
	}
	other := errors.New("boom")
	if mapped := mapRepoError(other); mapped != other {
		t.Fatalf("mapRepoError(other) = %v, ожидается исходная ошибка", mapped)
	}
}

func TestCompletionsRegistryBusyReturnsConflict(t *testing.T) {
	path, admin := openCompletionsFileDB(t)
	seedItem(t, admin, "ru", "minecraft:oak_log", "Дубовое брёвно")

	svcDB := openCompletionsHandle(t, path, 0)
	svc := New(repo.New(svcDB))
	lockDB := openCompletionsHandle(t, path, 0)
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

	if _, err := svc.CompletionsWithNames("oak", 10); !errors.Is(err, ErrConflict) {
		t.Fatalf("при занятом реестре: err = %v, ожидается ErrConflict", err)
	}

	if _, err := lockConn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("снять блокировку: %v", err)
	}
	released = true

	got, err := svc.Completions("oak", 10)
	if err != nil {
		t.Fatalf("после снятия блокировки: %v", err)
	}
	if len(got) != 1 || got[0] != "minecraft:oak_log" {
		t.Fatalf("got = %v, ожидается [minecraft:oak_log]", got)
	}
}
