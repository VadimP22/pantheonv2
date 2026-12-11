package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"backend/internal/testdb"
	"backend/lib"
	repoauth "backend/repository/auth"
)

// guardMessage — текст ошибки authguard при отсутствии валидной сессии.
const guardMessage = "Не авторизован"

// apiRoute описывает задокументированный маршрут API.
type apiRoute struct {
	method    string
	path      string
	protected bool   // требует валидную сессию
	body      string // тело запроса (для POST/PUT)
}

// apiRoutes возвращает таблицу всех маршрутов контроллеров (public — только
// /api/auth/*). README документирует лишь часть API, поэтому таблица ведётся
// вручную: при добавлении маршрута её нужно дополнить, сам по себе тест
// «все маршруты зарегистрированы» — дымовая проверка, а не источник истины.
func apiRoutes() []apiRoute {
	return []apiRoute{
		{http.MethodGet, "/api/stockpiles", true, ""},
		{http.MethodPost, "/api/stockpiles", true, "{}"},
		{http.MethodGet, "/api/stockpiles/1", true, ""},
		{http.MethodPut, "/api/stockpiles/1", true, "{}"},
		{http.MethodDelete, "/api/stockpiles/1", true, ""},
		{http.MethodGet, "/api/stockpiles/1/resources", true, ""},
		{http.MethodPost, "/api/stockpiles/1/resources/deposit", true, "{}"},
		{http.MethodPost, "/api/stockpiles/1/resources/withdraw", true, "{}"},
		{http.MethodGet, "/api/projects", true, ""},
		{http.MethodPost, "/api/projects", true, "{}"},
		{http.MethodGet, "/api/projects/1", true, ""},
		{http.MethodPost, "/api/itemcompletions", true, "{}"},
		{http.MethodGet, "/api/loc/ru/minecraft:stick", true, ""},
		{http.MethodGet, "/api/tasks", true, ""},
		{http.MethodPost, "/api/tasks", true, "{}"},
		{http.MethodGet, "/api/tasks/1", true, ""},
		{http.MethodPut, "/api/tasks/1", true, "{}"},
		{http.MethodDelete, "/api/tasks/1", true, ""},
		{http.MethodPost, "/api/tasks/1/deposit", true, "{}"},
		{http.MethodGet, "/api/tasks/1/participants/count", true, ""},
		{http.MethodGet, "/api/tasks/1/participants/me", true, ""},
		{http.MethodPost, "/api/tasks/1/participants", true, ""},
		{http.MethodDelete, "/api/tasks/1/participants", true, ""},
		{http.MethodGet, "/api/users/count", true, ""},
		{http.MethodPost, "/api/markdownfiles", true, "{}"},
		{http.MethodGet, "/api/markdownfiles/1", true, ""},
		{http.MethodPut, "/api/markdownfiles/1", true, "{}"},
		{http.MethodGet, "/api/announcements", true, ""},
		{http.MethodPost, "/api/announcements", true, "{}"},
		{http.MethodGet, "/api/announcements/1", true, ""},
		{http.MethodPut, "/api/announcements/1", true, "{}"},
		{http.MethodDelete, "/api/announcements/1", true, ""},

		{http.MethodPost, "/api/auth/login", false, "{}"},
		{http.MethodPost, "/api/auth/logout", false, ""},
		{http.MethodGet, "/api/auth/me", false, ""},
	}
}

// newFixture строит полный обработчик приложения поверх in-memory БД.
func newFixture(t *testing.T) (http.Handler, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return buildHandler(db, t.TempDir()), db
}

