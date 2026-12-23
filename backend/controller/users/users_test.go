package users

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/dto"
	"backend/internal/testdb"
	repo "backend/repository/auth"
	svc "backend/services/users"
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

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil {
		t.Fatalf("декодировать тело: %v (body=%q)", err, rec.Body.String())
	}
	return v
}

func TestUsersCount(t *testing.T) {
	mux, r, _ := newTestMux(t)

	t.Run("пустая база", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/users/count", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.UserCountDTO](t, rec)
		if got.Count != 0 {
			t.Fatalf("count = %d, ожидается 0", got.Count)
		}
	})

	t.Run("после создания пользователя", func(t *testing.T) {
		if _, err := r.CreateUser("neo", "hash"); err != nil {
			t.Fatalf("создать пользователя: %v", err)
		}
		rec := do(t, mux, http.MethodGet, "/api/users/count", "")
		got := decode[dto.UserCountDTO](t, rec)
		if got.Count != 1 {
			t.Fatalf("count = %d, ожидается 1", got.Count)
		}
	})
}

func TestUsersCountRepositoryError(t *testing.T) {
	mux, _, db := newTestMux(t)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}

	rec := do(t, mux, http.MethodGet, "/api/users/count", "")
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

func TestWriteServiceError(t *testing.T) {
	rec := httptest.NewRecorder()
	writeServiceError(rec, errors.New("boom"))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
	}
	raw := rec.Body.String()
	body := decode[map[string]string](t, rec)
	if len(body) != 1 || body["error"] != "internal error" {
		t.Fatalf("тело = %v, ожидается только internal error", body)
	}
	if strings.Contains(raw, "boom") {
		t.Fatalf("в теле найдено boom: %q", raw)
	}
}
