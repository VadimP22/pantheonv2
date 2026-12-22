package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func applyFileMigrations(db *sql.DB) error {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return errors.New("не удалось определить путь к тесту")
	}
	dir, err := filepath.Abs(filepath.Join(filepath.Dir(file), "..", "..", "migrations"))
	if err != nil {
		return fmt.Errorf("путь к миграциям: %w", err)
	}

	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		return fmt.Errorf("драйвер миграций: %w", err)
	}

	sourceURL := "file://" + filepath.ToSlash(dir)
	m, err := migrate.NewWithDatabaseInstance(sourceURL, "sqlite", driver)
	if err != nil {
		return fmt.Errorf("инициализация миграций: %w", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("применение миграций: %w", err)
	}
	return nil
}

func newFileRepo(t *testing.T) (*AuthRepository, *sql.DB, string) {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "auth.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("открыть файловую БД: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	db.SetMaxOpenConns(1)
	if err := applyFileMigrations(db); err != nil {
		t.Fatalf("применить миграции: %v", err)
	}
	db.SetMaxOpenConns(4)
	return New(db), db, path
}

func beginFileLock(t *testing.T, path, statement string) *sql.Conn {
	t.Helper()

	lockDB, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("открыть lock DB: %v", err)
	}
	lockDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = lockDB.Close()
	})

	conn, err := lockDB.Conn(context.Background())
	if err != nil {
		t.Fatalf("получить lock соединение: %v", err)
	}
	t.Cleanup(func() {
		_ = conn.Close()
	})

	if _, err := conn.ExecContext(context.Background(), statement); err != nil {
		t.Fatalf("выполнить %s: %v", statement, err)
	}
	return conn
}

func releaseLockAfter(conn *sql.Conn, delay time.Duration) <-chan error {
	done := make(chan error, 1)
	go func() {
		time.Sleep(delay)
		_, err := conn.ExecContext(context.Background(), "ROLLBACK")
		done <- err
	}()
	return done
}

func releaseAndCheck(t *testing.T, done <-chan error) {
	t.Helper()

	if err := <-done; err != nil {
		t.Fatalf("освободить лок: %v", err)
	}
}

func rollbackLock(t *testing.T, conn *sql.Conn) {
	t.Helper()

	if _, err := conn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("снять лок: %v", err)
	}
}

func commitLock(t *testing.T, conn *sql.Conn) {
	t.Helper()

	for attempt := 0; attempt < 200; attempt++ {
		_, err := conn.ExecContext(context.Background(), "COMMIT")
		if err == nil {
			return
		}
		if !isBusyOrLocked(err) {
			t.Fatalf("commit: %v", err)
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("commit: исчерпаны попытки")
}

func countUsersRaw(t *testing.T, db *sql.DB) int64 {
	t.Helper()

	var n int64
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&n); err != nil {
		t.Fatalf("посчитать пользователей: %v", err)
	}
	return n
}

func assertBusyError(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("ожидалась busy-ошибка")
	}
	if !isBusyOrLocked(err) {
		t.Fatalf("err = %v, ожидается SQLITE_BUSY/SQLITE_LOCKED", err)
	}
}

func TestReadMethodsRetryOnBusy(t *testing.T) {
	const hold = 20 * time.Millisecond

	t.Run("CountUsers", func(t *testing.T) {
		r, _, path := newFileRepo(t)
		if _, err := r.CreateUser("nick", "hash"); err != nil {
			t.Fatalf("CreateUser: %v", err)
		}

		conn := beginFileLock(t, path, "BEGIN EXCLUSIVE")
		done := releaseLockAfter(conn, hold)
		n, opErr := r.CountUsers()
		releaseAndCheck(t, done)

		if opErr != nil {
			t.Fatalf("CountUsers: %v", opErr)
		}
		if n != 1 {
			t.Fatalf("CountUsers = %d, ожидается 1", n)
		}
	})

	t.Run("GetUserByNickname", func(t *testing.T) {
		r, _, path := newFileRepo(t)
		created, err := r.CreateUser("nick", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}

		conn := beginFileLock(t, path, "BEGIN EXCLUSIVE")
		done := releaseLockAfter(conn, hold)
		got, opErr := r.GetUserByNickname("nick")
		releaseAndCheck(t, done)

		if opErr != nil {
			t.Fatalf("GetUserByNickname: %v", opErr)
		}
		if got == nil || got.ID != created.ID {
			t.Fatalf("получен пользователь %+v, ожидается id %d", got, created.ID)
		}
	})

	t.Run("GetUserBySessionHash", func(t *testing.T) {
		r, _, path := newFileRepo(t)
		user, err := r.CreateUser("nick", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		expiresAt := now.Add(time.Hour)
		if err := r.CreateSession("token-hash", user.ID, expiresAt, now); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}

		conn := beginFileLock(t, path, "BEGIN EXCLUSIVE")
		done := releaseLockAfter(conn, hold)
		got, exp, opErr := r.GetUserBySessionHash("token-hash")
		releaseAndCheck(t, done)

		if opErr != nil {
			t.Fatalf("GetUserBySessionHash: %v", opErr)
		}
		if got == nil || got.ID != user.ID {
			t.Fatalf("получен пользователь %+v, ожидается id %d", got, user.ID)
		}
		if !exp.Equal(expiresAt) {
			t.Fatalf("expires_at = %v, ожидается %v", exp, expiresAt)
		}
	})
}

