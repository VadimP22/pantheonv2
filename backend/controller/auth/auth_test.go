package auth

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"backend/dto"
	"backend/internal/testdb"
	"backend/lib"
	model "backend/model/auth"
	repo "backend/repository/auth"
	svc "backend/services/auth"
)

func validSessionToken() string {
	raw := make([]byte, 32)
	for i := range raw {
		raw[i] = byte(i + 1)
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}

func loginJSON(t *testing.T, nickname, password string) string {
	t.Helper()
	raw, err := json.Marshal(dto.LoginInputDTO{Nickname: nickname, Password: password})
	if err != nil {
		t.Fatalf("сериализовать тело входа: %v", err)
	}
	return string(raw)
}

func doFromIP(t *testing.T, h http.Handler, remoteAddr, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

type blockingLoginService struct {
	calls     atomic.Int32
	entered   chan struct{}
	release   chan struct{}
	closeOnce sync.Once
}

func (s *blockingLoginService) Login(model.LoginInput) (model.User, string, time.Time, error) {
	s.calls.Add(1)
	s.entered <- struct{}{}
	<-s.release
	return model.User{}, "", time.Time{}, svc.ErrInvalidCredentials
}

func (s *blockingLoginService) Logout(string) error {
	return nil
}

func (s *blockingLoginService) Me(string) (model.User, error) {
	return model.User{}, svc.ErrUnauthorized
}

func (s *blockingLoginService) closeRelease() {
	s.closeOnce.Do(func() {
		close(s.release)
	})
}

func newTestEnv(t *testing.T) (*http.ServeMux, *repo.AuthRepository, *sql.DB, *AuthController) {
	t.Helper()

	db := testdb.New(t)
	r := repo.New(db)
	ctrl := New(svc.New(r))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, r, db, ctrl
}

func newTestMux(t *testing.T) (*http.ServeMux, *repo.AuthRepository, *sql.DB) {
	t.Helper()

	mux, r, db, _ := newTestEnv(t)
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
		body := decode[map[string]string](t, rec)
		if body["error"] != "Неверный никнейм или пароль" {
			t.Fatalf("error = %q, ожидается %q", body["error"], "Неверный никнейм или пароль")
		}
	})

	t.Run("пустые учётные данные", func(t *testing.T) {
		mux, _, _ := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"","password":""}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "Укажите никнейм и пароль" {
			t.Fatalf("error = %q, ожидается %q", body["error"], "Укажите никнейм и пароль")
		}
	})

	t.Run("битый json", func(t *testing.T) {
		mux, _, _ := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "Некорректный формат запроса" {
			t.Fatalf("error = %q, ожидается %q", body["error"], "Некорректный формат запроса")
		}
	})
}

func TestAuthLoginValidation(t *testing.T) {
	baseNow := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	t.Run("невалидные значения не доходят до лимитера и БД", func(t *testing.T) {
		mux, _, db, ctrl := newTestEnv(t)
		ctrl.limiter = newLoginLimiter(1, 1, 15*time.Minute, func() time.Time { return baseNow })
		if err := db.Close(); err != nil {
			t.Fatalf("закрыть БД: %v", err)
		}

		invalid := []struct {
			name     string
			nickname string
			password string
		}{
			{"пустой никнейм", "", "secret"},
			{"пробельный никнейм", "   ", "secret"},
			{"никнейм 65 rune", strings.Repeat("я", 65), "secret"},
			{"пустой пароль", "admin", ""},
			{"пароль 73 байта", "admin", strings.Repeat("p", 73)},
		}
		for _, tc := range invalid {
			t.Run(tc.name, func(t *testing.T) {
				rec := do(t, mux, http.MethodPost, "/api/auth/login", loginJSON(t, tc.nickname, tc.password))
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("статус = %d, ожидается %d: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
				}
				body := decode[map[string]string](t, rec)
				if len(body) != 1 || body["error"] != "Укажите никнейм и пароль" {
					t.Fatalf("тело = %v, ожидается ошибка невалидного ввода", body)
				}
			})
		}
		if n := limiterEntriesCount(ctrl.limiter); n != 0 {
			t.Fatalf("записей лимитера после невалидного ввода = %d, ожидается 0", n)
		}

		rec := do(t, mux, http.MethodPost, "/api/auth/login", loginJSON(t, strings.Repeat("я", 64), strings.Repeat("p", 72)))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("граничные длины должны дойти до закрытой БД: статус = %d, тело = %s", rec.Code, rec.Body.String())
		}
		body := decode[map[string]string](t, rec)
		if len(body) != 1 || body["error"] != "internal error" {
			t.Fatalf("тело = %v, ожидается только internal error", body)
		}
		if n := limiterEntriesCount(ctrl.limiter); n != 0 {
			t.Fatalf("записей лимитера после ошибки сервиса = %d, ожидается 0", n)
		}
	})
}

