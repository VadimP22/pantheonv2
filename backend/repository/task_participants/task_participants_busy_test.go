package task_participants

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	model "backend/model/task_participants"
)

func applyFileMigrations(t *testing.T, db *sql.DB) {
	t.Helper()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("не удалось определить путь к тестовому файлу")
	}
	dir, err := filepath.Abs(filepath.Join(filepath.Dir(file), "..", "..", "migrations"))
	if err != nil {
		t.Fatalf("путь к миграциям: %v", err)
	}

	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		t.Fatalf("драйвер миграций: %v", err)
	}
	sourceURL := "file://" + filepath.ToSlash(dir)
	m, err := migrate.NewWithDatabaseInstance(sourceURL, "sqlite", driver)
	if err != nil {
		t.Fatalf("инициализация миграций: %v", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("применение миграций: %v", err)
	}
}

func openFileDBAt(t *testing.T, path string, maxConns int) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("открыть файловую sqlite: %v", err)
	}
	db.SetMaxOpenConns(maxConns)
	db.SetMaxIdleConns(maxConns)
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db
}

func newFileDB(t *testing.T, workMaxConns int) (*sql.DB, *sql.DB, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "task_participants.db")
	work := openFileDBAt(t, path, 1)
	applyFileMigrations(t, work)
	work.SetMaxOpenConns(workMaxConns)
	work.SetMaxIdleConns(workMaxConns)
	lockDB := openFileDBAt(t, path, 1)
	return work, lockDB, path
}

func commitAndClose(ctx context.Context, conn *sql.Conn) error {
	const releaseAttempts = 200
	const releaseDelay = 5 * time.Millisecond

	var commitErr error
	for attempt := 0; attempt < releaseAttempts; attempt++ {
		_, commitErr = conn.ExecContext(ctx, "COMMIT")
		if commitErr == nil {
			break
		}
		if !isBusyError(commitErr) || attempt == releaseAttempts-1 {
			break
		}
		time.Sleep(releaseDelay)
	}
	if commitErr != nil {
		if _, rbErr := conn.ExecContext(ctx, "ROLLBACK"); rbErr != nil {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
	}
	closeErr := conn.Close()
	if commitErr != nil {
		return commitErr
	}
	return closeErr
}

func acquireExclusiveLock(t *testing.T, lockDB *sql.DB) func() error {
	t.Helper()

	ctx := context.Background()
	conn, err := lockDB.Conn(ctx)
	if err != nil {
		t.Fatalf("получить соединение блокировки: %v", err)
	}
	if _, err := conn.ExecContext(ctx, "BEGIN EXCLUSIVE"); err != nil {
		_ = conn.Close()
		t.Fatalf("начать эксклюзивную транзакцию: %v", err)
	}
	return func() error {
		return commitAndClose(ctx, conn)
	}
}

func acquireUncommittedUserDelete(t *testing.T, lockDB *sql.DB, userID int64) func() error {
	t.Helper()

	ctx := context.Background()
	conn, err := lockDB.Conn(ctx)
	if err != nil {
		t.Fatalf("получить соединение блокировки: %v", err)
	}
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		_ = conn.Close()
		t.Fatalf("начать транзакцию удаления пользователя: %v", err)
	}
	if _, err := conn.ExecContext(ctx, "DELETE FROM users WHERE id = ?", userID); err != nil {
		_, _ = conn.ExecContext(ctx, "ROLLBACK")
		_ = conn.Close()
		t.Fatalf("удалить пользователя без коммита: %v", err)
	}
	return func() error {
		return commitAndClose(ctx, conn)
	}
}

func withBriefLock(t *testing.T, lockDB *sql.DB, hold time.Duration, fn func() error) error {
	t.Helper()

	release := acquireExclusiveLock(t, lockDB)
	releaseCh := make(chan error, 1)
	go func() {
		time.Sleep(hold)
		releaseCh <- release()
	}()
	opErr := fn()
	if relErr := <-releaseCh; relErr != nil {
		t.Fatalf("освободить блокировку: %v", relErr)
	}
	return opErr
}

