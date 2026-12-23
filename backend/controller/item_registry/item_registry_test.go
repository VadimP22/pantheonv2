package item_registry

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
	repo "backend/repository/item_registry"
	svc "backend/services/item_registry"
)

func newTestMux(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	ctrl := New(svc.New(repo.New(db)))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, db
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

func insertItem(t *testing.T, db *sql.DB, lang, itemID, name string) {
	t.Helper()

	if _, err := db.Exec(
		`INSERT INTO item_localizations (lang, item_id, item_name) VALUES (?, ?, ?)`,
		lang, itemID, name); err != nil {
		t.Fatalf("вставить предмет: %v", err)
	}
}

func TestItemRegistryGet(t *testing.T) {
	mux, db := newTestMux(t)
	insertItem(t, db, "ru", "minecraft:stick", "Палка")

	rec := do(t, mux, http.MethodGet, "/api/loc/ru/minecraft:stick", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
	}
	got := decode[dto.ItemLocalizationDTO](t, rec)
	if got.Lang != "ru" || got.ItemID != "minecraft:stick" || got.ItemName != "Палка" {
		t.Fatalf("ответ = %+v, ожидаются ru/minecraft:stick/Палка", got)
	}
}

func TestItemRegistryNotFound(t *testing.T) {
	mux, _ := newTestMux(t)

	rec := do(t, mux, http.MethodGet, "/api/loc/ru/minecraft:unknown", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
	}
	body := decode[map[string]string](t, rec)
	if body["error"] != "предмет не найден" {
		t.Fatalf("error = %q, ожидается предмет не найден", body["error"])
	}
}

func TestItemRegistryInternalError(t *testing.T) {
	mux, db := newTestMux(t)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}

	rec := do(t, mux, http.MethodGet, "/api/loc/ru/minecraft:stick", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
	}
	body := decode[map[string]string](t, rec)
	if body["error"] != "internal error" {
		t.Fatalf("error = %q, ожидается internal error", body["error"])
	}
}

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		want    int
		wantMsg string
	}{
		{"не найдено", svc.ErrNotFound, http.StatusNotFound, "предмет не найден"},
		{"невалидный ввод", svc.ErrInvalidInput, http.StatusBadRequest, "некорректный язык или предмет"},
		{"конфликт", svc.ErrConflict, http.StatusConflict, "конфликт при получении данных предмета"},
		{"непредвиденная", errors.New("boom"), http.StatusInternalServerError, "internal error"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeServiceError(rec, tc.err)

			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, tc.want)
			}
			body := decode[map[string]string](t, rec)
			if body["error"] != tc.wantMsg {
				t.Fatalf("error = %q, ожидается %q", body["error"], tc.wantMsg)
			}
		})
	}
}
