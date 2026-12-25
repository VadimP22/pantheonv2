package projects

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	model "backend/model/projects"
)

func setShortRetryBudgets(t *testing.T, read, write time.Duration) {
	t.Helper()
	oldRead, oldWrite := readRetryBudget, writeRetryBudget
	readRetryBudget, writeRetryBudget = read, write
	t.Cleanup(func() {
		readRetryBudget, writeRetryBudget = oldRead, oldWrite
	})
}

func openPragmaFileDB(t *testing.T, path string, pragmas ...string) *sql.DB {
	t.Helper()
	values := url.Values{}
	for _, p := range pragmas {
		values.Add("_pragma", p)
	}
	db, err := sql.Open("sqlite", path+"?"+values.Encode())
	if err != nil {
		t.Fatalf("открыть файловую sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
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
	if !isBusySQLiteError(busyErr) {
		t.Fatalf("ошибка %v не распознана как busy", busyErr)
	}
	return busyErr
}

func TestRetryBudgetExhaustion(t *testing.T) {
	busy := captureBusyError(t)
	calls := 0
	start := time.Now()
	err := retry(context.Background(), 40*time.Millisecond, func(context.Context) error {
		calls++
		return busy
	})
	if !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("err = %v, ожидается ErrConcurrentUpdate", err)
	}
	if errors.Is(err, errTxState) {
		t.Fatalf("err = %v не должен быть errTxState", err)
	}
	if calls < 2 {
		t.Fatalf("вызовов = %d, ожидается больше 1", calls)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("elapsed = %v, ожидается ограниченное время", elapsed)
	}
}

func TestRetrySucceedsAfterTransientBusy(t *testing.T) {
	busy := captureBusyError(t)
	calls := 0
	err := retry(context.Background(), 500*time.Millisecond, func(context.Context) error {
		calls++
		if calls <= 2 {
			return busy
		}
		return nil
	})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if calls != 3 {
		t.Fatalf("вызовов = %d, ожидается 3", calls)
	}
}

func TestRetryReturnsNonBusyImmediately(t *testing.T) {
	other := errors.New("boom")
	calls := 0
	err := retry(context.Background(), time.Second, func(context.Context) error {
		calls++
		return other
	})
	if !errors.Is(err, other) || errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("err = %v, ожидается исходная ошибка", err)
	}
	if calls != 1 {
		t.Fatalf("вызовов = %d, ожидается 1", calls)
	}
}

func TestRetryContextDeadline(t *testing.T) {
	busy := captureBusyError(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	calls := 0
	start := time.Now()
	err := retry(ctx, 5*time.Second, func(context.Context) error {
		calls++
		return busy
	})
	if !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("err = %v, ожидается ErrConcurrentUpdate", err)
	}
	if calls < 1 {
		t.Fatal("ожидалась хотя бы одна попытка")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("elapsed = %v, ожидается ограниченное время", elapsed)
	}
}

func TestRetryDoesNotRetryTxState(t *testing.T) {
	calls := 0
	txErr := fmt.Errorf("%w: rollback failed", errTxState)
	err := retry(context.Background(), time.Second, func(context.Context) error {
		calls++
		return txErr
	})
	if !errors.Is(err, errTxState) {
		t.Fatalf("err = %v, ожидается errTxState", err)
	}
	if errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("err = %v не должен быть ErrConcurrentUpdate", err)
	}
	if calls != 1 {
		t.Fatalf("вызовов = %d, ожидается 1", calls)
	}
}

