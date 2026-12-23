package tasks

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"modernc.org/sqlite"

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
	calls := 0
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = withTx(db, func(conn *sql.Conn) error {
			calls++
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
	if calls != 1 {
		t.Fatalf("вызовов callback = %d, ожидается 1", calls)
	}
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
	calls := 0
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = withConn(db, func(conn *sql.Conn) error {
			calls++
			panic("read-boom")
		})
	}()
	if calls != 1 {
		t.Fatalf("вызовов callback = %d, ожидается 1", calls)
	}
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

func openTxFileDB(t *testing.T) *sql.DB {
	t.Helper()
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
	return db
}

type txStubConnector struct {
	exec func(query string) error
}

func (c *txStubConnector) Connect(context.Context) (driver.Conn, error) {
	return &txStubConn{exec: c.exec}, nil
}

func (c *txStubConnector) Driver() driver.Driver { return txStubDriver{} }

type txStubDriver struct{}

func (txStubDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("unexpected open")
}

type txStubConn struct {
	exec func(query string) error
}

func (c *txStubConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare")
}

func (c *txStubConn) Close() error { return nil }

func (c *txStubConn) Begin() (driver.Tx, error) {
	return nil, errors.New("unexpected begin")
}

func (c *txStubConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := c.exec(query); err != nil {
		return nil, err
	}
	return driver.RowsAffected(0), nil
}

func openTxStubDB(t *testing.T, exec func(query string) error) *sql.DB {
	t.Helper()
	db := sql.OpenDB(&txStubConnector{exec: exec})
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func testSQLiteBusyError(t *testing.T) error {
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
	if se.Code()&sqliteBaseMask != 5 {
		t.Fatalf("код busy = %d, ожидается база 5", se.Code())
	}
	if !isBusyError(busyErr) {
		t.Fatalf("isBusyError(%v) = false", busyErr)
	}
	return busyErr
}

func testSQLiteMaskedBusyError(t *testing.T) error {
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
	if se.Code() == 5 || se.Code()&sqliteBaseMask != 5 {
		t.Fatalf("ожидался masked busy код, получено %d", se.Code())
	}
	if se.Code() != 517 {
		t.Fatalf("ожидался код 517, получено %d", se.Code())
	}
	return maskedErr
}

func testSQLiteUniqueError(t *testing.T) error {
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

func testSQLitePrimaryKeyError(t *testing.T) error {
	t.Helper()
	db := testdb.New(t)
	if _, err := db.Exec("CREATE TABLE p (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	if _, err := db.Exec("INSERT INTO p (id) VALUES (1)"); err != nil {
		t.Fatalf("вставить первую строку: %v", err)
	}
	_, pkErr := db.Exec("INSERT INTO p (id) VALUES (1)")
	if pkErr == nil {
		t.Fatal("ожидалась ошибка первичного ключа")
	}
	var se *sqlite.Error
	if !errors.As(pkErr, &se) {
		t.Fatalf("ожидалась *sqlite.Error, получено %T: %v", pkErr, pkErr)
	}
	if se.Code() != 1555 {
		t.Fatalf("код primary key = %d, ожидается 1555", se.Code())
	}
	return pkErr
}

func TestWithTxCommitFailureRollsBack(t *testing.T) {
	db := testdb.New(t)
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("включить внешние ключи: %v", err)
	}
	var foreignKeys int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		t.Fatalf("прочитать foreign_keys: %v", err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign_keys = %d, ожидается 1", foreignKeys)
	}
	if _, err := db.Exec("CREATE TABLE parent (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatalf("создать parent: %v", err)
	}
	if _, err := db.Exec(
		`CREATE TABLE child (
			id INTEGER PRIMARY KEY,
			parent_id INTEGER NOT NULL REFERENCES parent(id) DEFERRABLE INITIALLY DEFERRED
		)`,
	); err != nil {
		t.Fatalf("создать child: %v", err)
	}

	calls := 0
	var insertErr error
	err := withTx(db, func(conn *sql.Conn) error {
		calls++
		_, insertErr = conn.ExecContext(context.Background(), "INSERT INTO child (id, parent_id) VALUES (1, 999)")
		return insertErr
	})
	if calls != 1 {
		t.Fatalf("вызовов callback = %d, ожидается 1", calls)
	}
	if insertErr != nil {
		t.Fatalf("INSERT внутри транзакции: %v", insertErr)
	}
	if err == nil {
		t.Fatal("ожидалась ошибка COMMIT")
	}
	if !strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
		t.Fatalf("err = %v, ожидается ошибка FOREIGN KEY на COMMIT", err)
	}
	var se *sqlite.Error
	if !errors.As(err, &se) {
		t.Fatalf("err = %v, ожидается *sqlite.Error", err)
	}
	if se.Code() != 787 {
		t.Fatalf("код ошибки = %d, ожидается 787", se.Code())
	}
	if errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v не должен быть ErrConflict", err)
	}
	if errors.Is(err, errTxState) {
		t.Fatalf("err = %v не должен быть errTxState", err)
	}

	var count int
	if err := withConn(db, func(conn *sql.Conn) error {
		return conn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM child").Scan(&count)
	}); err != nil {
		t.Fatalf("пул после ошибки COMMIT: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк в child = %d, ожидается 0", count)
	}
}