func TestBusyReadRetry(t *testing.T) {
	setShortRetryBudgets(t, 100*time.Millisecond, 100*time.Millisecond)
	work, lockDB, _ := newFileDB(t, 4)
	r := New(work)

	t.Run("CountByTask", func(t *testing.T) {
		taskID := seedTask(t, work)
		userID := seedUser(t, work, "busy-read-count")
		if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
			t.Fatalf("подготовить Add: %v", err)
		}

		var n int64
		opErr := withBriefLock(t, lockDB, 20*time.Millisecond, func() error {
			var err error
			n, err = r.CountByTask(taskID)
			return err
		})
		if opErr != nil {
			t.Fatalf("CountByTask после краткой блокировки: %v", opErr)
		}
		if n != 1 {
			t.Fatalf("CountByTask = %d, ожидается 1", n)
		}
	})

	t.Run("IsParticipant", func(t *testing.T) {
		taskID := seedTask(t, work)
		userID := seedUser(t, work, "busy-read-participant")
		if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
			t.Fatalf("подготовить Add: %v", err)
		}

		var ok bool
		opErr := withBriefLock(t, lockDB, 20*time.Millisecond, func() error {
			var err error
			ok, err = r.IsParticipant(taskID, userID)
			return err
		})
		if opErr != nil {
			t.Fatalf("IsParticipant после краткой блокировки: %v", opErr)
		}
		if !ok {
			t.Fatal("IsParticipant = false, ожидается true")
		}
	})

	t.Run("CountByTask: исчерпание retry", func(t *testing.T) {
		taskID := seedTask(t, work)

		release := acquireExclusiveLock(t, lockDB)
		_, err := r.CountByTask(taskID)
		relErr := release()
		if relErr != nil {
			t.Fatalf("освободить блокировку: %v", relErr)
		}
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("ожидалась ErrConflict, получено %v", err)
		}
		if isBusyError(err) || errors.Is(err, errTxState) {
			t.Fatalf("ожидалась ErrConflict без сырой busy/errTxState, получено %v", err)
		}
		if errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("не ожидалась ErrTaskNotFound, получено %v", err)
		}

		n, err := r.CountByTask(taskID)
		if err != nil {
			t.Fatalf("CountByTask после освобождения: %v", err)
		}
		if n != 0 {
			t.Fatalf("CountByTask = %d, ожидается 0", n)
		}
	})
}

func TestBusyTransactionRetry(t *testing.T) {
	work, lockDB, _ := newFileDB(t, 4)
	r := New(work)

	t.Run("Add", func(t *testing.T) {
		taskID := seedTask(t, work)
		userID := seedUser(t, work, "busy-add")

		opErr := withBriefLock(t, lockDB, 20*time.Millisecond, func() error {
			return r.Add(model.Participant{TaskID: taskID, UserID: userID})
		})
		if opErr != nil {
			t.Fatalf("Add после краткой блокировки: %v", opErr)
		}
		if n := countRows(t, work, taskID); n != 1 {
			t.Fatalf("строк участия = %d, ожидается 1", n)
		}
		n, err := r.CountByTask(taskID)
		if err != nil {
			t.Fatalf("CountByTask: %v", err)
		}
		if n != 1 {
			t.Fatalf("CountByTask = %d, ожидается 1", n)
		}
	})

	t.Run("Remove", func(t *testing.T) {
		taskID := seedTask(t, work)
		userID := seedUser(t, work, "busy-remove")
		if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
			t.Fatalf("подготовить Add: %v", err)
		}

		opErr := withBriefLock(t, lockDB, 20*time.Millisecond, func() error {
			return r.Remove(taskID, userID)
		})
		if opErr != nil {
			t.Fatalf("Remove после краткой блокировки: %v", opErr)
		}
		if n := countRows(t, work, taskID); n != 0 {
			t.Fatalf("строк участия = %d, ожидается 0", n)
		}
		n, err := r.CountByTask(taskID)
		if err != nil {
			t.Fatalf("CountByTask: %v", err)
		}
		if n != 0 {
			t.Fatalf("CountByTask = %d, ожидается 0", n)
		}
	})
}