func TestListPagedWithTotal(t *testing.T) {
	r, _ := newRepo(t)
	createProject(t, r, "Стройка")
	createProject(t, r, "Добыча ресурсов")
	createProject(t, r, "Alpha_Beta")

	items, total, err := r.ListPagedWithTotal(2, 0, "")
	if err != nil {
		t.Fatalf("ListPagedWithTotal: %v", err)
	}
	if total != 3 || len(items) != 2 {
		t.Fatalf("total = %d, len = %d, ожидается 3 и 2", total, len(items))
	}

	items, total, err = r.ListPagedWithTotal(2, 2, "")
	if err != nil {
		t.Fatalf("ListPagedWithTotal вторая страница: %v", err)
	}
	if total != 3 || len(items) != 1 {
		t.Fatalf("total = %d, len = %d, ожидается 3 и 1", total, len(items))
	}

	items, total, err = r.ListPagedWithTotal(10, 0, "стройка")
	if err != nil {
		t.Fatalf("ListPagedWithTotal фильтр: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].Name != "Стройка" {
		t.Fatalf("фильтр: total = %d, items = %v", total, names(items))
	}

	items, total, err = r.ListPagedWithTotal(10, 0, "нет-такого")
	if err != nil {
		t.Fatalf("ListPagedWithTotal пустой результат: %v", err)
	}
	if total != 0 || items == nil || len(items) != 0 {
		t.Fatalf("пустой результат: total = %d, items = %v", total, items)
	}

	items, total, err = r.ListPagedWithTotal(2, 10, "")
	if err != nil {
		t.Fatalf("ListPagedWithTotal за пределами: %v", err)
	}
	if total != 3 || items == nil || len(items) != 0 {
		t.Fatalf("за пределами: total = %d, items = %v", total, items)
	}
}

func TestListPagedWithTotalClosedDB(t *testing.T) {
	r, db := newRepo(t)
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	items, total, err := r.ListPagedWithTotal(10, 0, "")
	if err == nil {
		t.Fatal("ожидалась ошибка закрытой БД")
	}
	if items != nil || total != 0 {
		t.Fatalf("items = %v, total = %d, ожидались nil и 0", items, total)
	}
	if errors.Is(err, ErrConcurrentUpdate) || errors.Is(err, errTxState) {
		t.Fatalf("err = %v не должна быть конфликтом/errTxState", err)
	}
}

func TestCreateWithVersionClosedDBDoesNotMutateInput(t *testing.T) {
	r, db := newRepo(t)
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	updatedAt := time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC)
	in := model.CreateProjectInput{ID: 77, Name: "Проект", Priority: 1, UpdatedAt: updatedAt}
	if _, err := r.CreateWithVersion(&in); err == nil {
		t.Fatal("ожидалась ошибка закрытой БД")
	}
	if in.ID != 77 || !in.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("вход изменён при ошибке: ID=%d UpdatedAt=%v", in.ID, in.UpdatedAt)
	}
}

func TestListPagedWithTotalSingleConnection(t *testing.T) {
	r, db := newRepo(t)
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	for _, name := range []string{"Первый", "Второй", "Третий"} {
		createProject(t, r, name)
	}
	items, total, err := r.ListPagedWithTotal(2, 0, "")
	if err != nil {
		t.Fatalf("ListPagedWithTotal: %v", err)
	}
	if total != 3 || len(items) != 2 {
		t.Fatalf("total = %d, len = %d, ожидается 3 и 2", total, len(items))
	}
}

func TestWithReadSnapshotKeepsSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snapshot.db")
	db := openPragmaFileDB(t, path, "journal_mode(WAL)", "busy_timeout(5000)")
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	applyTestMigrations(t, db)
	writer := openPragmaFileDB(t, path, "journal_mode(WAL)", "busy_timeout(5000)")
	r := New(db)
	createProject(t, r, "Исходный")

	var firstCount, secondCount int64
	err := withReadSnapshot(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM projects").Scan(&firstCount); err != nil {
			return err
		}
		if _, err := writer.Exec(
			"INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES ('Новый', '', '', 1, '')",
		); err != nil {
			return fmt.Errorf("запись из второго соединения: %w", err)
		}
		return conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM projects").Scan(&secondCount)
	})
	if err != nil {
		t.Fatalf("withReadSnapshot: %v", err)
	}
	if firstCount != 1 || secondCount != 1 {
		t.Fatalf("снимок изменился внутри транзакции: first=%d second=%d", firstCount, secondCount)
	}

	var afterCount int64
	if err := db.QueryRow("SELECT COUNT(*) FROM projects").Scan(&afterCount); err != nil {
		t.Fatalf("прочитать после снимка: %v", err)
	}
	if afterCount != 2 {
		t.Fatalf("после снимка count = %d, ожидается 2", afterCount)
	}
}