func TestReadMethodsDoNotRetryNonBusyErrors(t *testing.T) {
	calls := 0
	_, err := retryBusy(func() (struct{}, error) {
		calls++
		return struct{}{}, sql.ErrNoRows
	})
	if calls != 1 || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("sql.ErrNoRows: calls=%d err=%v", calls, err)
	}

	calls = 0
	_, err = retryBusy(func() (struct{}, error) {
		calls++
		return struct{}{}, errors.New("boom")
	})
	if calls != 1 || err == nil {
		t.Fatalf("не-busy ошибка: calls=%d err=%v", calls, err)
	}

	r, db, _ := newFileRepo(t)
	user, err := r.CreateUser("nick", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	if _, err := db.Exec(
		"INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)",
		"bad-token", user.ID, "not-a-time", now.Format(time.RFC3339),
	); err != nil {
		t.Fatalf("вставить некорректную сессию: %v", err)
	}
	if _, _, err := r.GetUserBySessionHash("bad-token"); err == nil || isBusyOrLocked(err) {
		t.Fatalf("GetUserBySessionHash: err = %v, ожидается ошибка парсинга", err)
	}
}

func TestReadMethodsBusyExhausted(t *testing.T) {
	r, _, path := newFileRepo(t)
	if _, err := r.CreateUser("nick", "hash"); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	conn := beginFileLock(t, path, "BEGIN EXCLUSIVE")
	_, opErr := r.CountUsers()
	rollbackLock(t, conn)
	assertBusyError(t, opErr)
}

