package auth

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"backend/internal/testdb"
)

func newRepo(t *testing.T) (*AuthRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db), db
}

func countSessions(t *testing.T, db *sql.DB) int {
	t.Helper()

	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&n); err != nil {
		t.Fatalf("посчитать сессии: %v", err)
	}
	return n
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
		before, err := r.CountUsers()
		if err != nil {
			t.Fatalf("CountUsers: %v", err)
		}
		if _, err := r.CreateUser("duplicate", "hash"); err != nil {
			t.Fatalf("первый CreateUser: %v", err)
		}
		_, err = r.CreateUser("duplicate", "hash")
		if !errors.Is(err, ErrNicknameTaken) {
			t.Fatalf("повторный CreateUser: err = %v, ожидается ErrNicknameTaken", err)
		}
		after, err := r.CountUsers()
		if err != nil {
			t.Fatalf("CountUsers: %v", err)
		}
		if after != before+1 {
			t.Fatalf("пользователей = %d, ожидается %d", after, before+1)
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
	r, db := newRepo(t)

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
	if n := countSessions(t, db); n != 1 {
		t.Fatalf("сессий после дубликата = %d, ожидается 1", n)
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

func TestCreateSessionRequiresExistingUser(t *testing.T) {
	t.Run("FK выключен", func(t *testing.T) {
		r, db := newRepo(t)
		now := time.Now().UTC().Truncate(time.Second)

		err := r.CreateSession("token-hash", 999, now.Add(time.Hour), now)
		if !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("CreateSession: err = %v, ожидается ErrUserNotFound", err)
		}
		if n := countSessions(t, db); n != 0 {
			t.Fatalf("сессий = %d, ожидается 0", n)
		}

		user, err := r.CreateUser("nick", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		if _, err := db.Exec("DELETE FROM users WHERE id = ?", user.ID); err != nil {
			t.Fatalf("удалить пользователя: %v", err)
		}
		err = r.CreateSession("token-hash-deleted", user.ID, now.Add(time.Hour), now)
		if !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("CreateSession удалённого: err = %v, ожидается ErrUserNotFound", err)
		}
		if n := countSessions(t, db); n != 0 {
			t.Fatalf("сессий после удалённого = %d, ожидается 0", n)
		}
	})

	t.Run("FK включён", func(t *testing.T) {
		r, db := newRepo(t)
		if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
			t.Fatalf("включить foreign_keys: %v", err)
		}
		now := time.Now().UTC().Truncate(time.Second)

		err := r.CreateSession("token-hash", 999, now.Add(time.Hour), now)
		if !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("CreateSession: err = %v, ожидается ErrUserNotFound", err)
		}
		if n := countSessions(t, db); n != 0 {
			t.Fatalf("сессий = %d, ожидается 0", n)
		}

		user, err := r.CreateUser("nick", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		if err := r.CreateSession("token-hash", user.ID, now.Add(time.Hour), now); err != nil {
			t.Fatalf("CreateSession существующего: %v", err)
		}
		if n := countSessions(t, db); n != 1 {
			t.Fatalf("сессий = %d, ожидается 1", n)
		}
	})
}

func TestDeleteExpiredSession(t *testing.T) {
	r, db := newRepo(t)
	user, err := r.CreateUser("nick", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	expiresAt := now.Add(time.Hour)
	if err := r.CreateSession("token-hash", user.ID, expiresAt, now); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	if err := r.DeleteExpiredSession("token-hash", expiresAt.Add(-time.Nanosecond)); err != nil {
		t.Fatalf("DeleteExpiredSession до срока: %v", err)
	}
	if n := countSessions(t, db); n != 1 {
		t.Fatalf("сессий до срока = %d, ожидается 1", n)
	}

	if err := r.DeleteExpiredSession("token-hash", expiresAt); err != nil {
		t.Fatalf("DeleteExpiredSession на границе: %v", err)
	}
	if n := countSessions(t, db); n != 0 {
		t.Fatalf("сессий на границе = %d, ожидается 0", n)
	}

	if err := r.DeleteExpiredSession("token-hash", expiresAt); err != nil {
		t.Fatalf("повторный DeleteExpiredSession: %v", err)
	}
	if err := r.DeleteExpiredSession("нет-такого", expiresAt); err != nil {
		t.Fatalf("DeleteExpiredSession неизвестного токена: %v", err)
	}
}

func TestDeleteOrphanSession(t *testing.T) {
	t.Run("осиротевшая сессия при FK выключен", func(t *testing.T) {
		r, db := newRepo(t)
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
		if n := countSessions(t, db); n != 1 {
			t.Fatalf("сессий до очистки = %d, ожидается 1", n)
		}

		if err := r.DeleteOrphanSession("token-hash"); err != nil {
			t.Fatalf("DeleteOrphanSession: %v", err)
		}
		if n := countSessions(t, db); n != 0 {
			t.Fatalf("сессий после очистки = %d, ожидается 0", n)
		}
		if err := r.DeleteOrphanSession("token-hash"); err != nil {
			t.Fatalf("повторный DeleteOrphanSession: %v", err)
		}
	})

	t.Run("неизвестный токен не пишет", func(t *testing.T) {
		r, db := newRepo(t)
		if _, err := db.Exec("PRAGMA query_only = ON"); err != nil {
			t.Fatalf("включить query_only: %v", err)
		}
		if err := r.DeleteOrphanSession("нет-такого"); err != nil {
			t.Fatalf("DeleteOrphanSession неизвестного токена: %v", err)
		}
		if _, err := db.Exec("PRAGMA query_only = OFF"); err != nil {
			t.Fatalf("выключить query_only: %v", err)
		}
	})

	t.Run("сессия существующего пользователя сохраняется", func(t *testing.T) {
		r, db := newRepo(t)
		user, err := r.CreateUser("nick", "hash")
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		if err := r.CreateSession("token-hash", user.ID, now.Add(time.Hour), now); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}
		if _, err := db.Exec("PRAGMA query_only = ON"); err != nil {
			t.Fatalf("включить query_only: %v", err)
		}
		if err := r.DeleteOrphanSession("token-hash"); err != nil {
			t.Fatalf("DeleteOrphanSession существующей сессии: %v", err)
		}
		if _, err := db.Exec("PRAGMA query_only = OFF"); err != nil {
			t.Fatalf("выключить query_only: %v", err)
		}
		if n := countSessions(t, db); n != 1 {
			t.Fatalf("сессий = %d, ожидается 1", n)
		}
	})
}