func TestListPagedWithTotalConsistentUnderConcurrentWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "concurrent.db")
	db := openPragmaFileDB(t, path, "journal_mode(WAL)", "busy_timeout(5000)")
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	applyTestMigrations(t, db)
	r := New(db)
	createProject(t, r, "Старт")

	start := make(chan struct{})
	var wg sync.WaitGroup
	writerErr := make(chan error, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 30; i++ {
			in := model.CreateProjectInput{
				Name:     fmt.Sprintf("Проект %02d", i),
				IconID:   "minecraft:chest",
				Priority: 1,
			}
			if err := r.Create(&in); err != nil {
				writerErr <- err
				return
			}
		}
		writerErr <- nil
	}()

	close(start)
	for i := 0; i < 40; i++ {
		items, total, err := r.ListPagedWithTotal(2, 0, "")
		if err != nil {
			t.Fatalf("ListPagedWithTotal итерация %d: %v", i, err)
		}
		if items == nil {
			t.Fatalf("итерация %d: items = nil", i)
		}
		if len(items) > 2 {
			t.Fatalf("итерация %d: len(items) = %d", i, len(items))
		}
		if total < int64(len(items)) {
			t.Fatalf("итерация %d: total = %d меньше len(items) = %d", i, total, len(items))
		}
		if total == 0 && len(items) != 0 {
			t.Fatalf("итерация %d: total = 0 при len(items) = %d", i, len(items))
		}
	}
	wg.Wait()
	if err := <-writerErr; err != nil {
		t.Fatalf("писатель: %v", err)
	}
}

func TestBusyOperationsMapToConcurrentUpdate(t *testing.T) {
	setShortRetryBudgets(t, 40*time.Millisecond, 40*time.Millisecond)
	path := filepath.Join(t.TempDir(), "busy_ops.db")
	db := openPragmaFileDB(t, path, "foreign_keys(1)", "busy_timeout(50)")
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	applyTestMigrations(t, db)
	r := New(db)
	projectID := createProject(t, r, "Проект")
	taskID := seedTask(t, db, 0, 0, false)

	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("Conn: %v", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(context.Background(), "BEGIN EXCLUSIVE"); err != nil {
		t.Fatalf("BEGIN EXCLUSIVE: %v", err)
	}

	in := model.CreateProjectInput{Name: "Не создан", Priority: 1}
	if _, err := r.CreateWithVersion(&in); !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("CreateWithVersion err = %v, ожидается ErrConcurrentUpdate", err)
	}
	if in.ID != 0 || !in.UpdatedAt.IsZero() {
		t.Fatalf("вход изменён при ошибке: %+v", in)
	}
	if _, err := r.ListPaged(10, 0, ""); !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("ListPaged err = %v, ожидается ErrConcurrentUpdate", err)
	}
	if _, err := r.Count(""); !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("Count err = %v, ожидается ErrConcurrentUpdate", err)
	}
	if _, err := r.Search(""); !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("Search err = %v, ожидается ErrConcurrentUpdate", err)
	}
	if items, total, err := r.ListPagedWithTotal(10, 0, ""); !errors.Is(err, ErrConcurrentUpdate) || items != nil || total != 0 {
		t.Fatalf("ListPagedWithTotal = items %v, total %d, err %v", items, total, err)
	}
	if _, _, err := r.Save(projectID, model.UpdateProjectInput{Name: ptr("Новое")}, nil, ""); !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("Save err = %v, ожидается ErrConcurrentUpdate", err)
	}
	if err := r.LinkTask(projectID, taskID); !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("LinkTask err = %v, ожидается ErrConcurrentUpdate", err)
	}

	if _, err := conn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("ROLLBACK: %v", err)
	}

	got, err := r.GetByID(projectID)
	if err != nil {
		t.Fatalf("GetByID после блокировки: %v", err)
	}
	if got.Name != "Проект" || got.TaskCount != 0 {
		t.Fatalf("данные изменились после busy: %+v", *got)
	}
	if n, err := r.Count(""); err != nil || n != 1 {
		t.Fatalf("Count после блокировки = %d (err=%v), ожидается 1", n, err)
	}
}

func openTxFileDB(t *testing.T, pragmas ...string) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tx.db")
	db := openPragmaFileDB(t, path, pragmas...)
	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(2)
	if _, err := db.Exec("CREATE TABLE t (v INTEGER)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	return db
}

