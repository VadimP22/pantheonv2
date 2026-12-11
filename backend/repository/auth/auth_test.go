package auth

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"backend/internal/testdb"
)

// newRepo открывает тестовую БД и возвращает репозиторий аутентификации.
func newRepo(t *testing.T) (*AuthRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db), db
}

func TestCountUsers(t *testing.T) {
	r, _ := newRepo(t)

	n, err := r.CountUsers()
	if err != nil {
		t.Fatalf("CountUsers: %v", err)
	}
	if n != 0 {
		t.Fatalf("CountUsers = %d, ожидается 0", n)
	}

	if _, err := r.CreateUser("admin", "hash"); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	n, err = r.CountUsers()
	if err != nil {
		t.Fatalf("CountUsers: %v", err)
	}
	if n != 1 {
		t.Fatalf("CountUsers = %d, ожидается 1", n)
	}
}

func TestCreateUser(t *testing.T) {
	r, _ := newRepo(t)

	t.Run("создание и чтение", func(t *testing.T) {
		user, err := r.CreateUser("admin", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		if user.ID <= 0 {
			t.Fatalf("ID = %d, ожидается > 0", user.ID)
		}
		if user.Nickname != "admin" || user.PasswordHash != "hash" {
			t.Fatalf("получено %+v", user)
		}
		if user.CreatedAt.IsZero() {
			t.Fatal("CreatedAt не заполнен")
		}

		got, err := r.GetUserByNickname("admin")
		if err != nil {
			t.Fatalf("GetUserByNickname: %v", err)
		}
		if got.ID != user.ID || got.Nickname != "admin" || got.PasswordHash != "hash" {
			t.Fatalf("получено %+v", *got)
		}
		if !got.CreatedAt.Equal(user.CreatedAt.Truncate(time.Second)) {
			t.Fatalf("created_at = %v, ожидается %v", got.CreatedAt, user.CreatedAt.Truncate(time.Second))
		}

		n, err := r.CountUsers()
		if err != nil {
			t.Fatalf("CountUsers: %v", err)
		}
		if n != 1 {
			t.Fatalf("CountUsers = %d, ожидается 1", n)
		}
	})

	t.Run("повторный никнейм", func(t *testing.T) {
		if _, err := r.CreateUser("duplicate", "hash"); err != nil {
			t.Fatalf("первый CreateUser: %v", err)
		}
		if _, err := r.CreateUser("duplicate", "hash"); err == nil {
			t.Fatal("повторный CreateUser с тем же никнеймом не вернул ошибку")
		}
	})
}

func TestGetUserByNickname(t *testing.T) {
	r, _ := newRepo(t)

	created, err := r.CreateUser("nick", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	got, err := r.GetUserByNickname("nick")
	if err != nil {
		t.Fatalf("GetUserByNickname: %v", err)
	}
	if got.ID != created.ID || got.Nickname != "nick" || got.PasswordHash != "hash" {
		t.Fatalf("получено %+v", *got)
	}

	if _, err := r.GetUserByNickname("нет-такого"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("неизвестный никнейм: err = %v, ожидается sql.ErrNoRows", err)
	}
}

func TestCreateSessionAndGetUserBySessionHash(t *testing.T) {
	r, _ := newRepo(t)

	user, err := r.CreateUser("nick", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	expiresAt := now.Add(12 * time.Hour)

	if err := r.CreateSession("token-hash", user.ID, expiresAt, now); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	got, exp, err := r.GetUserBySessionHash("token-hash")
	if err != nil {
		t.Fatalf("GetUserBySessionHash: %v", err)
	}
	if got.ID != user.ID || got.Nickname != "nick" {
		t.Fatalf("получен пользователь %+v", *got)
	}
	if !exp.Equal(expiresAt) {
		t.Fatalf("expires_at = %v, ожидается %v", exp, expiresAt)
	}

	if err := r.CreateSession("token-hash", user.ID, expiresAt, now); err == nil {
		t.Fatal("повторный CreateSession с тем же хешем не вернул ошибку")
	}
}

func TestGetUserBySessionHashMissing(t *testing.T) {
	r, _ := newRepo(t)

	if _, _, err := r.GetUserBySessionHash("нет-такого"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("err = %v, ожидается sql.ErrNoRows", err)
	}
}

func TestDeleteSession(t *testing.T) {
	r, _ := newRepo(t)

	user, err := r.CreateUser("nick", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	if err := r.CreateSession("token-hash", user.ID, now.Add(time.Hour), now); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	if err := r.DeleteSession("token-hash"); err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}
	if _, _, err := r.GetUserBySessionHash("token-hash"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("после удаления: err = %v, ожидается sql.ErrNoRows", err)
	}

	if err := r.DeleteSession("token-hash"); err != nil {
		t.Fatalf("повторный DeleteSession: %v", err)
	}
	if err := r.DeleteSession("нет-такого"); err != nil {
		t.Fatalf("DeleteSession неизвестного хеша: %v", err)
	}
}

func TestExpiredSessionIsReadable(t *testing.T) {
	r, _ := newRepo(t)

	user, err := r.CreateUser("nick", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	expiredAt := now.Add(-time.Hour)

	if err := r.CreateSession("token-hash", user.ID, expiredAt, now.Add(-2*time.Hour)); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	got, exp, err := r.GetUserBySessionHash("token-hash")
	if err != nil {
		t.Fatalf("GetUserBySessionHash: %v", err)
	}
	if got.ID != user.ID {
		t.Fatalf("получен пользователь %d, ожидается %d", got.ID, user.ID)
	}
	if !exp.Equal(expiredAt) {
		t.Fatalf("expires_at = %v, ожидается %v", exp, expiredAt)
	}
	if !exp.Before(time.Now().UTC()) {
		t.Fatal("сессия должна быть просроченной")
	}
}