// doReq отправляет запрос через обработчик; cookie — опционально.
func doReq(t *testing.T, h http.Handler, method, target, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// guardUnauthorized сообщает, что ответ — это 401 именно от authguard.
func guardUnauthorized(rec *httptest.ResponseRecorder) bool {
	if rec.Code != http.StatusUnauthorized {
		return false
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		return false
	}
	return body["error"] == guardMessage
}

// isUnregistered сообщает, что ответ — «404 page not found» от ServeMux,
// то есть маршрут не зарегистрирован (в отличие от JSON-404 контроллера).
func isUnregistered(rec *httptest.ResponseRecorder) bool {
	return rec.Code == http.StatusNotFound &&
		strings.HasPrefix(rec.Header().Get("Content-Type"), "text/plain")
}

// seedAdmin создаёт пользователя admin для последующих входов.
func seedAdmin(t *testing.T, db *sql.DB) {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte("s3cret"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("захэшировать пароль: %v", err)
	}
	if _, err := repoauth.New(db).CreateUser("admin", string(hash)); err != nil {
		t.Fatalf("создать пользователя: %v", err)
	}
}

// loginCookie выполняет вход пользователем admin и возвращает cookie сессии.
// Свежий вход на каждый вызов нужен тесту таблицы маршрутов: одна из строк —
// POST /api/auth/logout, удаляющая сессию, поэтому cookie не переиспользуется.
func loginCookie(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()

	rec := doReq(t, h, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"s3cret"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login: статус %d, ожидается %d", rec.Code, http.StatusOK)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == lib.SessionCookieName {
			return c
		}
	}
	t.Fatalf("cookie %q не найдена в Set-Cookie", lib.SessionCookieName)
	return nil
}

func TestBuildHandlerRoutesRegistered(t *testing.T) {
	h, db := newFixture(t)
	seedAdmin(t, db)

	t.Run("контроль незарегистрированного пути", func(t *testing.T) {
		rec := doReq(t, h, http.MethodGet, "/api/__nonexistent__", "", loginCookie(t, h))
		if !isUnregistered(rec) {
			t.Fatalf("контрольный путь не распознан как незарегистрированный: %d %q",
				rec.Code, rec.Header().Get("Content-Type"))
		}
	})

	for _, r := range apiRoutes() {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			// Свежая сессия на маршрут: строка logout удаляет текущую сессию.
			rec := doReq(t, h, r.method, r.path, r.body, loginCookie(t, h))
			if isUnregistered(rec) {
				t.Fatalf("маршрут %s %s не зарегистрирован", r.method, r.path)
			}
			if rec.Code == http.StatusMethodNotAllowed {
				t.Fatalf("метод %s для пути %s не зарегистрирован (405)", r.method, r.path)
			}
			if guardUnauthorized(rec) {
				t.Fatalf("маршрут %s %s отклонён guard при валидной сессии", r.method, r.path)
			}
		})
	}
}

func TestBuildHandlerProtectedRequireSession(t *testing.T) {
	h, _ := newFixture(t)

	for _, r := range apiRoutes() {
		if !r.protected {
			continue
		}
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			rec := doReq(t, h, r.method, r.path, r.body, nil)
			if !guardUnauthorized(rec) {
				t.Fatalf("ожидался 401 guard, получено %d %q", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestBuildHandlerPublicPaths(t *testing.T) {
	h, _ := newFixture(t)

	cases := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodPost, "/api/auth/login", `{}`, http.StatusBadRequest},
		{http.MethodPost, "/api/auth/logout", "", http.StatusNoContent},
		{http.MethodGet, "/api/auth/me", "", http.StatusUnauthorized},
	}

	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			rec := doReq(t, h, tc.method, tc.path, tc.body, nil)
			if guardUnauthorized(rec) {
				t.Fatalf("публичный путь %s %s заблокирован guard", tc.method, tc.path)
			}
			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, tc.want)
			}
		})
	}
}

func TestBuildHandlerOptionsBypass(t *testing.T) {
	h, _ := newFixture(t)

	rec := doReq(t, h, http.MethodOptions, "/api/tasks", "", nil)
	if guardUnauthorized(rec) {
		t.Fatal("OPTIONS-запрос заблокирован guard")
	}
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
