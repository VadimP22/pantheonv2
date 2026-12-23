package auth

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"backend/dto"
	"backend/internal/testdb"
	"backend/lib"
	repo "backend/repository/auth"
	svc "backend/services/auth"
)

func newTestMux(t *testing.T) (*http.ServeMux, *repo.AuthRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	r := repo.New(db)
	ctrl := New(svc.New(r))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, r, db
}

func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func doWithCookie(t *testing.T, h http.Handler, method, target string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil {
		t.Fatalf("декодировать тело: %v (body=%q)", err, rec.Body.String())
	}
	return v
}

func createUser(t *testing.T, r *repo.AuthRepository) {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte("s3cret"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("захэшировать пароль: %v", err)
	}
	if _, err := r.CreateUser("admin", string(hash)); err != nil {
		t.Fatalf("создать пользователя: %v", err)
	}
}

func sessionCookieFrom(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()

	for _, c := range rec.Result().Cookies() {
		if c.Name == lib.SessionCookieName {
			return c
		}
	}
	t.Fatalf("cookie %q не найдена в Set-Cookie", lib.SessionCookieName)
	return nil
}

func login(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()

	rec := do(t, h, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"s3cret"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("login: статус %d, ожидается %d", rec.Code, http.StatusOK)
	}
	return sessionCookieFrom(t, rec)
}

