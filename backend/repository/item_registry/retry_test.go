package item_registry

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"modernc.org/sqlite"
)

func captureBusyError(t *testing.T) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "busy.db")
	admin, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("открыть БД: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	if _, err := admin.Exec("CREATE TABLE t (v INTEGER)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}

	lockDB, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("открыть БД блокировки: %v", err)
	}
	t.Cleanup(func() { _ = lockDB.Close() })
	lockConn, err := lockDB.Conn(context.Background())
	if err != nil {
		t.Fatalf("соединение блокировки: %v", err)
	}
	t.Cleanup(func() { _ = lockConn.Close() })
	if _, err := lockConn.ExecContext(context.Background(), "BEGIN EXCLUSIVE"); err != nil {
		t.Fatalf("взять эксклюзивную блокировку: %v", err)
	}

	probe, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(0)")
	if err != nil {
		t.Fatalf("открыть БД пробы: %v", err)
	}
	t.Cleanup(func() { _ = probe.Close() })
	_, busyErr := probe.Exec("INSERT INTO t (v) VALUES (1)")
	if busyErr == nil {
		t.Fatal("ожидалась ошибка SQLITE_BUSY")
	}
	if !isBusyError(busyErr) {
		t.Fatalf("ошибка %v не распознана как busy", busyErr)
	}
	return busyErr
}

func TestRetryBudgetExhaustion(t *testing.T) {
	busy := captureBusyError(t)
	calls := 0
	start := time.Now()
	err := retry(func() error {
		calls++
		return busy
	}, 40*time.Millisecond)
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, ожидается ErrConflict", err)
	}
	if !errors.Is(err, busy) {
		t.Fatalf("err = %v, ожидается сохранённая busy-ошибка в цепочке", err)
	}
	var se *sqlite.Error
	if !errors.As(err, &se) {
		t.Fatalf("err = %v, ожидается *sqlite.Error в цепочке", err)
	}
	if calls < 2 {
		t.Fatalf("calls = %d, ожидается больше 1 (retry должен повторять)", calls)
	}
	if calls > 50 {
		t.Fatalf("calls = %d, ожидается ограниченное число попыток", calls)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("elapsed = %v, ожидается ограниченное время", elapsed)
	}
}

func TestRetrySucceedsAfterTransientBusy(t *testing.T) {
	busy := captureBusyError(t)
	calls := 0
	const failures = 2
	err := retry(func() error {
		calls++
		if calls <= failures {
			return busy
		}
		return nil
	}, 500*time.Millisecond)
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if calls != failures+1 {
		t.Fatalf("calls = %d, ожидается %d", calls, failures+1)
	}
}

func TestRetryReturnsNonBusyImmediately(t *testing.T) {
	other := errors.New("boom")
	calls := 0
	err := retry(func() error {
		calls++
		return other
	}, time.Second)
	if !errors.Is(err, other) {
		t.Fatalf("err = %v, ожидается %v", err, other)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, ожидается 1", calls)
	}
}