func TestBusyRetryExhausted(t *testing.T) {
	setShortRetryBudgets(t, 60*time.Millisecond, 60*time.Millisecond)
	work, lockDB, _ := newFileDB(t, 4)
	r := New(work)

	t.Run("Add", func(t *testing.T) {
		taskID := seedTask(t, work)
		userID := seedUser(t, work, "exhausted-add")

		release := acquireExclusiveLock(t, lockDB)
		addErr := r.Add(model.Participant{TaskID: taskID, UserID: userID})
		relErr := release()
		if relErr != nil {
			t.Fatalf("освободить блокировку: %v", relErr)
		}
		if !errors.Is(addErr, ErrConflict) {
			t.Fatalf("ожидалась ErrConflict, получено %v", addErr)
		}
		if isBusyError(addErr) || errors.Is(addErr, errTxState) {
			t.Fatalf("ожидалась ErrConflict без сырой busy/errTxState, получено %v", addErr)
		}
		if errors.Is(addErr, ErrTaskNotFound) || errors.Is(addErr, ErrUserNotFound) {
			t.Fatalf("не ожидался sentinel, получено %v", addErr)
		}
		if n := countRows(t, work, taskID); n != 0 {
			t.Fatalf("строк участия = %d, ожидается 0", n)
		}
		n, err := r.CountByTask(taskID)
		if err != nil {
			t.Fatalf("CountByTask: %v", err)
		}
		if n != 0 {
			t.Fatalf("CountByTask = %d, ожидается 0", n)
		}
		if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
			t.Fatalf("Add после освобождения: %v", err)
		}
		if n := countRows(t, work, taskID); n != 1 {
			t.Fatalf("строк участия = %d, ожидается 1", n)
		}
	})

	t.Run("Remove", func(t *testing.T) {
		taskID := seedTask(t, work)
		userID := seedUser(t, work, "exhausted-remove")
		if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
			t.Fatalf("подготовить Add: %v", err)
		}

		release := acquireExclusiveLock(t, lockDB)
		removeErr := r.Remove(taskID, userID)
		relErr := release()
		if relErr != nil {
			t.Fatalf("освободить блокировку: %v", relErr)
		}
		if !errors.Is(removeErr, ErrConflict) {
			t.Fatalf("ожидалась ErrConflict, получено %v", removeErr)
		}
		if isBusyError(removeErr) || errors.Is(removeErr, errTxState) {
			t.Fatalf("ожидалась ErrConflict без сырой busy/errTxState, получено %v", removeErr)
		}
		if n := countRows(t, work, taskID); n != 1 {
			t.Fatalf("строк участия = %d, ожидается 1", n)
		}
		n, err := r.CountByTask(taskID)
		if err != nil {
			t.Fatalf("CountByTask: %v", err)
		}
		if n != 1 {
			t.Fatalf("CountByTask = %d, ожидается 1", n)
		}
		if err := r.Remove(taskID, userID); err != nil {
			t.Fatalf("Remove после освобождения: %v", err)
		}
		if n := countRows(t, work, taskID); n != 0 {
			t.Fatalf("строк участия = %d, ожидается 0", n)
		}
	})
}

func runSoftDeleteCleanup(db *sql.DB, taskID int64) error {
	ctx := context.Background()
	var lastErr error
	for attempt := 0; attempt < 200; attempt++ {
		err := func() error {
			conn, err := db.Conn(ctx)
			if err != nil {
				return err
			}
			defer conn.Close()

			if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
				return err
			}
			committed := false
			defer func() {
				if !committed {
					_, _ = conn.ExecContext(ctx, "ROLLBACK")
				}
			}()

			if _, err := conn.ExecContext(ctx,
				"UPDATE tasks SET deleted = 1 WHERE id = ? AND deleted = 0", taskID,
			); err != nil {
				return err
			}
			if _, err := conn.ExecContext(ctx,
				"UPDATE task_participants SET deleted = 1 WHERE task_id = ? AND deleted = 0", taskID,
			); err != nil {
				return err
			}
			if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
				return err
			}
			committed = true
			return nil
		}()
		if err == nil {
			return nil
		}
		lastErr = err
		if !isBusyError(err) {
			return err
		}
		time.Sleep(5 * time.Millisecond)
	}
	return lastErr
}