func TestAuthLoginConcurrentReservations(t *testing.T) {
	const (
		workers = 20
		allowed = 5
	)
	baseNow := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	remoteAddr := "203.0.113.50:1234"

	stub := &blockingLoginService{
		entered: make(chan struct{}, workers),
		release: make(chan struct{}),
	}
	t.Cleanup(stub.closeRelease)

	ctrl := &AuthController{
		svc:     stub,
		limiter: newLoginLimiter(5, 20, 15*time.Minute, func() time.Time { return baseNow }),
	}
	mux := http.NewServeMux()
	ctrl.Register(mux)
	body := loginJSON(t, "admin", "wrong")

	start := make(chan struct{})
	results := make(chan *httptest.ResponseRecorder, workers)
	for i := 0; i < workers; i++ {
		go func() {
			<-start
			req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(body))
			req.RemoteAddr = remoteAddr
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			results <- rec
		}()
	}
	close(start)

	for i := 0; i < allowed; i++ {
		select {
		case <-stub.entered:
		case <-time.After(5 * time.Second):
			t.Fatalf("сервис получил меньше %d параллельных вызовов", i+1)
		}
	}

	for i := 0; i < workers-allowed; i++ {
		select {
		case rec := <-results:
			if rec.Code != http.StatusTooManyRequests {
				t.Fatalf("лишняя попытка: статус = %d, ожидается %d: %s", rec.Code, http.StatusTooManyRequests, rec.Body.String())
			}
			retryAfterSecondsFromHeader(t, rec)
		case <-time.After(5 * time.Second):
			t.Fatalf("не дождались %d ответов 429", workers-allowed)
		}
	}

	if got := stub.calls.Load(); got != allowed {
		t.Fatalf("вызовов сервиса до release = %d, ожидается %d", got, allowed)
	}

	stub.closeRelease()

	for i := 0; i < allowed; i++ {
		select {
		case rec := <-results:
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("допущенная попытка: статус = %d, ожидается %d: %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("не дождались %d ответов 401", allowed)
		}
	}

	if got := stub.calls.Load(); got != allowed {
		t.Fatalf("вызовов сервиса после release = %d, ожидается %d", got, allowed)
	}

	rec := doFromIP(t, mux, remoteAddr, http.MethodPost, "/api/auth/login", body)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("запрос после исчерпания лимита: статус = %d, ожидается %d", rec.Code, http.StatusTooManyRequests)
	}
	retryAfterSecondsFromHeader(t, rec)
	if got := stub.calls.Load(); got != allowed {
		t.Fatalf("заблокированный запрос дошёл до сервиса: вызовов = %d, ожидается %d", got, allowed)
	}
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
	cookie := &http.Cookie{Name: lib.SessionCookieName, Value: validSessionToken()}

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

