package task_participants

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	model "backend/model/task_participants"
)

func setShortRetryBudgets(t *testing.T, read, write time.Duration) {
	t.Helper()
	oldRead, oldWrite := readRetryBudget, writeRetryBudget
	readRetryBudget, writeRetryBudget = read, write
	t.Cleanup(func() {
		readRetryBudget, writeRetryBudget = oldRead, oldWrite
	})
}

func captureBusyError(t *testing.T) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "busy.db")
	admin, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("открыть admin БД: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	if _, err := admin.Exec("CREATE TABLE lock_test (v INTEGER)"); err != nil {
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
	_, busyErr := probe.Exec("INSERT INTO lock_test (v) VALUES (1)")
	if _, err := lockConn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("снять блокировку: %v", err)
	}
	if busyErr == nil {
		t.Fatal("ожидалась busy-ошибка SQLite")
	}
	if !isBusyError(busyErr) {
		t.Fatalf("ошибка %v не распознана как busy", busyErr)
	}
	return busyErr
}

func TestRetryBusyBudgetExhaustion(t *testing.T) {
	busy := captureBusyError(t)
	calls := 0
	start := time.Now()
	err := retryBusy(context.Background(), 40*time.Millisecond, func(context.Context) error {
		calls++
		return busy
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, ожидается ErrConflict", err)
	}
	if errors.Is(err, errTxState) || isBusyError(err) {
		t.Fatalf("err = %v не должен быть errTxState/busy", err)
	}
	if calls < 2 {
		t.Fatalf("вызовов = %d, ожидается больше 1", calls)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("elapsed = %v, ожидается ограниченное время", elapsed)
	}
}

func TestRetryBusySucceedsAfterTransientBusy(t *testing.T) {
	busy := captureBusyError(t)
	calls := 0
	err := retryBusy(context.Background(), 500*time.Millisecond, func(context.Context) error {
		calls++
		if calls <= 2 {
			return busy
		}
		return nil
	})
	if err != nil {
		t.Fatalf("retryBusy: %v", err)
	}
	if calls != 3 {
		t.Fatalf("вызовов = %d, ожидается 3", calls)
	}
}

func TestRetryBusyReturnsNonBusyImmediately(t *testing.T) {
	other := errors.New("boom")
	calls := 0
	err := retryBusy(context.Background(), time.Second, func(context.Context) error {
		calls++
		return other
	})
	if !errors.Is(err, other) || errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, ожидается исходная ошибка", err)
	}
	if calls != 1 {
		t.Fatalf("вызовов = %d, ожидается 1", calls)
	}
}

func TestRetryBusyDoesNotRetryTxState(t *testing.T) {
	calls := 0
	txErr := fmt.Errorf("%w: rollback failed", errTxState)
	err := retryBusy(context.Background(), time.Second, func(context.Context) error {
		calls++
		return txErr
	})
	if !errors.Is(err, errTxState) {
		t.Fatalf("err = %v, ожидается errTxState", err)
	}
	if errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v не должен быть ErrConflict", err)
	}
	if calls != 1 {
		t.Fatalf("вызовов = %d, ожидается 1", calls)
	}
}

