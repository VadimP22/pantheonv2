package tasks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"backend/internal/testdb"
)

func openFileDBWithPragmas(t *testing.T, path string, pragmas ...string) *sql.DB {
	t.Helper()
	values := url.Values{}
	for _, p := range pragmas {
		values.Add("_pragma", p)
	}
	db, err := sql.Open("sqlite", path+"?"+values.Encode())
	if err != nil {
		t.Fatalf("открыть файловую БД: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestBusyTimeoutFromDSNPreserved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "busy.db")
	db := openFileDBWithPragmas(t, path, fmt.Sprintf("busy_timeout(%d)", 1234))

	readTimeout := func(conn *sql.Conn) error {
		var timeout int
		if err := conn.QueryRowContext(context.Background(), "PRAGMA busy_timeout").Scan(&timeout); err != nil {
			return err
		}
		if timeout != 1234 {
			return fmt.Errorf("busy_timeout = %d, ожидается 1234", timeout)
		}
		return nil
	}

	if err := withConn(db, readTimeout); err != nil {
		t.Fatalf("withConn: %v", err)
	}
	if err := withTx(db, readTimeout); err != nil {
		t.Fatalf("withTx: %v", err)
	}
}

func TestWithReadTxKeepsSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snapshot.db")
	db := openFileDBWithPragmas(t, path, "busy_timeout(1000)", "journal_mode(WAL)")
	writer := openFileDBWithPragmas(t, path, "busy_timeout(1000)", "journal_mode(WAL)")

	if _, err := db.Exec("CREATE TABLE snapshot_items (v INTEGER NOT NULL)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	if _, err := db.Exec("INSERT INTO snapshot_items (v) VALUES (1)"); err != nil {
		t.Fatalf("вставить исходную строку: %v", err)
	}

	var first, second int
	err := withReadTx(db, func(conn *sql.Conn) error {
		if err := conn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM snapshot_items").Scan(&first); err != nil {
			return err
		}
		if _, err := writer.Exec("INSERT INTO snapshot_items (v) VALUES (2)"); err != nil {
			return fmt.Errorf("запись из второго соединения: %w", err)
		}
		return conn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM snapshot_items").Scan(&second)
	})
	if err != nil {
		t.Fatalf("withReadTx: %v", err)
	}
	if first != 1 || second != 1 {
		t.Fatalf("снимок изменился внутри read-транзакции: first=%d second=%d", first, second)
	}

	var total int
	if err := db.QueryRow("SELECT COUNT(*) FROM snapshot_items").Scan(&total); err != nil {
		t.Fatalf("прочитать итоговое число: %v", err)
	}
	if total != 2 {
		t.Fatalf("итоговое число строк = %d, ожидается 2", total)
	}
}

func TestWithTxPanicRollsBackAndPoolRemainsUsable(t *testing.T) {
	db := testdb.New(t)
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = withTx(db, func(conn *sql.Conn) error {
			if _, err := conn.ExecContext(
				context.Background(),
				`INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at)
				 VALUES ('склад', 'overworld', 'minecraft:chest', 0, 0, 0, '')`,
			); err != nil {
				return err
			}
			panic("boom")
		})
	}()
	if recovered != "boom" {
		t.Fatalf("паника = %v, ожидается boom", recovered)
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM stockpiles").Scan(&count); err != nil {
		t.Fatalf("посчитать склады: %v", err)
	}
	if count != 0 {
		t.Fatalf("после паники строк = %d, ожидается 0", count)
	}

	if err := withTx(db, func(conn *sql.Conn) error {
		_, err := conn.ExecContext(
			context.Background(),
			`INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at)
			 VALUES ('склад', 'overworld', 'minecraft:chest', 0, 0, 0, '')`,
		)
		return err
	}); err != nil {
		t.Fatalf("повторная транзакция: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM stockpiles").Scan(&count); err != nil {
		t.Fatalf("посчитать склады после повторной транзакции: %v", err)
	}
	if count != 1 {
		t.Fatalf("после повторной транзакции строк = %d, ожидается 1", count)
	}
}

func TestWithConnPanicReleasesConnection(t *testing.T) {
	db := testdb.New(t)
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = withConn(db, func(conn *sql.Conn) error {
			panic("read-boom")
		})
	}()
	if recovered != "read-boom" {
		t.Fatalf("паника = %v, ожидается read-boom", recovered)
	}

	done := make(chan error, 1)
	go func() {
		done <- withConn(db, func(conn *sql.Conn) error {
			var one int
			return conn.QueryRowContext(context.Background(), "SELECT 1").Scan(&one)
		})
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("запрос после паники: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("соединение не освобождено после паники")
	}
}

func TestWithTxRollbackFailureReturnsUncertainState(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "tx.db"))
	if err != nil {
		t.Fatalf("открыть файловую БД: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(2)
	if _, err := db.Exec("CREATE TABLE t (v INTEGER)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}

	calls := 0
	err = withTx(db, func(conn *sql.Conn) error {
		calls++
		if _, err := conn.ExecContext(context.Background(), "INSERT INTO t (v) VALUES (1)"); err != nil {
			return err
		}
		if _, err := conn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
			return err
		}
		return errors.New("boom")
	})
	if calls != 1 {
		t.Fatalf("вызовов callback = %d, ожидается 1", calls)
	}
	if !errors.Is(err, errTxState) {
		t.Fatalf("err = %v, ожидается errTxState", err)
	}
	if errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v не должен быть ErrConflict", err)
	}

	var count int
	if err := withConn(db, func(conn *sql.Conn) error {
		return conn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM t").Scan(&count)
	}); err != nil {
		t.Fatalf("пул после discard: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк после отката = %d, ожидается 0", count)
	}

	if err := withTx(db, func(conn *sql.Conn) error {
		if _, err := conn.ExecContext(context.Background(), "INSERT INTO t (v) VALUES (2)"); err != nil {
			return err
		}
		return conn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM t").Scan(&count)
	}); err != nil {
		t.Fatalf("повторная withTx: %v", err)
	}
	if count != 1 {
		t.Fatalf("строк после повторной вставки = %d, ожидается 1", count)
	}

	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("получить соединение: %v", err)
	}
	discardConn(conn)
	if err := conn.PingContext(context.Background()); !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("Ping после discard = %v, ожидается sql.ErrConnDone", err)
	}
	_ = conn.Close()
	if err := withConn(db, func(conn *sql.Conn) error {
		return conn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM t").Scan(&count)
	}); err != nil {
		t.Fatalf("пул после явного discard: %v", err)
	}
	if count != 1 {
		t.Fatalf("строк после явного discard = %d, ожидается 1", count)
	}
}
