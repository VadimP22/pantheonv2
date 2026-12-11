package auth

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"backend/internal/testdb"
	model "backend/model/auth"
	repo "backend/repository/auth"
)

// newEnv собирает сервис аутентификации поверх тестовой БД.
func newEnv(t *testing.T) (*AuthService, *repo.AuthRepository, *sql.DB) {
	t.Helper()
	db := testdb.New(t)
	r := repo.New(db)
	return New(r), r, db
}

// seedUser создаёт пользователя с bcrypt-хешем пароля.
func seedUser(t *testing.T, r *repo.AuthRepository, nickname, password string) model.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	u, err := r.CreateUser(nickname, string(hash))
	if err != nil {
		t.Fatalf("создать пользователя: %v", err)
	}
	return u
}

func TestLoginValidation(t *testing.T) {
	svc, _, _ := newEnv(t)

	tests := []struct {
		name string
		in   model.LoginInput
	}{
		{name: "пустой никнейм", in: model.LoginInput{Nickname: "", Password: "secret"}},
		{name: "пустой пароль", in: model.LoginInput{Nickname: "neo", Password: ""}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, _, err := svc.Login(tc.in); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}
}

func TestLoginWrongPassword(t *testing.T) {
	svc, r, _ := newEnv(t)
	seedUser(t, r, "neo", "secret")

	if _, _, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "wrong"}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("ожидалась ErrInvalidCredentials, получено %v", err)
	}
}

func TestLoginUnknownUser(t *testing.T) {
	svc, _, _ := newEnv(t)

	if _, _, _, err := svc.Login(model.LoginInput{Nickname: "ghost", Password: "x"}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("ожидалась ErrInvalidCredentials, получено %v", err)
	}
}

func TestLoginMe(t *testing.T) {
	tests := []struct {
		name     string
		remember bool
		want     time.Duration
	}{
		{name: "без «запомнить»", remember: false, want: 12 * time.Hour},
		{name: "с «запомнить»", remember: true, want: 30 * 24 * time.Hour},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, r, _ := newEnv(t)
			seedUser(t, r, "neo", "secret")

			before := time.Now().UTC()
			user, token, expires, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret", Remember: tc.remember})
			if err != nil {
				t.Fatalf("Login: %v", err)
			}
			if user.Nickname != "neo" {
				t.Fatalf("Nickname = %q, ожидается neo", user.Nickname)
			}
			if token == "" {
				t.Fatal("токен пустой")
			}

			diff := expires.Sub(before)
			if diff < tc.want-time.Minute || diff > tc.want+time.Minute {
				t.Fatalf("TTL = %v, ожидается ≈ %v", diff, tc.want)
			}

			me, err := svc.Me(token)
			if err != nil {
				t.Fatalf("Me: %v", err)
			}
			if me.ID != user.ID {
				t.Fatalf("Me.ID = %d, ожидается %d", me.ID, user.ID)
			}
		})
	}
}

func TestMeUnauthorized(t *testing.T) {
	svc, _, _ := newEnv(t)

	if _, err := svc.Me(""); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me(\"\"): ожидалась ErrUnauthorized, получено %v", err)
	}
	if _, err := svc.Me("bogus-token"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me(bogus): ожидалась ErrUnauthorized, получено %v", err)
	}
}

func TestMeExpiredDeletesSession(t *testing.T) {
	svc, r, db := newEnv(t)
	seedUser(t, r, "neo", "secret")

	_, token, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	past := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	if _, err := db.Exec("UPDATE sessions SET expires_at = ? WHERE token_hash = ?", past, hashToken(token)); err != nil {
		t.Fatalf("просрочить сессию: %v", err)
	}

	if _, err := svc.Me(token); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me просроченной сессии: ожидалась ErrUnauthorized, получено %v", err)
	}

	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&n); err != nil {
		t.Fatalf("посчитать сессии: %v", err)
	}
	if n != 0 {
		t.Fatalf("сессий после ленивого удаления = %d, ожидается 0", n)
	}
}

func TestLogout(t *testing.T) {
	svc, r, _ := newEnv(t)
	seedUser(t, r, "neo", "secret")

	_, token, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	if err := svc.Logout(token); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if _, err := svc.Me(token); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me после Logout: ожидалась ErrUnauthorized, получено %v", err)
	}

	if err := svc.Logout(""); err != nil {
		t.Fatalf("Logout пустого токена вернул ошибку: %v", err)
	}
	if err := svc.Logout(token); err != nil {
		t.Fatalf("повторный Logout вернул ошибку: %v", err)
	}
}
