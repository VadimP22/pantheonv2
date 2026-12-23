package stockpile_resources

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"modernc.org/sqlite"

	"backend/internal/testdb"
)

func serviceSQLiteBusyError(t *testing.T) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "busy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("открыть БД: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec("PRAGMA busy_timeout = 0"); err != nil {
		t.Fatalf("выставить busy_timeout: %v", err)
	}
	if _, err := db.Exec("CREATE TABLE lock_table (v INTEGER)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}

	lockDB, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("открыть lock БД: %v", err)
	}
	lockDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = lockDB.Close() })
	lockConn, err := lockDB.Conn(context.Background())
	if err != nil {
		t.Fatalf("соединение блокировки: %v", err)
	}
	t.Cleanup(func() { _ = lockConn.Close() })
	if _, err := lockConn.ExecContext(context.Background(), "BEGIN EXCLUSIVE"); err != nil {
		t.Fatalf("взять эксклюзивную блокировку: %v", err)
	}

	_, busyErr := db.Exec("INSERT INTO lock_table (v) VALUES (1)")
	if _, err := lockConn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("снять блокировку: %v", err)
	}
	if busyErr == nil {
		t.Fatal("ожидалась busy-ошибка")
	}
	var se *sqlite.Error
	if !errors.As(busyErr, &se) {
		t.Fatalf("ожидалась *sqlite.Error, получено %T: %v", busyErr, busyErr)
	}
	if se.Code()&0xff != 5 {
		t.Fatalf("код busy = %d, ожидается база 5", se.Code())
	}
	if !isSQLiteBusyError(busyErr) {
		t.Fatalf("isSQLiteBusyError(%v) = false", busyErr)
	}
	return busyErr
}

func serviceSQLiteMaskedBusyError(t *testing.T) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "snapshot.db")
	db1, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("открыть первую БД: %v", err)
	}
	db1.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db1.Close() })
	var mode string
	if err := db1.QueryRow("PRAGMA journal_mode = WAL").Scan(&mode); err != nil {
		t.Fatalf("включить WAL: %v", err)
	}
	if strings.ToLower(mode) != "wal" {
		t.Fatalf("journal_mode = %q, ожидается wal", mode)
	}
	if _, err := db1.Exec("CREATE TABLE snapshot_table (v INTEGER)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	if _, err := db1.Exec("INSERT INTO snapshot_table (v) VALUES (1)"); err != nil {
		t.Fatalf("вставить строку: %v", err)
	}

	db2, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("открыть вторую БД: %v", err)
	}
	db2.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db2.Close() })
	reader, err := db2.Conn(context.Background())
	if err != nil {
		t.Fatalf("соединение читателя: %v", err)
	}
	t.Cleanup(func() { _ = reader.Close() })
	if _, err := reader.ExecContext(context.Background(), "BEGIN DEFERRED"); err != nil {
		t.Fatalf("начать чтение: %v", err)
	}
	var v int
	if err := reader.QueryRowContext(context.Background(), "SELECT v FROM snapshot_table").Scan(&v); err != nil {
		t.Fatalf("прочитать снимок: %v", err)
	}
	if _, err := db1.Exec("UPDATE snapshot_table SET v = 2"); err != nil {
		t.Fatalf("записать на первом соединении: %v", err)
	}

	_, maskedErr := reader.ExecContext(context.Background(), "UPDATE snapshot_table SET v = 3")
	_, _ = reader.ExecContext(context.Background(), "ROLLBACK")
	if maskedErr == nil {
		t.Fatal("ожидалась masked busy-ошибка")
	}
	var se *sqlite.Error
	if !errors.As(maskedErr, &se) {
		t.Fatalf("ожидалась *sqlite.Error, получено %T: %v", maskedErr, maskedErr)
	}
	if se.Code() == 5 || se.Code()&0xff != 5 {
		t.Fatalf("ожидался masked busy код, получено %d", se.Code())
	}
	if se.Code() != 517 {
		t.Fatalf("ожидался код 517, получено %d", se.Code())
	}
	return maskedErr
}

func serviceSQLiteUniqueError(t *testing.T) error {
	t.Helper()
	db := testdb.New(t)
	if _, err := db.Exec("CREATE TABLE u (v INTEGER UNIQUE)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	if _, err := db.Exec("INSERT INTO u (v) VALUES (1)"); err != nil {
		t.Fatalf("вставить первую строку: %v", err)
	}
	_, uniqueErr := db.Exec("INSERT INTO u (v) VALUES (1)")
	if uniqueErr == nil {
		t.Fatal("ожидалась unique-ошибка")
	}
	var se *sqlite.Error
	if !errors.As(uniqueErr, &se) {
		t.Fatalf("ожидалась *sqlite.Error, получено %T: %v", uniqueErr, uniqueErr)
	}
	if se.Code() != 2067 {
		t.Fatalf("код unique = %d, ожидается 2067", se.Code())
	}
	return uniqueErr
}