func TestBusyAddWithUncommittedUserDelete(t *testing.T) {
	work, lockDB, _ := newFileDB(t, 4)
	r := New(work)
	taskID := seedTask(t, work)
	userID := seedUser(t, work, "uncommitted-user-delete")

	release := acquireUncommittedUserDelete(t, lockDB, userID)
	started := make(chan struct{})
	addCh := make(chan error, 1)
	go func() {
		close(started)
		addCh <- r.Add(model.Participant{TaskID: taskID, UserID: userID})
	}()
	<-started
	time.Sleep(20 * time.Millisecond)
	relErr := release()
	addErr := <-addCh

	if relErr != nil {
		t.Fatalf("закоммитить удаление пользователя: %v", relErr)
	}
	if addErr != nil && !errors.Is(addErr, ErrUserNotFound) && !errors.Is(addErr, ErrConflict) {
		t.Fatalf("Add вернул %v, ожидалась ErrUserNotFound или ErrConflict", addErr)
	}
	if n := countRows(t, work, taskID); n != 0 {
		t.Fatalf("строк участия = %d, ожидается 0", n)
	}
	if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("повторный Add: ожидалась ErrUserNotFound, получено %v", err)
	}
	if n := countRows(t, work, taskID); n != 0 {
		t.Fatalf("строк участия после повтора = %d, ожидается 0", n)
	}
	n, err := r.CountByTask(taskID)
	if err != nil {
		t.Fatalf("CountByTask: %v", err)
	}
	if n != 0 {
		t.Fatalf("CountByTask = %d, ожидается 0", n)
	}
}

func TestConcurrentSoftDeleteMultiConnection(t *testing.T) {
	setShortRetryBudgets(t, 150*time.Millisecond, 150*time.Millisecond)
	work, _, path := newFileDB(t, 4)
	cleanupDB := openFileDBAt(t, path, 1)
	r := New(work)

	for _, op := range []string{"Add", "Remove"} {
		t.Run(op, func(t *testing.T) {
			userID := seedUser(t, work, "multi-"+op)

			for i := 0; i < 10; i++ {
				taskID := seedTask(t, work)
				if op == "Remove" {
					if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
						t.Fatalf("итерация %d: подготовить Add: %v", i, err)
					}
				}

				opCh := make(chan error, 1)
				cleanupCh := make(chan error, 1)

				go func() {
					if op == "Add" {
						opCh <- r.Add(model.Participant{TaskID: taskID, UserID: userID})
						return
					}
					opCh <- r.Remove(taskID, userID)
				}()
				go func() {
					cleanupCh <- runSoftDeleteCleanup(cleanupDB, taskID)
				}()

				opErr := <-opCh
				cleanupErr := <-cleanupCh

				if opErr != nil && !errors.Is(opErr, ErrTaskNotFound) && !errors.Is(opErr, ErrConflict) {
					t.Fatalf("итерация %d: %s вернул %v", i, op, opErr)
				}
				if cleanupErr != nil && !isBusyError(cleanupErr) {
					t.Fatalf("итерация %d: очистка вернула %v", i, cleanupErr)
				}
				if cleanupErr != nil {
					if err := runSoftDeleteCleanup(cleanupDB, taskID); err != nil {
						t.Fatalf("итерация %d: повторная очистка вернула %v", i, err)
					}
				}
				if n := countRows(t, work, taskID); n != 0 {
					t.Fatalf("итерация %d: строк участия у удалённой задачи = %d", i, n)
				}
				if _, err := r.CountByTask(taskID); !errors.Is(err, ErrTaskNotFound) {
					t.Fatalf("итерация %d: CountByTask: ожидалась ErrTaskNotFound, получено %v", i, err)
				}
				if _, err := r.IsParticipant(taskID, userID); !errors.Is(err, ErrTaskNotFound) {
					t.Fatalf("итерация %d: IsParticipant: ожидалась ErrTaskNotFound, получено %v", i, err)
				}
				if err := r.Remove(taskID, userID); !errors.Is(err, ErrTaskNotFound) {
					t.Fatalf("итерация %d: Remove: ожидалась ErrTaskNotFound, получено %v", i, err)
				}
			}
		})
	}
}