func TestAuthMeMalformedTokenNoDB(t *testing.T) {
	valid := validSessionToken()
	cases := []struct {
		name  string
		value string
	}{
		{"короткий токен", "bogus"},
		{"длинный токен", strings.Repeat("A", 5000)},
		{"паддинг", valid[:42] + "="},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, _, db, _ := newTestEnv(t)
			if err := db.Close(); err != nil {
				t.Fatalf("закрыть БД: %v", err)
			}
			cookie := &http.Cookie{Name: lib.SessionCookieName, Value: tc.value}

			rec := doWithCookie(t, mux, http.MethodGet, "/api/auth/me", cookie)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("статус = %d, ожидается %d: %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
			}
			body := decode[map[string]string](t, rec)
			if len(body) != 1 || body["error"] != "Требуется авторизация" {
				t.Fatalf("тело = %v, ожидается Требуется авторизация", body)
			}
			cleared := sessionCookieFrom(t, rec)
			if cleared.Value != "" || cleared.MaxAge != -1 {
				t.Fatalf("очищающая cookie = %+v, ожидается пустое значение и MaxAge=-1", cleared)
			}
		})
	}
}

func TestAuthLogoutMalformedTokenNoDB(t *testing.T) {
	valid := validSessionToken()
	cases := []struct {
		name  string
		value string
	}{
		{"короткий токен", "bogus"},
		{"длинный токен", strings.Repeat("A", 5000)},
		{"паддинг", valid[:42] + "="},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, _, db, _ := newTestEnv(t)
			if err := db.Close(); err != nil {
				t.Fatalf("закрыть БД: %v", err)
			}
			cookie := &http.Cookie{Name: lib.SessionCookieName, Value: tc.value}

			rec := doWithCookie(t, mux, http.MethodPost, "/api/auth/logout", cookie)
			if rec.Code != http.StatusNoContent {
				t.Fatalf("статус = %d, ожидается %d: %s", rec.Code, http.StatusNoContent, rec.Body.String())
			}
			cleared := sessionCookieFrom(t, rec)
			if cleared.Value != "" || cleared.MaxAge != -1 {
				t.Fatalf("очищающая cookie = %+v, ожидается пустое значение и MaxAge=-1", cleared)
			}
		})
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
		if len(body) != 1 || body["error"] != "Требуется авторизация" {
			t.Fatalf("тело = %v, ожидается Требуется авторизация", body)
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
		if len(body) != 1 || body["error"] != "Требуется авторизация" {
			t.Fatalf("тело = %v, ожидается Требуется авторизация", body)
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
		{"неверные учётные данные", svc.ErrInvalidCredentials, http.StatusUnauthorized, "Неверный никнейм или пароль", "auth:"},
		{"обёрнутые неверные учётные данные", fmt.Errorf("wrap: %w", svc.ErrInvalidCredentials), http.StatusUnauthorized, "Неверный никнейм или пароль", "auth:"},
		{"неавторизован", svc.ErrUnauthorized, http.StatusUnauthorized, "Требуется авторизация", "auth:"},
		{"обёрнутый неавторизован", fmt.Errorf("wrap: %w", svc.ErrUnauthorized), http.StatusUnauthorized, "Требуется авторизация", "auth:"},
		{"невалидный ввод", svc.ErrInvalidInput, http.StatusBadRequest, "Укажите никнейм и пароль", "auth:"},
		{"обёрнутый невалидный ввод", fmt.Errorf("wrap: %w", svc.ErrInvalidInput), http.StatusBadRequest, "Укажите никнейм и пароль", "auth:"},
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

func retryAfterSecondsFromHeader(t *testing.T, rec *httptest.ResponseRecorder) int {
	t.Helper()

	value := rec.Header().Get("Retry-After")
	secs, err := strconv.Atoi(value)
	if err != nil || secs < 1 {
		t.Fatalf("Retry-After = %q, ожидается целое число >= 1", value)
	}
	return secs
}

func limiterEntriesCount(l *loginLimiter) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries)
}