func TestWithRegistryRetry(t *testing.T) {
	t.Run("кратковременная busy-ошибка до успеха", func(t *testing.T) {
		busyErr := serviceSQLiteBusyError(t)
		synctest.Test(t, func(t *testing.T) {
			calls := 0
			start := time.Now()
			err := withRegistryRetry(func() error {
				calls++
				if calls <= 2 {
					return busyErr
				}
				return nil
			})
			elapsed := time.Since(start)
			if err != nil {
				t.Fatalf("withRegistryRetry: %v", err)
			}
			if calls != 3 {
				t.Fatalf("вызовов callback = %d, ожидается 3", calls)
			}
			if elapsed != 30*time.Millisecond {
				t.Fatalf("elapsed = %v, ожидается 30ms", elapsed)
			}
		})
	})

	t.Run("обычная ошибка без повтора", func(t *testing.T) {
		sentinel := errors.New("boom")
		calls := 0
		err := withRegistryRetry(func() error {
			calls++
			return sentinel
		})
		if err != sentinel {
			t.Fatalf("err = %v, ожидается исходная ошибка %v", err, sentinel)
		}
		if calls != 1 {
			t.Fatalf("вызовов callback = %d, ожидается 1", calls)
		}
		if errors.Is(err, ErrConflict) {
			t.Fatalf("err = %v не должен быть ErrConflict", err)
		}
	})

	t.Run("исчерпание попыток", func(t *testing.T) {
		busyErr := serviceSQLiteBusyError(t)
		synctest.Test(t, func(t *testing.T) {
			calls := 0
			start := time.Now()
			err := withRegistryRetry(func() error {
				calls++
				return busyErr
			})
			elapsed := time.Since(start)
			if !errors.Is(err, ErrConflict) {
				t.Fatalf("err = %v, ожидается ErrConflict", err)
			}
			if calls != registryMaxAttempts {
				t.Fatalf("вызовов callback = %d, ожидается %d", calls, registryMaxAttempts)
			}
			if elapsed != 1650*time.Millisecond {
				t.Fatalf("elapsed = %v, ожидается 1650ms", elapsed)
			}
		})
	})

	t.Run("ограничение backoff", func(t *testing.T) {
		busyErr := serviceSQLiteBusyError(t)
		synctest.Test(t, func(t *testing.T) {
			calls := 0
			start := time.Now()
			err := withRegistryRetry(func() error {
				calls++
				if calls <= 5 {
					return busyErr
				}
				return nil
			})
			elapsed := time.Since(start)
			if err != nil {
				t.Fatalf("withRegistryRetry: %v", err)
			}
			if calls != 6 {
				t.Fatalf("вызовов callback = %d, ожидается 6", calls)
			}
			if elapsed != 250*time.Millisecond {
				t.Fatalf("elapsed = %v, ожидается 250ms", elapsed)
			}
		})
	})
}

func TestIsSQLiteBusyError(t *testing.T) {
	busyErr := serviceSQLiteBusyError(t)
	maskedErr := serviceSQLiteMaskedBusyError(t)
	uniqueErr := serviceSQLiteUniqueError(t)

	var se *sqlite.Error
	if !errors.As(maskedErr, &se) {
		t.Fatalf("masked error = %T, ожидается *sqlite.Error", maskedErr)
	}
	if se.Code() == 5 || se.Code()&0xff != 5 || se.Code() != 517 {
		t.Fatalf("masked busy код = %d, ожидается 517 с базой 5", se.Code())
	}

	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"busy-ошибка", busyErr, true},
		{"обёрнутая busy-ошибка", fmt.Errorf("wrap: %w", busyErr), true},
		{"busy-ошибка с расширенными битами", maskedErr, true},
		{"unique-ошибка", uniqueErr, false},
		{"обычная ошибка", errors.New("boom"), false},
		{"отсутствие ошибки", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isSQLiteBusyError(tc.err); got != tc.want {
				t.Fatalf("isSQLiteBusyError(%v) = %v, ожидается %v", tc.err, got, tc.want)
			}
		})
	}
}
