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
	"golang.org/x/crypto/bcrypt"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	model "backend/model/auth"
	repo "backend/repository/auth"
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

func newFileEnv(t *testing.T) (*AuthService, *repo.AuthRepository, *sql.DB, string) {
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

	r := repo.New(db)
	return New(r), r, db, path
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

func isBusyTestError(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	primary := sqliteErr.Code() & 0xff
	return primary == sqlite3.SQLITE_BUSY || primary == sqlite3.SQLITE_LOCKED
}

func commitLock(t *testing.T, conn *sql.Conn) {
	t.Helper()

	for attempt := 0; attempt < 200; attempt++ {
		_, err := conn.ExecContext(context.Background(), "COMMIT")
		if err == nil {
			return
		}
		if !isBusyTestError(err) {
			t.Fatalf("commit удаления: %v", err)
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("commit удаления: исчерпаны попытки")
}

func TestConcurrentUserDeleteInvalidatesLoginAndMe(t *testing.T) {
	svc, r, db, path := newFileEnv(t)

	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	user, err := r.CreateUser("neo", string(hash))
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	_, token, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	lockConn := beginFileLock(t, path, "BEGIN IMMEDIATE")
	ctx := context.Background()
	if _, err := lockConn.ExecContext(ctx, "DELETE FROM users WHERE id = ?", user.ID); err != nil {
		t.Fatalf("удалить пользователя в транзакции: %v", err)
	}

	type loginResult struct {
		user    model.User
		token   string
		expires time.Time
		err     error
	}
	loginCh := make(chan loginResult, 1)
	meCh := make(chan error, 1)

	go func() {
		u, tok, exp, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
		loginCh <- loginResult{user: u, token: tok, expires: exp, err: err}
	}()
	go func() {
		_, err := svc.Me(token)
		meCh <- err
	}()

	time.Sleep(20 * time.Millisecond)
	commitLock(t, lockConn)

	res := <-loginCh
	meErr := <-meCh

	if !errors.Is(res.err, ErrInvalidCredentials) && !isBusyTestError(res.err) {
		t.Fatalf("Login: err = %v, ожидается ErrInvalidCredentials или busy-ошибка", res.err)
	}
	if res.user.ID != 0 || res.token != "" || !res.expires.IsZero() {
		t.Fatalf("Login вернул user=%+v token=%q expires=%v", res.user, res.token, res.expires)
	}
	if meErr != nil && !errors.Is(meErr, ErrUnauthorized) && !isBusyTestError(meErr) {
		t.Fatalf("Me до/после commit: err = %v, ожидается nil, ErrUnauthorized или busy-ошибка", meErr)
	}

	userAfter, tokenAfter, expiresAfter, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("повторный Login: err = %v, ожидается ErrInvalidCredentials", err)
	}
	if userAfter.ID != 0 || tokenAfter != "" || !expiresAfter.IsZero() {
		t.Fatalf("повторный Login вернул user=%+v token=%q expires=%v", userAfter, tokenAfter, expiresAfter)
	}
	if _, err := svc.Me(token); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("повторный Me: err = %v, ожидается ErrUnauthorized", err)
	}
	if n := countSessions(t, db); n != 0 {
		t.Fatalf("сессий = %d, ожидается 0", n)
	}
}