func TestWithTxCommitFailureRollbackFailureReturnsUncertainState(t *testing.T) {
	db := openTxFileDB(t)
	calls := 0
	err := withTx(db, func(conn *sql.Conn) error {
		calls++
		if _, err := conn.ExecContext(context.Background(), "INSERT INTO t (v) VALUES (1)"); err != nil {
			return err
		}
		if _, err := conn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
			return err
		}
		return nil
	})
	if calls != 1 {
		t.Fatalf("вызовов callback = %d, ожидается 1", calls)
	}
	stats := db.Stats()
	if stats.Idle != 0 || stats.InUse != 0 {
		t.Fatalf("после rollback failure и discard ожидается Idle=0 InUse=0, получено Idle=%d InUse=%d", stats.Idle, stats.InUse)
	}
	if !errors.Is(err, errTxState) {
		t.Fatalf("err = %v, ожидается errTxState", err)
	}
	if !strings.Contains(err.Error(), "commit failed after") {
		t.Fatalf("err = %v, ожидается контекст commit failed after", err)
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
}

func TestWithTxPanicRollbackFailureDiscardsConnection(t *testing.T) {
	db := openTxFileDB(t)
	var captured *sql.Conn
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = withTx(db, func(conn *sql.Conn) error {
			captured = conn
			if _, err := conn.ExecContext(context.Background(), "INSERT INTO t (v) VALUES (1)"); err != nil {
				return err
			}
			if _, err := conn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
				return err
			}
			panic("boom-rollback")
		})
	}()
	if recovered != "boom-rollback" {
		t.Fatalf("паника = %v, ожидается boom-rollback", recovered)
	}
	stats := db.Stats()
	if stats.Idle != 0 || stats.InUse != 0 {
		t.Fatalf("после panic+rollback failure и discard ожидается Idle=0 InUse=0, получено Idle=%d InUse=%d", stats.Idle, stats.InUse)
	}
	if captured == nil {
		t.Fatal("соединение не захвачено")
	}
	if err := captured.PingContext(context.Background()); !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("Ping после panic/discard = %v, ожидается sql.ErrConnDone", err)
	}

	var count int
	if err := withConn(db, func(conn *sql.Conn) error {
		return conn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM t").Scan(&count)
	}); err != nil {
		t.Fatalf("пул после panic/discard: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк после panic/discard = %d, ожидается 0", count)
	}
}

func TestWithTxUniqueErrorReturnsConflict(t *testing.T) {
	db := testdb.New(t)
	if _, err := db.Exec("CREATE TABLE uniq_test (v INTEGER UNIQUE)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	if _, err := db.Exec("INSERT INTO uniq_test (v) VALUES (1)"); err != nil {
		t.Fatalf("засеять строку: %v", err)
	}

	calls := 0
	var insertErr error
	err := withTx(db, func(conn *sql.Conn) error {
		calls++
		_, insertErr = conn.ExecContext(context.Background(), "INSERT INTO uniq_test (v) VALUES (1)")
		return insertErr
	})
	if calls != 1 {
		t.Fatalf("вызовов callback = %d, ожидается 1", calls)
	}
	if insertErr == nil {
		t.Fatal("ожидалась unique-ошибка вставки")
	}
	var se *sqlite.Error
	if !errors.As(insertErr, &se) || se.Code() != 2067 {
		t.Fatalf("insertErr = %v, ожидается *sqlite.Error с кодом 2067", insertErr)
	}
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, ожидается ErrConflict", err)
	}
	if errors.Is(err, errTxState) {
		t.Fatalf("err = %v не должен быть errTxState", err)
	}
	if !strings.Contains(err.Error(), "UNIQUE constraint failed") {
		t.Fatalf("err = %v, ожидается UNIQUE constraint failed", err)
	}

	var count, value int
	if err := withConn(db, func(conn *sql.Conn) error {
		return conn.QueryRowContext(context.Background(), "SELECT COUNT(*), COALESCE(MIN(v), 0) FROM uniq_test").Scan(&count, &value)
	}); err != nil {
		t.Fatalf("прочитать таблицу: %v", err)
	}
	if count != 1 || value != 1 {
		t.Fatalf("таблица = (count=%d, value=%d), ожидается (1, 1)", count, value)
	}
}