func TestWriteMethodsRetryOnBusy(t *testing.T) {
	const hold = 20 * time.Millisecond

	t.Run("CreateUser", func(t *testing.T) {
		r, db, path := newFileRepo(t)
		conn := beginFileLock(t, path, "BEGIN IMMEDIATE")
		done := releaseLockAfter(conn, hold)
		user, opErr := r.CreateUser("nick", "hash")
		releaseAndCheck(t, done)

		if opErr != nil {
			t.Fatalf("CreateUser: %v", opErr)
		}
		if user.ID <= 0 {
			t.Fatalf("ID = %d, ожидается > 0", user.ID)
		}
		if n := countUsersRaw(t, db); n != 1 {
			t.Fatalf("пользователей = %d, ожидается 1", n)
		}
	})

	t.Run("CreateSession", func(t *testing.T) {
		r, db, path := newFileRepo(t)
		user, err := r.CreateUser("nick", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		now := time.Now().UTC().Truncate(time.Second)

		conn := beginFileLock(t, path, "BEGIN IMMEDIATE")
		done := releaseLockAfter(conn, hold)
		opErr := r.CreateSession("token-hash", user.ID, now.Add(time.Hour), now)
		releaseAndCheck(t, done)

		if opErr != nil {
			t.Fatalf("CreateSession: %v", opErr)
		}
		if n := countSessions(t, db); n != 1 {
			t.Fatalf("сессий = %d, ожидается 1", n)
		}
	})

	t.Run("DeleteSession", func(t *testing.T) {
		r, db, path := newFileRepo(t)
		user, err := r.CreateUser("nick", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		if err := r.CreateSession("token-hash", user.ID, now.Add(time.Hour), now); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}

		conn := beginFileLock(t, path, "BEGIN IMMEDIATE")
		done := releaseLockAfter(conn, hold)
		opErr := r.DeleteSession("token-hash")
		releaseAndCheck(t, done)

		if opErr != nil {
			t.Fatalf("DeleteSession: %v", opErr)
		}
		if n := countSessions(t, db); n != 0 {
			t.Fatalf("сессий = %d, ожидается 0", n)
		}
	})

	t.Run("DeleteExpiredSession", func(t *testing.T) {
		r, db, path := newFileRepo(t)
		user, err := r.CreateUser("nick", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		if err := r.CreateSession("token-hash", user.ID, now.Add(-time.Hour), now.Add(-2*time.Hour)); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}

		conn := beginFileLock(t, path, "BEGIN IMMEDIATE")
		done := releaseLockAfter(conn, hold)
		opErr := r.DeleteExpiredSession("token-hash", now)
		releaseAndCheck(t, done)

		if opErr != nil {
			t.Fatalf("DeleteExpiredSession: %v", opErr)
		}
		if n := countSessions(t, db); n != 0 {
			t.Fatalf("сессий = %d, ожидается 0", n)
		}
	})

	t.Run("DeleteOrphanSession", func(t *testing.T) {
		r, db, path := newFileRepo(t)
		user, err := r.CreateUser("nick", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		if err := r.CreateSession("token-hash", user.ID, now.Add(time.Hour), now); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}
		if _, err := db.Exec("DELETE FROM users WHERE id = ?", user.ID); err != nil {
			t.Fatalf("удалить пользователя: %v", err)
		}

		conn := beginFileLock(t, path, "BEGIN IMMEDIATE")
		done := releaseLockAfter(conn, hold)
		opErr := r.DeleteOrphanSession("token-hash")
		releaseAndCheck(t, done)

		if opErr != nil {
			t.Fatalf("DeleteOrphanSession: %v", opErr)
		}
		if n := countSessions(t, db); n != 0 {
			t.Fatalf("сессий = %d, ожидается 0", n)
		}
	})
}

func TestWriteMethodsBusyExhaustedNoPartialState(t *testing.T) {
	t.Run("CreateUser", func(t *testing.T) {
		r, db, path := newFileRepo(t)
		conn := beginFileLock(t, path, "BEGIN IMMEDIATE")
		_, opErr := r.CreateUser("nick", "hash")
		rollbackLock(t, conn)
		assertBusyError(t, opErr)
		if n := countUsersRaw(t, db); n != 0 {
			t.Fatalf("пользователей = %d, ожидается 0", n)
		}
	})

	t.Run("CreateSession", func(t *testing.T) {
		r, db, path := newFileRepo(t)
		user, err := r.CreateUser("nick", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		conn := beginFileLock(t, path, "BEGIN IMMEDIATE")
		opErr := r.CreateSession("token-hash", user.ID, now.Add(time.Hour), now)
		rollbackLock(t, conn)
		assertBusyError(t, opErr)
		if n := countSessions(t, db); n != 0 {
			t.Fatalf("сессий = %d, ожидается 0", n)
		}
	})

	t.Run("DeleteSession", func(t *testing.T) {
		r, db, path := newFileRepo(t)
		user, err := r.CreateUser("nick", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		if err := r.CreateSession("token-hash", user.ID, now.Add(time.Hour), now); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}

		conn := beginFileLock(t, path, "BEGIN IMMEDIATE")
		opErr := r.DeleteSession("token-hash")
		rollbackLock(t, conn)
		assertBusyError(t, opErr)
		if n := countSessions(t, db); n != 1 {
			t.Fatalf("сессий = %d, ожидается 1", n)
		}
	})

	t.Run("DeleteExpiredSession", func(t *testing.T) {
		r, db, path := newFileRepo(t)
		user, err := r.CreateUser("nick", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		if err := r.CreateSession("token-hash", user.ID, now.Add(-time.Hour), now.Add(-2*time.Hour)); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}

		conn := beginFileLock(t, path, "BEGIN IMMEDIATE")
		opErr := r.DeleteExpiredSession("token-hash", now)
		rollbackLock(t, conn)
		assertBusyError(t, opErr)
		if n := countSessions(t, db); n != 1 {
			t.Fatalf("сессий = %d, ожидается 1", n)
		}
	})

	t.Run("DeleteOrphanSession", func(t *testing.T) {
		r, db, path := newFileRepo(t)
		user, err := r.CreateUser("nick", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		if err := r.CreateSession("token-hash", user.ID, now.Add(time.Hour), now); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}
		if _, err := db.Exec("DELETE FROM users WHERE id = ?", user.ID); err != nil {
			t.Fatalf("удалить пользователя: %v", err)
		}

		conn := beginFileLock(t, path, "BEGIN IMMEDIATE")
		opErr := r.DeleteOrphanSession("token-hash")
		rollbackLock(t, conn)
		assertBusyError(t, opErr)
		if n := countSessions(t, db); n != 1 {
			t.Fatalf("сессий = %d, ожидается 1", n)
		}
	})
}

func TestCreateSessionConcurrentWithUserDelete(t *testing.T) {
	r, db, path := newFileRepo(t)
	user, err := r.CreateUser("nick", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	now := time.Now().UTC().Truncate(time.Second)

	lockConn := beginFileLock(t, path, "BEGIN IMMEDIATE")
	ctx := context.Background()
	if _, err := lockConn.ExecContext(ctx, "DELETE FROM users WHERE id = ?", user.ID); err != nil {
		t.Fatalf("удалить пользователя в транзакции: %v", err)
	}

	resultCh := make(chan error, 1)
	go func() {
		resultCh <- r.CreateSession("token-hash", user.ID, now.Add(time.Hour), now)
	}()

	time.Sleep(20 * time.Millisecond)
	commitLock(t, lockConn)
	opErr := <-resultCh

	if opErr == nil {
		t.Fatal("CreateSession неожиданно создал сессию для удаляемого пользователя")
	}
	if !errors.Is(opErr, ErrUserNotFound) && !isBusyOrLocked(opErr) {
		t.Fatalf("CreateSession: err = %v, ожидается ErrUserNotFound или busy-ошибка", opErr)
	}
	if n := countSessions(t, db); n != 0 {
		t.Fatalf("сессий = %d, ожидается 0", n)
	}

	if err := r.CreateSession("token-hash-after", user.ID, now.Add(time.Hour), now); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("повторный CreateSession: err = %v, ожидается ErrUserNotFound", err)
	}
	if n := countSessions(t, db); n != 0 {
		t.Fatalf("сессий после повторного CreateSession = %d, ожидается 0", n)
	}
}