func TestAuthLoginRateLimit(t *testing.T) {
	baseNow := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	t.Run("блокировка по никнейму", func(t *testing.T) {
		mux, r, _, ctrl := newTestEnv(t)
		createUser(t, r)
		ctrl.limiter = newLoginLimiter(2, 20, 15*time.Minute, func() time.Time { return baseNow })

		for i := 0; i < 2; i++ {
			rec := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"wrong"}`)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("попытка %d: статус = %d, ожидается %d", i+1, rec.Code, http.StatusUnauthorized)
			}
		}

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"wrong"}`)
		if rec.Code != http.StatusTooManyRequests {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusTooManyRequests)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "Слишком много попыток входа, попробуйте позже" {
			t.Fatalf("error = %q, ожидается сообщение о лимите", body["error"])
		}
		retryAfterSecondsFromHeader(t, rec)

		other := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"ghost","password":"wrong"}`)
		if other.Code == http.StatusTooManyRequests {
			t.Fatal("другой никнейм ошибочно заблокирован")
		}
	})

	t.Run("блокировка по IP", func(t *testing.T) {
		mux, _, _, ctrl := newTestEnv(t)
		ctrl.limiter = newLoginLimiter(100, 2, 15*time.Minute, func() time.Time { return baseNow })

		for i, nickname := range []string{"user1", "user2"} {
			rec := do(t, mux, http.MethodPost, "/api/auth/login",
				`{"nickname":"`+nickname+`","password":"wrong"}`)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("попытка %d: статус = %d, ожидается %d", i+1, rec.Code, http.StatusUnauthorized)
			}
		}

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"user3","password":"wrong"}`)
		if rec.Code != http.StatusTooManyRequests {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusTooManyRequests)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "Слишком много попыток входа, попробуйте позже" {
			t.Fatalf("error = %q, ожидается сообщение о лимите", body["error"])
		}
		retryAfterSecondsFromHeader(t, rec)
	})

	t.Run("успех сбрасывает никнейм", func(t *testing.T) {
		mux, r, _, ctrl := newTestEnv(t)
		createUser(t, r)
		ctrl.limiter = newLoginLimiter(2, 20, 15*time.Minute, func() time.Time { return baseNow })

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"wrong"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("первая неудача: статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		login(t, mux)

		rec = do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"wrong"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("неудача после успеха: статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		login(t, mux)
	})

	t.Run("окно истекло", func(t *testing.T) {
		mux, r, _, ctrl := newTestEnv(t)
		createUser(t, r)
		fakeNow := baseNow
		ctrl.limiter = newLoginLimiter(1, 20, 15*time.Minute, func() time.Time { return fakeNow })

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"wrong"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("первая попытка: статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		rec = do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"wrong"}`)
		if rec.Code != http.StatusTooManyRequests {
			t.Fatalf("вторая попытка: статус = %d, ожидается %d", rec.Code, http.StatusTooManyRequests)
		}

		fakeNow = fakeNow.Add(15 * time.Minute)
		rec = do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"wrong"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("после окна: статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		rec = do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"wrong"}`)
		if rec.Code != http.StatusTooManyRequests {
			t.Fatalf("повтор после нового окна: статус = %d, ожидается %d", rec.Code, http.StatusTooManyRequests)
		}
	})

	t.Run("много успешных входов с одного IP", func(t *testing.T) {
		mux, r, _, ctrl := newTestEnv(t)
		createUser(t, r)
		ctrl.limiter = newLoginLimiter(2, 1, 15*time.Minute, func() time.Time { return baseNow })

		for i := 0; i < 5; i++ {
			login(t, mux)
		}
	})

	t.Run("400 не учитываются", func(t *testing.T) {
		mux, _, _, ctrl := newTestEnv(t)
		ctrl.limiter = newLoginLimiter(1, 1, 15*time.Minute, func() time.Time { return baseNow })

		for _, body := range []string{`{`, `{`, `{"nickname":"","password":""}`, `{"nickname":"","password":""}`} {
			rec := do(t, mux, http.MethodPost, "/api/auth/login", body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
		}
		if retry, blocked := ctrl.limiter.retryAfter("192.0.2.1", ""); blocked || retry != 0 {
			t.Fatalf("после 400 limiter заблокировал: blocked=%v retry=%v", blocked, retry)
		}
		if n := limiterEntriesCount(ctrl.limiter); n != 0 {
			t.Fatalf("записей лимитера после 400 = %d, ожидается 0", n)
		}
	})

	t.Run("500 не учитываются", func(t *testing.T) {
		mux, r, db, ctrl := newTestEnv(t)
		createUser(t, r)
		ctrl.limiter = newLoginLimiter(1, 1, 15*time.Minute, func() time.Time { return baseNow })
		if err := db.Close(); err != nil {
			t.Fatalf("закрыть БД: %v", err)
		}

		rec := do(t, mux, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"wrong"}`)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "internal error" {
			t.Fatalf("error = %q, ожидается %q", body["error"], "internal error")
		}
		if retry, blocked := ctrl.limiter.retryAfter("192.0.2.1", "admin"); blocked || retry != 0 {
			t.Fatalf("после 500 limiter заблокировал: blocked=%v retry=%v", blocked, retry)
		}
		if n := limiterEntriesCount(ctrl.limiter); n != 0 {
			t.Fatalf("записей лимитера после 500 = %d, ожидается 0", n)
		}
	})
}

func TestAuthMeCookieClearing(t *testing.T) {
	t.Run("просроченная cookie", func(t *testing.T) {
		mux, r, db, _ := newTestEnv(t)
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
		if body["error"] != "Требуется авторизация" {
			t.Fatalf("error = %q, ожидается %q", body["error"], "Требуется авторизация")
		}
		cleared := sessionCookieFrom(t, rec)
		if cleared.Value != "" || cleared.MaxAge != -1 || cleared.Path != "/" || !cleared.HttpOnly {
			t.Fatalf("очищающая cookie = %+v, ожидается пустое значение, MaxAge=-1, Path=/, HttpOnly", cleared)
		}
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&n); err != nil {
			t.Fatalf("посчитать сессии: %v", err)
		}
		if n != 0 {
			t.Fatalf("сессий после Me = %d, ожидается 0", n)
		}
	})

	t.Run("неизвестная cookie", func(t *testing.T) {
		mux, _, _, _ := newTestEnv(t)

		rec := doWithCookie(t, mux, http.MethodGet, "/api/auth/me",
			&http.Cookie{Name: lib.SessionCookieName, Value: "unknown"})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "Требуется авторизация" {
			t.Fatalf("error = %q, ожидается %q", body["error"], "Требуется авторизация")
		}
		cleared := sessionCookieFrom(t, rec)
		if cleared.Value != "" || cleared.MaxAge != -1 {
			t.Fatalf("очищающая cookie = %+v, ожидается пустое значение и MaxAge=-1", cleared)
		}
	})

	t.Run("без cookie", func(t *testing.T) {
		mux, _, _, _ := newTestEnv(t)

		rec := doWithCookie(t, mux, http.MethodGet, "/api/auth/me", nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "Требуется авторизация" {
			t.Fatalf("error = %q, ожидается %q", body["error"], "Требуется авторизация")
		}
		for _, c := range rec.Result().Cookies() {
			if c.Name == lib.SessionCookieName {
				t.Fatalf("при отсутствии cookie выставлена Set-Cookie: %+v", c)
			}
		}
	})

	t.Run("внутренняя ошибка", func(t *testing.T) {
		mux, r, db, _ := newTestEnv(t)
		createUser(t, r)
		cookie := login(t, mux)
		if err := db.Close(); err != nil {
			t.Fatalf("закрыть БД: %v", err)
		}

		rec := doWithCookie(t, mux, http.MethodGet, "/api/auth/me", cookie)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "internal error" {
			t.Fatalf("error = %q, ожидается %q", body["error"], "internal error")
		}
		for _, c := range rec.Result().Cookies() {
			if c.Name == lib.SessionCookieName {
				t.Fatalf("при внутренней ошибке выставлена Set-Cookie: %+v", c)
			}
		}
	})
}