func TestWithTxRetriesBusyBegin(t *testing.T) {
	busyErr := testSQLiteBusyError(t)
	beginCalls, commitCalls, callbackCalls := 0, 0, 0
	db := openTxStubDB(t, func(query string) error {
		switch query {
		case "BEGIN IMMEDIATE":
			beginCalls++
			if beginCalls == 1 {
				return busyErr
			}
		case "COMMIT":
			commitCalls++
		}
		return nil
	})

	err := withTx(db, func(*sql.Conn) error {
		callbackCalls++
		return nil
	})
	if err != nil {
		t.Fatalf("withTx: %v", err)
	}
	if callbackCalls != 1 {
		t.Fatalf("вызовов callback = %d, ожидается 1", callbackCalls)
	}
	if beginCalls != 2 {
		t.Fatalf("вызовов BEGIN = %d, ожидается 2", beginCalls)
	}
	if commitCalls != 1 {
		t.Fatalf("вызовов COMMIT = %d, ожидается 1", commitCalls)
	}
}

func TestWithTxRetriesBusyCommit(t *testing.T) {
	busyErr := testSQLiteBusyError(t)
	beginCalls, commitCalls, rollbackCalls, callbackCalls := 0, 0, 0, 0
	db := openTxStubDB(t, func(query string) error {
		switch query {
		case "BEGIN IMMEDIATE":
			beginCalls++
		case "COMMIT":
			commitCalls++
			if commitCalls == 1 {
				return busyErr
			}
		case "ROLLBACK":
			rollbackCalls++
		}
		return nil
	})

	err := withTx(db, func(*sql.Conn) error {
		callbackCalls++
		return nil
	})
	if err != nil {
		t.Fatalf("withTx: %v", err)
	}
	if callbackCalls != 2 {
		t.Fatalf("вызовов callback = %d, ожидается 2", callbackCalls)
	}
	if beginCalls != 2 {
		t.Fatalf("вызовов BEGIN = %d, ожидается 2", beginCalls)
	}
	if commitCalls != 2 {
		t.Fatalf("вызовов COMMIT = %d, ожидается 2", commitCalls)
	}
	if rollbackCalls != 1 {
		t.Fatalf("вызовов ROLLBACK = %d, ожидается 1", rollbackCalls)
	}
}

func TestWithTxBusyExhaustionReturnsConflict(t *testing.T) {
	busyErr := testSQLiteBusyError(t)
	beginCalls, callbackCalls := 0, 0
	db := openTxStubDB(t, func(query string) error {
		if query == "BEGIN IMMEDIATE" {
			beginCalls++
			return busyErr
		}
		return nil
	})

	err := withTx(db, func(*sql.Conn) error {
		callbackCalls++
		return nil
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, ожидается ErrConflict", err)
	}
	if errors.Is(err, errTxState) {
		t.Fatalf("err = %v не должен быть errTxState", err)
	}
	if callbackCalls != 0 {
		t.Fatalf("вызовов callback = %d, ожидается 0", callbackCalls)
	}
	if beginCalls != maxAttempts {
		t.Fatalf("вызовов BEGIN = %d, ожидается %d", beginCalls, maxAttempts)
	}
}

func TestWithConnRetriesTransientBusy(t *testing.T) {
	busyErr := testSQLiteBusyError(t)
	for _, tc := range []struct {
		name      string
		busyCount int
		wantCalls int
	}{
		{"одна busy-ошибка", 1, 2},
		{"две busy-ошибки", 2, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := testdb.New(t)
			calls := 0
			err := withConn(db, func(*sql.Conn) error {
				calls++
				if calls <= tc.busyCount {
					return busyErr
				}
				return nil
			})
			if err != nil {
				t.Fatalf("withConn: %v", err)
			}
			if calls != tc.wantCalls {
				t.Fatalf("вызовов callback = %d, ожидается %d", calls, tc.wantCalls)
			}
		})
	}
}