func TestRetryBusyContextDeadline(t *testing.T) {
	busy := captureBusyError(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	calls := 0
	start := time.Now()
	err := retryBusy(ctx, 5*time.Second, func(context.Context) error {
		calls++
		return busy
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, ожидается ErrConflict", err)
	}
	if errors.Is(err, errTxState) {
		t.Fatalf("err = %v не должен быть errTxState", err)
	}
	if calls < 1 {
		t.Fatal("ожидалась хотя бы одна попытка")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("elapsed = %v, ожидается ограниченное время", elapsed)
	}
}

func TestRunImmediateTxRollbackFailureReturnsUncertainState(t *testing.T) {
	work, _, _ := newFileDB(t, 4)
	if _, err := work.Exec("CREATE TABLE tx_test_table (v INTEGER)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	r := New(work)
	var captured *sql.Conn
	err := r.runImmediateTxWithRetry(context.Background(), func(ctx context.Context, conn *sql.Conn) error {
		captured = conn
		if _, err := conn.ExecContext(ctx, "INSERT INTO tx_test_table (v) VALUES (1)"); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, "ROLLBACK"); err != nil {
			return err
		}
		return errors.New("boom")
	})
	if !errors.Is(err, errTxState) {
		t.Fatalf("err = %v, ожидается errTxState", err)
	}
	if errors.Is(err, ErrConflict) || isBusyError(err) {
		t.Fatalf("err = %v не должен быть ErrConflict/busy", err)
	}
	stats := work.Stats()
	if stats.Idle != 0 || stats.InUse != 0 {
		t.Fatalf("после discard ожидается Idle=0 InUse=0, получено Idle=%d InUse=%d", stats.Idle, stats.InUse)
	}
	if captured == nil {
		t.Fatal("соединение не захвачено")
	}
	if err := captured.PingContext(context.Background()); !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("Ping после discard = %v, ожидается sql.ErrConnDone", err)
	}
	var count int
	if err := work.QueryRow("SELECT COUNT(*) FROM tx_test_table").Scan(&count); err != nil || count != 0 {
		t.Fatalf("строк после отката = %d (err=%v), ожидается 0", count, err)
	}
	if err := r.runImmediateTxWithRetry(context.Background(), func(ctx context.Context, conn *sql.Conn) error {
		_, err := conn.ExecContext(ctx, "INSERT INTO tx_test_table (v) VALUES (2)")
		return err
	}); err != nil {
		t.Fatalf("runImmediateTxWithRetry после discard: %v", err)
	}
	if err := work.QueryRow("SELECT COUNT(*) FROM tx_test_table").Scan(&count); err != nil || count != 1 {
		t.Fatalf("строк после новой вставки = %d (err=%v), ожидается 1", count, err)
	}
}

func TestRunImmediateTxCommitFailureRollsBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fk_tx.db")
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(50)")
	if err != nil {
		t.Fatalf("открыть БД: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	applyFileMigrations(t, db)
	if _, err := db.Exec("CREATE TABLE tx_parent (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatalf("создать parent: %v", err)
	}
	if _, err := db.Exec(
		`CREATE TABLE tx_child (
			id INTEGER PRIMARY KEY,
			parent_id INTEGER NOT NULL REFERENCES tx_parent(id) DEFERRABLE INITIALLY DEFERRED
		)`,
	); err != nil {
		t.Fatalf("создать child: %v", err)
	}
	var foreignKeys int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys); err != nil || foreignKeys != 1 {
		t.Fatalf("foreign_keys = %d (err=%v), ожидается 1", foreignKeys, err)
	}
	r := New(db)
	var insertErr error
	err = r.runImmediateTxWithRetry(context.Background(), func(ctx context.Context, conn *sql.Conn) error {
		_, insertErr = conn.ExecContext(ctx, "INSERT INTO tx_child (id, parent_id) VALUES (1, 999)")
		return insertErr
	})
	if insertErr != nil {
		t.Fatalf("INSERT внутри транзакции: %v", insertErr)
	}
	if err == nil || !strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
		t.Fatalf("err = %v, ожидается ошибка FOREIGN KEY на COMMIT", err)
	}
	if errors.Is(err, errTxState) || errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v не должен быть errTxState/ErrConflict", err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM tx_child").Scan(&count); err != nil || count != 0 {
		t.Fatalf("строк в child = %d (err=%v), ожидается 0", count, err)
	}
}

func TestRunImmediateTxCommitFailureRollbackFailureReturnsUncertainState(t *testing.T) {
	work, _, _ := newFileDB(t, 4)
	if _, err := work.Exec("CREATE TABLE tx_test_table (v INTEGER)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	r := New(work)
	var captured *sql.Conn
	err := r.runImmediateTxWithRetry(context.Background(), func(ctx context.Context, conn *sql.Conn) error {
		captured = conn
		if _, err := conn.ExecContext(ctx, "INSERT INTO tx_test_table (v) VALUES (1)"); err != nil {
			return err
		}
		_, err := conn.ExecContext(ctx, "ROLLBACK")
		return err
	})
	if !errors.Is(err, errTxState) {
		t.Fatalf("err = %v, ожидается errTxState", err)
	}
	if errors.Is(err, ErrConflict) || isBusyError(err) {
		t.Fatalf("err = %v не должен быть ErrConflict/busy", err)
	}
	stats := work.Stats()
	if stats.Idle != 0 || stats.InUse != 0 {
		t.Fatalf("после discard ожидается Idle=0 InUse=0, получено Idle=%d InUse=%d", stats.Idle, stats.InUse)
	}
	if captured == nil {
		t.Fatal("соединение не захвачено")
	}
	if err := captured.PingContext(context.Background()); !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("Ping после discard = %v, ожидается sql.ErrConnDone", err)
	}
	var count int
	if err := work.QueryRow("SELECT COUNT(*) FROM tx_test_table").Scan(&count); err != nil || count != 0 {
		t.Fatalf("строк после discard = %d (err=%v), ожидается 0", count, err)
	}
}

