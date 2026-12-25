package tasks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"modernc.org/sqlite"

	regrepo "backend/repository/item_registry"
	tasksrepo "backend/repository/tasks"
)

type tasksRetryFixture struct {
	svc      *TasksService
	lockDB   *sql.DB
	lockConn *sql.Conn
	locked   bool
}

func newTasksRetryFixture(t *testing.T) *tasksRetryFixture {
	t.Helper()
	path := filepath.Join(t.TempDir(), "registry-retry.db")
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(0)")
	if err != nil {
		t.Fatalf("открыть БД: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`CREATE TABLE item_localizations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		lang TEXT NOT NULL,
		item_id TEXT NOT NULL,
		item_name TEXT NOT NULL
	)`); err != nil {
		t.Fatalf("создать item_localizations: %v", err)
	}
	if _, err := db.Exec(
		"INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', 'minecraft:stick', 'Палка')",
	); err != nil {
		t.Fatalf("засеять предмет: %v", err)
	}

	lockDB, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(0)")
	if err != nil {
		t.Fatalf("открыть БД блокировки: %v", err)
	}
	t.Cleanup(func() { _ = lockDB.Close() })
	lockConn, err := lockDB.Conn(context.Background())
	if err != nil {
		t.Fatalf("соединение блокировки: %v", err)
	}
	t.Cleanup(func() { _ = lockConn.Close() })

	f := &tasksRetryFixture{
		svc:      New(tasksrepo.New(db), nil, regrepo.New(db), nil),
		lockDB:   lockDB,
		lockConn: lockConn,
	}
	t.Cleanup(func() { f.releaseLock(t) })
	return f
}

func (f *tasksRetryFixture) acquireLock(t *testing.T) {
	t.Helper()
	if _, err := f.lockConn.ExecContext(context.Background(), "BEGIN EXCLUSIVE"); err != nil {
		t.Fatalf("взять эксклюзивную блокировку: %v", err)
	}
	f.locked = true
}

func (f *tasksRetryFixture) releaseLock(t *testing.T) {
	t.Helper()
	if !f.locked {
		return
	}
	f.locked = false
	if _, err := f.lockConn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Errorf("снять блокировку: %v", err)
	}
}

func TestMapRegistryError(t *testing.T) {
	wrapped := fmt.Errorf("wrap: %w", regrepo.ErrConflict)
	other := errors.New("boom")

	t.Run("прямой конфликт", func(t *testing.T) {
		mapped := mapRegistryError(regrepo.ErrConflict)
		if !errors.Is(mapped, ErrConflict) {
			t.Fatalf("mapRegistryError(%v) = %v, ожидается ErrConflict", regrepo.ErrConflict, mapped)
		}
		if !errors.Is(mapped, regrepo.ErrConflict) {
			t.Fatalf("mapRegistryError(%v) = %v, ожидается regrepo.ErrConflict в цепочке", regrepo.ErrConflict, mapped)
		}
	})

	t.Run("обёрнутый конфликт", func(t *testing.T) {
		mapped := mapRegistryError(wrapped)
		if !errors.Is(mapped, ErrConflict) {
			t.Fatalf("mapRegistryError(%v) = %v, ожидается ErrConflict", wrapped, mapped)
		}
		if !errors.Is(mapped, regrepo.ErrConflict) {
			t.Fatalf("mapRegistryError(%v) = %v, ожидается regrepo.ErrConflict в цепочке", wrapped, mapped)
		}
	})

	t.Run("обычная ошибка", func(t *testing.T) {
		mapped := mapRegistryError(other)
		if mapped != other {
			t.Fatalf("mapRegistryError(%v) = %v, ожидается исходная ошибка", other, mapped)
		}
		if errors.Is(mapped, ErrConflict) || errors.Is(mapped, ErrInvalidInput) {
			t.Fatalf("mapRegistryError(%v) = %v не должен маппиться в sentinel", other, mapped)
		}
	})
}

func TestEnsureItemExistsRegistryConflictSingleRetry(t *testing.T) {
	f := newTasksRetryFixture(t)
	f.acquireLock(t)

	start := time.Now()
	err := f.svc.ensureItemExists("minecraft:stick")
	elapsed := time.Since(start)

	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, ожидается ErrConflict", err)
	}
	if !errors.Is(err, regrepo.ErrConflict) {
		t.Fatalf("err = %v, ожидается regrepo.ErrConflict в цепочке", err)
	}
	var se *sqlite.Error
	if !errors.As(err, &se) {
		t.Fatalf("err = %v, ожидается *sqlite.Error в цепочке", err)
	}
	if errors.Is(err, ErrInvalidInput) {
		t.Fatalf("err = %v не должен быть ErrInvalidInput", err)
	}
	if elapsed >= 5*time.Second {
		t.Fatalf("elapsed = %v, ожидается один бюджет ретрая реестра без внешнего цикла", elapsed)
	}

	f.releaseLock(t)
	if err := f.svc.ensureItemExists("minecraft:stick"); err != nil {
		t.Fatalf("ensureItemExists после снятия блокировки: %v", err)
	}
}

func TestEnsureItemExistsRegistryTransientBusy(t *testing.T) {
	f := newTasksRetryFixture(t)
	f.acquireLock(t)

	started := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		close(started)
		done <- f.svc.ensureItemExists("minecraft:stick")
	}()
	<-started
	time.Sleep(150 * time.Millisecond)
	select {
	case err := <-done:
		t.Fatalf("вызов завершился под блокировкой: %v", err)
	default:
	}

	f.releaseLock(t)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("ensureItemExists после снятия блокировки: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("операция не завершилась после снятия блокировки")
	}
}