func TestWithImmediateTxRollbackFailureReturnsUncertainState(t *testing.T) {
	db := openTxFileDB(t)
	var captured *sql.Conn
	err := withImmediateTx(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		captured = conn
		if _, err := conn.ExecContext(ctx, "INSERT INTO t (v) VALUES (1)"); err != nil {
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
	if errors.Is(err, ErrConcurrentUpdate) || isBusySQLiteError(err) {
		t.Fatalf("err = %v не должен быть конфликтом/busy", err)
	}
	stats := db.Stats()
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
	if err := withConn(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM t").Scan(&count)
	}); err != nil {
		t.Fatalf("withConn после discard: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк после отката = %d, ожидается 0", count)
	}
	if err := withImmediateTx(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		_, err := conn.ExecContext(ctx, "INSERT INTO t (v) VALUES (2)")
		return err
	}); err != nil {
		t.Fatalf("withImmediateTx после discard: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM t").Scan(&count); err != nil || count != 1 {
		t.Fatalf("строк после новой вставки = %d (err=%v), ожидается 1", count, err)
	}
}

func TestWithImmediateTxCommitFailureRollsBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fk.db")
	db := openPragmaFileDB(t, path, "foreign_keys(1)")
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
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
	var insertErr error
	err := withImmediateTx(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		_, insertErr = conn.ExecContext(ctx, "INSERT INTO child (id, parent_id) VALUES (1, 999)")
		return insertErr
	})
	if insertErr != nil {
		t.Fatalf("INSERT внутри транзакции: %v", insertErr)
	}
	if err == nil || !strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
		t.Fatalf("err = %v, ожидается ошибка FOREIGN KEY на COMMIT", err)
	}
	if errors.Is(err, errTxState) || errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("err = %v не должен быть errTxState/ErrConcurrentUpdate", err)
	}
	var count int
	if err := withConn(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM child").Scan(&count)
	}); err != nil {
		t.Fatalf("withConn после ошибки COMMIT: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк в child = %d, ожидается 0", count)
	}
}

func TestWithImmediateTxCommitFailureRollbackFailureReturnsUncertainState(t *testing.T) {
	db := openTxFileDB(t)
	var captured *sql.Conn
	err := withImmediateTx(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		captured = conn
		if _, err := conn.ExecContext(ctx, "INSERT INTO t (v) VALUES (1)"); err != nil {
			return err
		}
		_, err := conn.ExecContext(ctx, "ROLLBACK")
		return err
	})
	if !errors.Is(err, errTxState) {
		t.Fatalf("err = %v, ожидается errTxState", err)
	}
	if errors.Is(err, ErrConcurrentUpdate) || isBusySQLiteError(err) {
		t.Fatalf("err = %v не должен быть конфликтом/busy", err)
	}
	stats := db.Stats()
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
	if err := withConn(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM t").Scan(&count)
	}); err != nil || count != 0 {
		t.Fatalf("withConn после discard: count=%d err=%v", count, err)
	}
}

func TestWithImmediateTxPanicRollsBack(t *testing.T) {
	db := openTxFileDB(t)
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = withImmediateTx(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
			if _, err := conn.ExecContext(ctx, "INSERT INTO t (v) VALUES (1)"); err != nil {
				return err
			}
			panic("boom")
		})
	}()
	if recovered != "boom" {
		t.Fatalf("паника = %v, ожидается boom", recovered)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM t").Scan(&count); err != nil || count != 0 {
		t.Fatalf("строк после паники = %d (err=%v), ожидается 0", count, err)
	}
	if err := withImmediateTx(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		_, err := conn.ExecContext(ctx, "INSERT INTO t (v) VALUES (2)")
		return err
	}); err != nil {
		t.Fatalf("повторная транзакция: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM t").Scan(&count); err != nil || count != 1 {
		t.Fatalf("строк после повторной транзакции = %d (err=%v), ожидается 1", count, err)
	}
}