func TestRunImmediateTxPanicRollsBack(t *testing.T) {
	work, _, _ := newFileDB(t, 4)
	if _, err := work.Exec("CREATE TABLE tx_test_table (v INTEGER)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	r := New(work)
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = r.runImmediateTxWithRetry(context.Background(), func(ctx context.Context, conn *sql.Conn) error {
			if _, err := conn.ExecContext(ctx, "INSERT INTO tx_test_table (v) VALUES (1)"); err != nil {
				return err
			}
			panic("boom")
		})
	}()
	if recovered != "boom" {
		t.Fatalf("паника = %v, ожидается boom", recovered)
	}
	var count int
	if err := work.QueryRow("SELECT COUNT(*) FROM tx_test_table").Scan(&count); err != nil || count != 0 {
		t.Fatalf("строк после паники = %d (err=%v), ожидается 0", count, err)
	}
	if err := r.runImmediateTxWithRetry(context.Background(), func(ctx context.Context, conn *sql.Conn) error {
		_, err := conn.ExecContext(ctx, "INSERT INTO tx_test_table (v) VALUES (2)")
		return err
	}); err != nil {
		t.Fatalf("повторная транзакция: %v", err)
	}
}

func TestRunImmediateTxPanicRollbackFailureDiscardsConnection(t *testing.T) {
	work, _, _ := newFileDB(t, 4)
	if _, err := work.Exec("CREATE TABLE tx_test_table (v INTEGER)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	r := New(work)
	var captured *sql.Conn
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = r.runImmediateTxWithRetry(context.Background(), func(ctx context.Context, conn *sql.Conn) error {
			captured = conn
			if _, err := conn.ExecContext(ctx, "INSERT INTO tx_test_table (v) VALUES (1)"); err != nil {
				return err
			}
			if _, err := conn.ExecContext(ctx, "ROLLBACK"); err != nil {
				return err
			}
			panic("boom-rollback")
		})
	}()
	if recovered != "boom-rollback" {
		t.Fatalf("паника = %v, ожидается boom-rollback", recovered)
	}
	stats := work.Stats()
	if stats.Idle != 0 || stats.InUse != 0 {
		t.Fatalf("после discard ожидается Idle=0 InUse=0, получено Idle=%d InUse=%d", stats.Idle, stats.InUse)
	}
	if captured == nil {
		t.Fatal("соединение не захвачено")
	}
	if err := captured.PingContext(context.Background()); !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("Ping после discard = %v, ожидается sql.ErrConnDone", err)
	}
	var count int
	if err := work.QueryRow("SELECT COUNT(*) FROM tx_test_table").Scan(&count); err != nil || count != 0 {
		t.Fatalf("строк после panic/discard = %d (err=%v), ожидается 0", count, err)
	}
}

type participantsStubConnector struct {
	exec func(query string) error
}

func (c *participantsStubConnector) Connect(context.Context) (driver.Conn, error) {
	return &participantsStubConn{exec: c.exec}, nil
}

func (c *participantsStubConnector) Driver() driver.Driver { return participantsStubDriver{} }

type participantsStubDriver struct{}

func (participantsStubDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("unexpected open")
}

type participantsStubConn struct {
	exec func(query string) error
}

func (c *participantsStubConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare")
}

func (c *participantsStubConn) Close() error { return nil }

func (c *participantsStubConn) Begin() (driver.Tx, error) {
	return nil, errors.New("unexpected begin")
}

