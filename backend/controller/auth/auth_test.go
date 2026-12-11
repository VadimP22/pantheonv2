package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"backend/dto"
	"backend/internal/testdb"
	"backend/lib"
	repo "backend/repository/auth"
	svc "backend/services/auth"
)

// newTestMux собирает реальную проводку (repo -> svc -> контроллер) на in-memory БД.
func newTestMux(t *testing.T) (*http.ServeMux, *repo.AuthRepository) {
	t.Helper()

	db := testdb.New(t)
	r := repo.New(db)
	ctrl := New(svc.New(r))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, r
}

// do отправляет запрос через mux и возвращает recorder.
func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// doWithCookie отправляет запрос с cookie сессии (или без, если cookie == nil).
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

// decode разбирает тело ответа в значение типа T.
func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil {
		t.Fatalf("декодировать тело: %v (body=%q)", err, rec.Body.String())
	}
	return v
}

// createUser создаёт пользователя admin со стандартным паролем.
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

// sessionCookieFrom возвращает cookie сессии из ответа login.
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

// login выполняет вход и возвращает cookie сессии.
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
		mux, r := newTestMux(t)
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
		mux, r := newTestMux(t)
		createUser(t, r)

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"wrong"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("пустые учётные данные", func(t *testing.T) {
		mux, _ := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"","password":""}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("битый json", func(t *testing.T) {
		mux, _ := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestAuthLogout(t *testing.T) {
	mux, r := newTestMux(t)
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
	mux, r := newTestMux(t)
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

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"неверные учётные данные", svc.ErrInvalidCredentials, http.StatusUnauthorized},
		{"неавторизован", svc.ErrUnauthorized, http.StatusUnauthorized},
		{"невалидный ввод", svc.ErrInvalidInput, http.StatusBadRequest},
		{"непредвиденная", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeServiceError(rec, tc.err)

			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, tc.want)
			}
			body := decode[map[string]string](t, rec)
			if _, ok := body["error"]; !ok {
				t.Fatalf("в теле нет ключа error: %v", body)
			}
		})
	}
}