func TestWithImmediateTxPanicRollbackFailureDiscardsConnection(t *testing.T) {
	db := openTxFileDB(t)
	var captured *sql.Conn
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = withImmediateTx(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
			captured = conn
			if _, err := conn.ExecContext(ctx, "INSERT INTO t (v) VALUES (1)"); err != nil {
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
	stats := db.Stats()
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
	if err := withConn(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM t").Scan(&count)
	}); err != nil || count != 0 {
		t.Fatalf("withConn после discard: count=%d err=%v", count, err)
	}
}

func TestWithReadSnapshotRollbackFailureReturnsUncertainState(t *testing.T) {
	db := openTxFileDB(t)
	var captured *sql.Conn
	err := withReadSnapshot(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		captured = conn
		if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM t").Scan(new(int)); err != nil {
			return err
		}
		_, err := conn.ExecContext(ctx, "ROLLBACK")
		return err
	})
	if !errors.Is(err, errTxState) {
		t.Fatalf("err = %v, ожидается errTxState", err)
	}
	if errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("err = %v не должен быть ErrConcurrentUpdate", err)
	}
	stats := db.Stats()
	if stats.Idle != 0 || stats.InUse != 0 {
		t.Fatalf("после discard ожидается Idle=0 InUse=0, получено Idle=%d InUse=%d", stats.Idle, stats.InUse)
	}
	if captured == nil {
		t.Fatal("соединение не захвачено")
	}
	if err := captured.PingContext(context.Background()); !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("Ping после discard = %v, ожидается sql.ErrConnDone", err)
	}
	if err := withConn(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM t").Scan(new(int))
	}); err != nil {
		t.Fatalf("withConn после discard: %v", err)
	}
}

func TestWithReadSnapshotPanicRollbackFailureDiscardsConnection(t *testing.T) {
	db := openTxFileDB(t)
	var captured *sql.Conn
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = withReadSnapshot(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
			captured = conn
			if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM t").Scan(new(int)); err != nil {
				return err
			}
			if _, err := conn.ExecContext(ctx, "ROLLBACK"); err != nil {
				return err
			}
			panic("read-boom")
		})
	}()
	if recovered != "read-boom" {
		t.Fatalf("паника = %v, ожидается read-boom", recovered)
	}
	stats := db.Stats()
	if stats.Idle != 0 || stats.InUse != 0 {
		t.Fatalf("после discard ожидается Idle=0 InUse=0, получено Idle=%d InUse=%d", stats.Idle, stats.InUse)
	}
	if captured == nil {
		t.Fatal("соединение не захвачено")
	}
	if err := captured.PingContext(context.Background()); !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("Ping после discard = %v, ожидается sql.ErrConnDone", err)
	}
	if err := withConn(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM t").Scan(new(int))
	}); err != nil {
		t.Fatalf("withConn после discard: %v", err)
	}
}

type projectsStubConnector struct {
	exec func(query string) error
}

func (c *projectsStubConnector) Connect(context.Context) (driver.Conn, error) {
	return &projectsStubConn{exec: c.exec}, nil
}

func (c *projectsStubConnector) Driver() driver.Driver { return projectsStubDriver{} }

type projectsStubDriver struct{}

func (projectsStubDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("unexpected open")
}

type projectsStubConn struct {
	exec func(query string) error
}

func (c *projectsStubConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare")
}

func (c *projectsStubConn) Close() error { return nil }

func (c *projectsStubConn) Begin() (driver.Tx, error) {
	return nil, errors.New("unexpected begin")
}

func (c *projectsStubConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := c.exec(query); err != nil {
		return nil, err
	}
	return driver.RowsAffected(0), nil
}

