package authguard

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/lib"
	model "backend/model/auth"
	authsvc "backend/services/auth"
)

const validTestCookieValue = "valid-session-cookie-token"

type fakeChecker struct {
	user  model.User
	err   error
	token string
}

func (f *fakeChecker) Me(token string) (model.User, error) {
	f.token = token
	if f.err != nil {
		return model.User{}, f.err
	}
	if token == "" {
		return model.User{}, authsvc.ErrUnauthorized
	}
	return f.user, nil
}

type spy struct {
	called  bool
	hasUser bool
	user    model.User
}

func (s *spy) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.called = true
		s.user, s.hasUser = lib.UserFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})
}

func request(method, target, cookie string) *http.Request {
	req := httptest.NewRequest(method, target, nil)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: lib.SessionCookieName, Value: cookie})
	}
	return req
}

func TestAuthGuardFailsClosed(t *testing.T) {
	t.Run("нет cookie", func(t *testing.T) {
		s := &spy{}
		checker := &fakeChecker{user: model.User{ID: 1}}
		h := New(checker)(s.handler())

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, request(http.MethodGet, "/api/tasks", ""))

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		if s.called {
			t.Fatal("downstream вызван без валидной сессии")
		}
	})

	t.Run("невалидная сессия", func(t *testing.T) {
		s := &spy{}
		checker := &fakeChecker{err: authsvc.ErrUnauthorized}
		h := New(checker)(s.handler())

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, request(http.MethodGet, "/api/tasks", "bad-token"))

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		if s.called {
			t.Fatal("downstream вызван при невалидной сессии")
		}
		if checker.token != "bad-token" {
			t.Fatalf("checker получил токен %q, ожидается bad-token", checker.token)
		}
	})
}

func TestAuthGuardInjectsUser(t *testing.T) {
	want := model.User{ID: 7, Nickname: "neo"}
	s := &spy{}
	checker := &fakeChecker{user: want}
	h := New(checker)(s.handler())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, request(http.MethodGet, "/api/tasks", "valid-token"))

	if rec.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
	}
	if !s.called {
		t.Fatal("downstream не вызван при валидной сессии")
	}
	if !s.hasUser || s.user != want {
		t.Fatalf("пользователь в контексте = %+v (hasUser=%v), ожидается %+v", s.user, s.hasUser, want)
	}
	if checker.token != "valid-token" {
		t.Fatalf("checker получил токен %q, ожидается valid-token (cookie %q)",
			checker.token, lib.SessionCookieName)
	}
}

func TestAuthGuardPublicPaths(t *testing.T) {
	public := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/auth/login"},
		{http.MethodPost, "/api/auth/logout"},
		{http.MethodGet, "/api/auth/me"},
	}

	for _, tc := range public {
		t.Run(tc.path, func(t *testing.T) {
			s := &spy{}
			checker := &fakeChecker{err: errors.New("should not be called")}
			h := New(checker)(s.handler())

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, request(tc.method, tc.path, ""))

			if rec.Code != http.StatusOK {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
			}
			if !s.called {
				t.Fatalf("downstream не вызван для публичного пути %s", tc.path)
			}
			if checker.token != "" {
				t.Fatalf("checker вызван для публичного пути %s", tc.path)
			}
		})
	}
}

func TestAuthGuardPublicPathsRequireMethod(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
	}{
		{name: "неверный метод для входа", method: http.MethodGet, path: "/api/auth/login"},
		{name: "неверный метод для выхода", method: http.MethodGet, path: "/api/auth/logout"},
		{name: "неверный метод для проверки сессии", method: http.MethodPost, path: "/api/auth/me"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := &spy{}
			h := New(&fakeChecker{err: authsvc.ErrUnauthorized})(s.handler())

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, request(tc.method, tc.path, ""))

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
			}
			if s.called {
				t.Fatalf("downstream вызван для неверного метода %s %s", tc.method, tc.path)
			}
		})
	}
}

func TestAuthGuardNonPublicAPIPaths(t *testing.T) {
	paths := []string{"/api/tasks", "/api/auth/login/extra"}

	for _, p := range paths {
		t.Run(p, func(t *testing.T) {
			s := &spy{}
			h := New(&fakeChecker{err: authsvc.ErrUnauthorized})(s.handler())

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, request(http.MethodGet, p, ""))

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
			}
			if s.called {
				t.Fatalf("downstream вызван для защищённого пути %s без сессии", p)
			}
		})
	}
}