func TestAuthLogin(t *testing.T) {
	t.Run("успешный вход", func(t *testing.T) {
		mux, r, _ := newTestMux(t)
		createUser(t, r)

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"s3cret"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}

		cookie := sessionCookieFrom(t, rec)
		if cookie.Value == "" {
			t.Fatal("значение cookie сессии пустое")
		}

		got := decode[dto.UserDTO](t, rec)
		if got.ID == 0 || got.Nickname != "admin" {
			t.Fatalf("ответ = %+v, ожидается непустой id и nickname=admin", got)
		}
	})

	t.Run("неверный пароль", func(t *testing.T) {
		mux, r, _ := newTestMux(t)
		createUser(t, r)

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"wrong"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("пустые учётные данные", func(t *testing.T) {
		mux, _, _ := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"","password":""}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("битый json", func(t *testing.T) {
		mux, _, _ := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestAuthLogout(t *testing.T) {
	mux, r, _ := newTestMux(t)
	createUser(t, r)

	t.Run("без cookie идемпотентно", func(t *testing.T) {
		rec := doWithCookie(t, mux, http.MethodPost, "/api/auth/logout", nil)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
	})

	t.Run("с cookie", func(t *testing.T) {
		cookie := login(t, mux)

		rec := doWithCookie(t, mux, http.MethodPost, "/api/auth/logout", cookie)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}

		me := doWithCookie(t, mux, http.MethodGet, "/api/auth/me", cookie)
		if me.Code != http.StatusUnauthorized {
			t.Fatalf("me после logout: статус %d, ожидается %d", me.Code, http.StatusUnauthorized)
		}
	})
}

func TestAuthMe(t *testing.T) {
	mux, r, _ := newTestMux(t)
	createUser(t, r)

	t.Run("без cookie", func(t *testing.T) {
		rec := doWithCookie(t, mux, http.MethodGet, "/api/auth/me", nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("с валидной сессией", func(t *testing.T) {
		cookie := login(t, mux)

		rec := doWithCookie(t, mux, http.MethodGet, "/api/auth/me", cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.UserDTO](t, rec)
		if got.Nickname != "admin" || got.ID == 0 {
			t.Fatalf("ответ = %+v, ожидается непустой id и nickname=admin", got)
		}
	})
}

func TestAuthLoginServiceError(t *testing.T) {
	mux, _, db := newTestMux(t)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}

	rec := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"s3cret"}`)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
	}
	raw := rec.Body.String()
	body := decode[map[string]string](t, rec)
	if len(body) != 1 || body["error"] != "internal error" {
		t.Fatalf("тело = %v, ожидается только internal error", body)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Fatalf("неожиданная cookie: %v", rec.Result().Cookies())
	}
	lower := strings.ToLower(raw)
	if strings.Contains(lower, "sql") || strings.Contains(lower, "closed") {
		t.Fatalf("в теле утечка внутренней ошибки: %q", raw)
	}
}

func TestAuthLogoutServiceError(t *testing.T) {
	mux, r, db := newTestMux(t)
	createUser(t, r)
	cookie := login(t, mux)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}

	rec := doWithCookie(t, mux, http.MethodPost, "/api/auth/logout", cookie)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
	}
	raw := rec.Body.String()
	body := decode[map[string]string](t, rec)
	if len(body) != 1 || body["error"] != "internal error" {
		t.Fatalf("тело = %v, ожидается только internal error", body)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Fatalf("неожиданная cookie: %v", rec.Result().Cookies())
	}
	lower := strings.ToLower(raw)
	if strings.Contains(lower, "sql") || strings.Contains(lower, "closed") {
		t.Fatalf("в теле утечка внутренней ошибки: %q", raw)
	}
}

func TestAuthMeServiceError(t *testing.T) {
	mux, _, db := newTestMux(t)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}
	cookie := &http.Cookie{Name: lib.SessionCookieName, Value: "bogus"}

	rec := doWithCookie(t, mux, http.MethodGet, "/api/auth/me", cookie)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
	}
	raw := rec.Body.String()
	body := decode[map[string]string](t, rec)
	if len(body) != 1 || body["error"] != "internal error" {
		t.Fatalf("тело = %v, ожидается только internal error", body)
	}
	lower := strings.ToLower(raw)
	if strings.Contains(lower, "sql") || strings.Contains(lower, "closed") {
		t.Fatalf("в теле утечка внутренней ошибки: %q", raw)
	}
}

func TestAuthMeCookies(t *testing.T) {
	t.Run("неизвестная cookie", func(t *testing.T) {
		mux, _, _ := newTestMux(t)
		cookie := &http.Cookie{Name: lib.SessionCookieName, Value: "bogus"}
		rec := doWithCookie(t, mux, http.MethodGet, "/api/auth/me", cookie)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		body := decode[map[string]string](t, rec)
		if len(body) != 1 || body["error"] != "auth: unauthorized" {
			t.Fatalf("тело = %v, ожидается auth: unauthorized", body)
		}
	})

	t.Run("истёкшая cookie", func(t *testing.T) {
		mux, r, db := newTestMux(t)
		createUser(t, r)
		cookie := login(t, mux)
		past := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
		if _, err := db.Exec("UPDATE sessions SET expires_at = ?", past); err != nil {
			t.Fatalf("просрочить сессию: %v", err)
		}

		rec := doWithCookie(t, mux, http.MethodGet, "/api/auth/me", cookie)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		body := decode[map[string]string](t, rec)
		if len(body) != 1 || body["error"] != "auth: unauthorized" {
			t.Fatalf("тело = %v, ожидается auth: unauthorized", body)
		}
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&n); err != nil {
			t.Fatalf("посчитать сессии: %v", err)
		}
		if n != 0 {
			t.Fatalf("сессий = %d, ожидается 0", n)
		}
	})
}

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		want      int
		wantError string
		forbidden string
	}{
		{"неверные учётные данные", svc.ErrInvalidCredentials, http.StatusUnauthorized, "Неверный никнейм или пароль", ""},
		{"обёрнутые неверные учётные данные", fmt.Errorf("wrap: %w", svc.ErrInvalidCredentials), http.StatusUnauthorized, "Неверный никнейм или пароль", ""},
		{"неавторизован", svc.ErrUnauthorized, http.StatusUnauthorized, "auth: unauthorized", ""},
		{"обёрнутый неавторизован", fmt.Errorf("wrap: %w", svc.ErrUnauthorized), http.StatusUnauthorized, "auth: unauthorized", ""},
		{"невалидный ввод", svc.ErrInvalidInput, http.StatusBadRequest, "auth: invalid input", ""},
		{"обёрнутый невалидный ввод", fmt.Errorf("wrap: %w", svc.ErrInvalidInput), http.StatusBadRequest, "auth: invalid input", ""},
		{"непредвиденная", errors.New("boom"), http.StatusInternalServerError, "internal error", "boom"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeServiceError(rec, tc.err)
			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, tc.want)
			}
			raw := rec.Body.String()
			body := decode[map[string]string](t, rec)
			if len(body) != 1 || body["error"] != tc.wantError {
				t.Fatalf("тело = %v, ожидается error=%q", body, tc.wantError)
			}
			if tc.forbidden != "" && strings.Contains(raw, tc.forbidden) {
				t.Fatalf("в теле найдено %q: %q", tc.forbidden, raw)
			}
		})
	}
}