func openProjectsStubDB(t *testing.T, exec func(query string) error) *sql.DB {
	t.Helper()
	db := sql.OpenDB(&projectsStubConnector{exec: exec})
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestWithImmediateTxRetriesBusyBegin(t *testing.T) {
	setShortRetryBudgets(t, 100*time.Millisecond, 100*time.Millisecond)
	busyErr := captureBusyError(t)
	beginCalls, commitCalls, callbackCalls := 0, 0, 0
	db := openProjectsStubDB(t, func(query string) error {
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
	err := withImmediateTx(context.Background(), db, func(context.Context, *sql.Conn) error {
		callbackCalls++
		return nil
	})
	if err != nil {
		t.Fatalf("withImmediateTx: %v", err)
	}
	if callbackCalls != 1 || beginCalls != 2 || commitCalls != 1 {
		t.Fatalf("calls: callback=%d begin=%d commit=%d", callbackCalls, beginCalls, commitCalls)
	}
}

func TestWithImmediateTxRetriesBusyCommit(t *testing.T) {
	setShortRetryBudgets(t, 100*time.Millisecond, 100*time.Millisecond)
	busyErr := captureBusyError(t)
	beginCalls, commitCalls, rollbackCalls, callbackCalls := 0, 0, 0, 0
	db := openProjectsStubDB(t, func(query string) error {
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
	err := withImmediateTx(context.Background(), db, func(context.Context, *sql.Conn) error {
		callbackCalls++
		return nil
	})
	if err != nil {
		t.Fatalf("withImmediateTx: %v", err)
	}
	if callbackCalls != 2 || beginCalls != 2 || commitCalls != 2 || rollbackCalls != 1 {
		t.Fatalf("calls: callback=%d begin=%d commit=%d rollback=%d", callbackCalls, beginCalls, commitCalls, rollbackCalls)
	}
}

func TestWithImmediateTxBusyExhaustion(t *testing.T) {
	setShortRetryBudgets(t, 40*time.Millisecond, 40*time.Millisecond)
	busyErr := captureBusyError(t)
	beginCalls, callbackCalls := 0, 0
	db := openProjectsStubDB(t, func(query string) error {
		if query == "BEGIN IMMEDIATE" {
			beginCalls++
			return busyErr
		}
		return nil
	})
	err := withImmediateTx(context.Background(), db, func(context.Context, *sql.Conn) error {
		callbackCalls++
		return nil
	})
	if !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("err = %v, ожидается ErrConcurrentUpdate", err)
	}
	if errors.Is(err, errTxState) || isBusySQLiteError(err) {
		t.Fatalf("err = %v не должен быть errTxState/busy", err)
	}
	if callbackCalls != 0 || beginCalls < 2 {
		t.Fatalf("calls: callback=%d begin=%d", callbackCalls, beginCalls)
	}
}

func TestWithImmediateTxCommitRollbackFailureNotRetried(t *testing.T) {
	setShortRetryBudgets(t, 100*time.Millisecond, 100*time.Millisecond)
	commitErr := errors.New("commit failed")
	rollbackErr := errors.New("rollback failed")
	beginCalls, callbackCalls := 0, 0
	db := openProjectsStubDB(t, func(query string) error {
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
	err := withImmediateTx(context.Background(), db, func(context.Context, *sql.Conn) error {
		callbackCalls++
		return nil
	})
	if !errors.Is(err, errTxState) {
		t.Fatalf("err = %v, ожидается errTxState", err)
	}
	if errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("err = %v не должен быть ErrConcurrentUpdate", err)
	}
	if beginCalls != 1 || callbackCalls != 1 {
		t.Fatalf("calls: begin=%d callback=%d, ожидается 1 и 1", beginCalls, callbackCalls)
	}
}

func TestWithReadSnapshotPanicRollsBack(t *testing.T) {
	db := openTxFileDB(t)
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = withReadSnapshot(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
			if _, err := conn.ExecContext(ctx, "INSERT INTO t (v) VALUES (1)"); err != nil {
				return err
			}
			panic("read-panic")
		})
	}()
	if recovered != "read-panic" {
		t.Fatalf("паника = %v, ожидается read-panic", recovered)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM t").Scan(&count); err != nil || count != 0 {
		t.Fatalf("строк после паники read snapshot = %d (err=%v), ожидается 0", count, err)
	}
}

func TestWithConnBusyExhaustionReturnsConcurrentUpdate(t *testing.T) {
	setShortRetryBudgets(t, 40*time.Millisecond, 40*time.Millisecond)
	db := openTxFileDB(t, "busy_timeout(0)")
	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("Conn: %v", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(context.Background(), "BEGIN EXCLUSIVE"); err != nil {
		t.Fatalf("BEGIN EXCLUSIVE: %v", err)
	}
	err = withConn(context.Background(), db, func(ctx context.Context, conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM t").Scan(new(int))
	})
	if _, rbErr := conn.ExecContext(context.Background(), "ROLLBACK"); rbErr != nil {
		t.Fatalf("ROLLBACK: %v", rbErr)
	}
	if !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("err = %v, ожидается ErrConcurrentUpdate", err)
	}
	if errors.Is(err, errTxState) {
		t.Fatalf("err = %v не должен быть errTxState", err)
	}
}