func TestDeleteExpiredSessions(t *testing.T) {
	r, db := newRepo(t)
	user, err := r.CreateUser("nick", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	if err := r.CreateSession("expired", user.ID, now.Add(-time.Hour), now.Add(-2*time.Hour)); err != nil {
		t.Fatalf("CreateSession expired: %v", err)
	}
	if err := r.CreateSession("boundary", user.ID, now, now.Add(-time.Hour)); err != nil {
		t.Fatalf("CreateSession boundary: %v", err)
	}
	if err := r.CreateSession("future", user.ID, now.Add(time.Hour), now); err != nil {
		t.Fatalf("CreateSession future: %v", err)
	}
	if n := countSessions(t, db); n != 3 {
		t.Fatalf("сессий до очистки = %d, ожидается 3", n)
	}

	deleted, err := r.DeleteExpiredSessions(now)
	if err != nil {
		t.Fatalf("DeleteExpiredSessions: %v", err)
	}
	if deleted != 2 {
		t.Fatalf("удалено сессий = %d, ожидается 2", deleted)
	}
	if n := countSessions(t, db); n != 1 {
		t.Fatalf("сессий после очистки = %d, ожидается 1", n)
	}
	if _, _, err := r.GetUserBySessionHash("future"); err != nil {
		t.Fatalf("действующая сессия недоступна: %v", err)
	}

	deleted, err = r.DeleteExpiredSessions(now)
	if err != nil {
		t.Fatalf("повторный DeleteExpiredSessions: %v", err)
	}
	if deleted != 0 {
		t.Fatalf("повторно удалено сессий = %d, ожидается 0", deleted)
	}
	if n := countSessions(t, db); n != 1 {
		t.Fatalf("сессий после повторной очистки = %d, ожидается 1", n)
	}
}

func TestCreatedAtParseError(t *testing.T) {
	t.Run("GetUserByNickname", func(t *testing.T) {
		r, db := newRepo(t)
		if _, err := db.Exec(
			"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, ?, ?)",
			"broken", "hash", "not-a-time",
		); err != nil {
			t.Fatalf("вставить пользователя: %v", err)
		}

		got, err := r.GetUserByNickname("broken")
		if err == nil {
			t.Fatalf("GetUserByNickname вернул пользователя %+v, ожидается ошибка", got)
		}
		if errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("ошибка парсинга ошибочно равна sql.ErrNoRows: %v", err)
		}
		if isBusyOrLocked(err) {
			t.Fatalf("ошибка парсинга ошибочно классифицирована как busy: %v", err)
		}
		if !strings.Contains(err.Error(), "created_at") {
			t.Fatalf("ошибка %q не содержит контекста created_at", err)
		}
	})

	t.Run("GetUserBySessionHash", func(t *testing.T) {
		r, db := newRepo(t)
		now := time.Now().UTC().Truncate(time.Second)
		res, err := db.Exec(
			"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, ?, ?)",
			"broken", "hash", "not-a-time",
		)
		if err != nil {
			t.Fatalf("вставить пользователя: %v", err)
		}
		userID, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("LastInsertId: %v", err)
		}
		if _, err := db.Exec(
			"INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)",
			"token-hash", userID, now.Add(time.Hour).Format(time.RFC3339), now.Format(time.RFC3339),
		); err != nil {
			t.Fatalf("вставить сессию: %v", err)
		}

		got, exp, err := r.GetUserBySessionHash("token-hash")
		if err == nil {
			t.Fatalf("GetUserBySessionHash вернул пользователя %+v и срок %v, ожидается ошибка", got, exp)
		}
		if errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("ошибка парсинга ошибочно равна sql.ErrNoRows: %v", err)
		}
		if isBusyOrLocked(err) {
			t.Fatalf("ошибка парсинга ошибочно классифицирована как busy: %v", err)
		}
		if !strings.Contains(err.Error(), "created_at") {
			t.Fatalf("ошибка %q не содержит контекста created_at", err)
		}
	})
}