func TestWithConnBusyExhaustionReturnsConflict(t *testing.T) {
	busyErr := testSQLiteBusyError(t)
	db := testdb.New(t)
	calls := 0
	err := withConn(db, func(*sql.Conn) error {
		calls++
		return busyErr
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, ожидается ErrConflict", err)
	}
	if errors.Is(err, errTxState) {
		t.Fatalf("err = %v не должен быть errTxState", err)
	}
	if calls != maxAttempts {
		t.Fatalf("вызовов callback = %d, ожидается %d", calls, maxAttempts)
	}
}

func TestCallbackNonBusyErrorReturnedUnchanged(t *testing.T) {
	sentinel := errors.New("boom")
	t.Run("в withTx", func(t *testing.T) {
		db := testdb.New(t)
		calls := 0
		err := withTx(db, func(*sql.Conn) error {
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
	t.Run("в withConn", func(t *testing.T) {
		db := testdb.New(t)
		calls := 0
		err := withConn(db, func(*sql.Conn) error {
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
}

func TestTxPreludeErrors(t *testing.T) {
	t.Run("закрытая БД в withConn", func(t *testing.T) {
		db := testdb.New(t)
		if err := db.Close(); err != nil {
			t.Fatalf("закрыть БД: %v", err)
		}
		calls := 0
		err := withConn(db, func(*sql.Conn) error {
			calls++
			return nil
		})
		if err == nil {
			t.Fatal("ожидалась ошибка db.Conn")
		}
		if errors.Is(err, ErrConflict) || errors.Is(err, errTxState) {
			t.Fatalf("err = %v не должен быть ErrConflict/errTxState", err)
		}
		if calls != 0 {
			t.Fatalf("вызовов callback = %d, ожидается 0", calls)
		}
	})
	t.Run("закрытая БД в withTx", func(t *testing.T) {
		db := testdb.New(t)
		if err := db.Close(); err != nil {
			t.Fatalf("закрыть БД: %v", err)
		}
		calls := 0
		err := withTx(db, func(*sql.Conn) error {
			calls++
			return nil
		})
		if err == nil {
			t.Fatal("ожидалась ошибка db.Conn")
		}
		if errors.Is(err, ErrConflict) || errors.Is(err, errTxState) {
			t.Fatalf("err = %v не должен быть ErrConflict/errTxState", err)
		}
		if calls != 0 {
			t.Fatalf("вызовов callback = %d, ожидается 0", calls)
		}
	})
}

func TestBackoffBounds(t *testing.T) {
	cases := []struct {
		name    string
		attempt int
		want    time.Duration
	}{
		{"первая ступень", 1, 10 * time.Millisecond},
		{"вторая ступень", 2, 20 * time.Millisecond},
		{"третья ступень", 3, 40 * time.Millisecond},
		{"четвёртая ступень", 4, 80 * time.Millisecond},
		{"первое ограничение", 5, 100 * time.Millisecond},
		{"после ограничения", 6, 100 * time.Millisecond},
		{"большой номер попытки", 100, 100 * time.Millisecond},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := backoff(tc.attempt); got != tc.want {
				t.Fatalf("backoff(%d) = %v, ожидается %v", tc.attempt, got, tc.want)
			}
		})
	}
}

func TestSQLiteErrorClassification(t *testing.T) {
	busyErr := testSQLiteBusyError(t)
	maskedErr := testSQLiteMaskedBusyError(t)
	uniqueErr := testSQLiteUniqueError(t)
	pkErr := testSQLitePrimaryKeyError(t)

	var se *sqlite.Error
	if !errors.As(maskedErr, &se) {
		t.Fatalf("masked error = %T, ожидается *sqlite.Error", maskedErr)
	}
	if se.Code() != 517 || se.Code() == 5 || se.Code()&sqliteBaseMask != 5 {
		t.Fatalf("masked busy код = %d, ожидается 517 с базой 5", se.Code())
	}

	cases := []struct {
		name   string
		err    error
		isBusy bool
		isUniq bool
	}{
		{"busy-ошибка", busyErr, true, false},
		{"обёрнутая busy-ошибка", fmt.Errorf("wrap: %w", busyErr), true, false},
		{"busy-ошибка с расширенными битами", maskedErr, true, false},
		{"unique-ошибка", uniqueErr, false, true},
		{"обёрнутая unique-ошибка", fmt.Errorf("wrap: %w", uniqueErr), false, true},
		{"ошибка первичного ключа", pkErr, false, true},
		{"обычная ошибка", errors.New("boom"), false, false},
		{"отсутствие ошибки", nil, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isBusyError(tc.err); got != tc.isBusy {
				t.Fatalf("isBusyError(%v) = %v, ожидается %v", tc.err, got, tc.isBusy)
			}
			if got := isUniqueError(tc.err); got != tc.isUniq {
				t.Fatalf("isUniqueError(%v) = %v, ожидается %v", tc.err, got, tc.isUniq)
			}
		})
	}
}