func (c *participantsStubConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := c.exec(query); err != nil {
		return nil, err
	}
	return driver.RowsAffected(0), nil
}

func openParticipantsStubDB(t *testing.T, exec func(query string) error) *sql.DB {
	t.Helper()
	db := sql.OpenDB(&participantsStubConnector{exec: exec})
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestRunImmediateTxRetriesBusyBegin(t *testing.T) {
	setShortRetryBudgets(t, 100*time.Millisecond, 100*time.Millisecond)
	busyErr := captureBusyError(t)
	beginCalls, commitCalls, callbackCalls := 0, 0, 0
	db := openParticipantsStubDB(t, func(query string) error {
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
	r := New(db)
	err := r.runImmediateTxWithRetry(context.Background(), func(context.Context, *sql.Conn) error {
		callbackCalls++
		return nil
	})
	if err != nil {
		t.Fatalf("runImmediateTxWithRetry: %v", err)
	}
	if callbackCalls != 1 || beginCalls != 2 || commitCalls != 1 {
		t.Fatalf("calls: callback=%d begin=%d commit=%d", callbackCalls, beginCalls, commitCalls)
	}
}

func TestRunImmediateTxRetriesBusyCommit(t *testing.T) {
	setShortRetryBudgets(t, 100*time.Millisecond, 100*time.Millisecond)
	busyErr := captureBusyError(t)
	beginCalls, commitCalls, rollbackCalls, callbackCalls := 0, 0, 0, 0
	db := openParticipantsStubDB(t, func(query string) error {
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
	r := New(db)
	err := r.runImmediateTxWithRetry(context.Background(), func(context.Context, *sql.Conn) error {
		callbackCalls++
		return nil
	})
	if err != nil {
		t.Fatalf("runImmediateTxWithRetry: %v", err)
	}
	if callbackCalls != 2 || beginCalls != 2 || commitCalls != 2 || rollbackCalls != 1 {
		t.Fatalf("calls: callback=%d begin=%d commit=%d rollback=%d", callbackCalls, beginCalls, commitCalls, rollbackCalls)
	}
}

func TestRunImmediateTxBusyExhaustion(t *testing.T) {
	setShortRetryBudgets(t, 40*time.Millisecond, 40*time.Millisecond)
	busyErr := captureBusyError(t)
	beginCalls, callbackCalls := 0, 0
	db := openParticipantsStubDB(t, func(query string) error {
		if query == "BEGIN IMMEDIATE" {
			beginCalls++
			return busyErr
		}
		return nil
	})
	r := New(db)
	err := r.runImmediateTxWithRetry(context.Background(), func(context.Context, *sql.Conn) error {
		callbackCalls++
		return nil
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, ожидается ErrConflict", err)
	}
	if errors.Is(err, errTxState) || isBusyError(err) {
		t.Fatalf("err = %v не должен быть errTxState/busy", err)
	}
	if callbackCalls != 0 || beginCalls < 2 {
		t.Fatalf("calls: callback=%d begin=%d", callbackCalls, beginCalls)
	}
}

func TestRunImmediateTxCommitRollbackFailureNotRetried(t *testing.T) {
	setShortRetryBudgets(t, 100*time.Millisecond, 100*time.Millisecond)
	commitErr := errors.New("commit failed")
	rollbackErr := errors.New("rollback failed")
	beginCalls, callbackCalls := 0, 0
	db := openParticipantsStubDB(t, func(query string) error {
		switch query {
		case "BEGIN IMMEDIATE":
			beginCalls++
		case "COMMIT":
			return commitErr
		case "ROLLBACK":
			return rollbackErr
		}
		return nil
	})
	r := New(db)
	err := r.runImmediateTxWithRetry(context.Background(), func(context.Context, *sql.Conn) error {
		callbackCalls++
		return nil
	})
	if !errors.Is(err, errTxState) {
		t.Fatalf("err = %v, ожидается errTxState", err)
	}
	if errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v не должен быть ErrConflict", err)
	}
	if beginCalls != 1 || callbackCalls != 1 {
		t.Fatalf("calls: begin=%d callback=%d, ожидается 1 и 1", beginCalls, callbackCalls)
	}
}

func TestRunImmediateTxContextDeadline(t *testing.T) {
	oldWrite := writeRetryBudget
	writeRetryBudget = 5 * time.Second
	t.Cleanup(func() { writeRetryBudget = oldWrite })
	busyErr := captureBusyError(t)
	beginCalls := 0
	db := openParticipantsStubDB(t, func(query string) error {
		if query == "BEGIN IMMEDIATE" {
			beginCalls++
			return busyErr
		}
		return nil
	})
	r := New(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := r.runImmediateTxWithRetry(ctx, func(context.Context, *sql.Conn) error {
		return nil
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, ожидается ErrConflict", err)
	}
	if beginCalls < 1 {
		t.Fatal("ожидалась хотя бы одна попытка")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("elapsed = %v, ожидается ограниченное время", elapsed)
	}
}

func TestFileBackedForeignKeysAndPool(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fk_pool.db")
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(50)")
	if err != nil {
		t.Fatalf("открыть файловую БД: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	applyFileMigrations(t, db)

	for i := 0; i < 2; i++ {
		conn, err := db.Conn(context.Background())
		if err != nil {
			t.Fatalf("Conn %d: %v", i, err)
		}
		var fk int
		if err := conn.QueryRowContext(context.Background(), "PRAGMA foreign_keys").Scan(&fk); err != nil {
			_ = conn.Close()
			t.Fatalf("PRAGMA foreign_keys на соединении %d: %v", i, err)
		}
		_ = conn.Close()
		if fk != 1 {
			t.Fatalf("foreign_keys на соединении %d = %d, ожидается 1", i, fk)
		}
	}

	r := New(db)
	taskID := seedTask(t, db)
	userID := seedUser(t, db, "fk-user")

	if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
		t.Fatalf("Add с реальными родителями: %v", err)
	}
	if err := r.Add(model.Participant{TaskID: taskID, UserID: 999}); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("Add с отсутствующим пользователем: %v, ожидается ErrUserNotFound", err)
	}
	if err := r.Add(model.Participant{TaskID: 999, UserID: userID}); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("Add с отсутствующей задачей: %v, ожидается ErrTaskNotFound", err)
	}
	_, fkErr := db.Exec("INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", taskID, 999)
	if fkErr == nil || !strings.Contains(fkErr.Error(), "FOREIGN KEY constraint failed") {
		t.Fatalf("прямая FK-вставка: %v, ожидается FOREIGN KEY constraint failed", fkErr)
	}

	if _, err := db.Exec("CREATE TABLE tx_test_table (v INTEGER)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	var captured *sql.Conn
	err = r.runImmediateTxWithRetry(context.Background(), func(ctx context.Context, conn *sql.Conn) error {
		captured = conn
		if _, err := conn.ExecContext(ctx, "INSERT INTO tx_test_table (v) VALUES (1)"); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, "ROLLBACK"); err != nil {
			return err
		}
		return errors.New("boom")
	})
	if !errors.Is(err, errTxState) {
		t.Fatalf("rollback failure err = %v, ожидается errTxState", err)
	}
	if captured == nil {
		t.Fatal("соединение не захвачено")
	}
	if err := captured.PingContext(context.Background()); !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("Ping после discard = %v, ожидается sql.ErrConnDone", err)
	}

	conn1, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("Conn 1 после discard: %v", err)
	}
	conn2, err := db.Conn(context.Background())
	if err != nil {
		_ = conn1.Close()
		t.Fatalf("Conn 2 после discard: %v", err)
	}
	for i, conn := range []*sql.Conn{conn1, conn2} {
		var fk int
		if err := conn.QueryRowContext(context.Background(), "PRAGMA foreign_keys").Scan(&fk); err != nil {
			t.Fatalf("PRAGMA foreign_keys после discard на соединении %d: %v", i, err)
		}
		if fk != 1 {
			t.Fatalf("foreign_keys после discard на соединении %d = %d, ожидается 1", i, fk)
		}
	}
	_ = conn1.Close()
	_ = conn2.Close()

	if err := r.Add(model.Participant{TaskID: taskID, UserID: 999}); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("Add после discard с отсутствующим пользователем: %v, ожидается ErrUserNotFound", err)
	}
	if n := countRows(t, db, taskID); n != 1 {
		t.Fatalf("строк участия = %d, ожидается 1", n)
	}
}