func TestAuthGuardOptionsBypass(t *testing.T) {
	s := &spy{}
	checker := &fakeChecker{err: errors.New("should not be called")}
	h := New(checker)(s.handler())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, request(http.MethodOptions, "/api/tasks", ""))

	if rec.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
	}
	if !s.called {
		t.Fatal("OPTIONS-запрос не прошёл дальше")
	}
	if checker.token != "" {
		t.Fatal("checker вызван для OPTIONS-запроса")
	}
}

func TestAuthGuardNonAPIPath(t *testing.T) {
	s := &spy{}
	h := New(&fakeChecker{err: errors.New("no session")})(s.handler())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, request(http.MethodGet, "/healthz", ""))

	if rec.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
	}
	if !s.called {
		t.Fatal("не-API путь не прошёл дальше")
	}
}

func TestAuthGuardExactAPIRoot(t *testing.T) {
	s := &spy{}
	h := New(&fakeChecker{err: authsvc.ErrUnauthorized})(s.handler())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, request(http.MethodGet, "/api", ""))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
	}
	if s.called {
		t.Fatal("путь /api прошёл дальше без сессии")
	}
}

func TestAuthGuardUnauthorizedBody(t *testing.T) {
	h := New(&fakeChecker{err: authsvc.ErrUnauthorized})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("downstream не должен вызываться")
	}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, request(http.MethodGet, "/api/tasks", ""))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("тело не JSON: %v", err)
	}
	if len(body) != 1 || body["error"] != "Не авторизован" {
		t.Fatalf("тело = %v, ожидается error=\"Не авторизован\"", body)
	}
}

func TestAuthGuardErrorClassification(t *testing.T) {
	t.Run("обёрнутый unauthorized", func(t *testing.T) {
		s := &spy{}
		checker := &fakeChecker{err: fmt.Errorf("check: %w", authsvc.ErrUnauthorized)}
		h := New(checker)(s.handler())

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, request(http.MethodGet, "/api/tasks", validTestCookieValue))

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		if s.called {
			t.Fatal("downstream вызван при unauthorized")
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("тело не JSON: %v", err)
		}
		if len(body) != 1 || body["error"] != "Не авторизован" {
			t.Fatalf("тело = %v, ожидается error=\"Не авторизован\"", body)
		}
	})

	t.Run("внутренняя ошибка маскируется и логируется", func(t *testing.T) {
		var buf bytes.Buffer
		prev := log.Writer()
		log.SetOutput(&buf)
		t.Cleanup(func() {
			log.SetOutput(prev)
		})

		s := &spy{}
		internalErr := errors.New("boom: secret sql")
		h := New(&fakeChecker{err: internalErr})(s.handler())

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, request(http.MethodGet, "/api/tasks", validTestCookieValue))

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
		}
		if s.called {
			t.Fatal("downstream вызван при внутренней ошибке")
		}
		raw := rec.Body.String()
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("тело не JSON: %v", err)
		}
		if len(body) != 1 || body["error"] != "internal error" {
			t.Fatalf("тело = %v, ожидается только internal error", body)
		}
		if strings.Contains(raw, "boom") || strings.Contains(raw, "secret") || strings.Contains(raw, "sql") {
			t.Fatalf("в теле утечка внутренней ошибки: %q", raw)
		}
		logged := buf.String()
		if !strings.Contains(logged, internalErr.Error()) {
			t.Fatalf("в логе нет текста ошибки: %q", logged)
		}
		if strings.Contains(logged, validTestCookieValue) {
			t.Fatalf("в логе засветился токен cookie: %q", logged)
		}
	})

	t.Run("обёрнутая внутренняя ошибка", func(t *testing.T) {
		var buf bytes.Buffer
		prev := log.Writer()
		log.SetOutput(&buf)
		t.Cleanup(func() {
			log.SetOutput(prev)
		})

		s := &spy{}
		h := New(&fakeChecker{err: fmt.Errorf("repo: %w", errors.New("db down"))})(s.handler())

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, request(http.MethodGet, "/api/tasks", validTestCookieValue))

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
		}
		if s.called {
			t.Fatal("downstream вызван при внутренней ошибке")
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("тело не JSON: %v", err)
		}
		if len(body) != 1 || body["error"] != "internal error" {
			t.Fatalf("тело = %v, ожидается только internal error", body)
		}
		if !strings.Contains(buf.String(), "db down") {
			t.Fatalf("в логе нет текста ошибки: %q", buf.String())
		}
	})
}
