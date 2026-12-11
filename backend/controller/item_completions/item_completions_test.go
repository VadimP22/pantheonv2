package item_completions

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
	svc "backend/services/item_completions"
)

// newTestMux собирает реальную проводку (repo -> svc -> контроллер) на in-memory БД.
func newTestMux(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	ctrl := New(svc.New(repo.New(db)))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, db
}

// do отправляет запрос через mux и возвращает recorder.
func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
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

// insertItem вставляет локализацию предмета в реестр.
func insertItem(t *testing.T, db *sql.DB, lang, itemID, name string) {
	t.Helper()

	if _, err := db.Exec(
		`INSERT INTO item_localizations (lang, item_id, item_name) VALUES (?, ?, ?)`,
		lang, itemID, name); err != nil {
		t.Fatalf("вставить предмет: %v", err)
	}
}

func TestItemCompletionsOK(t *testing.T) {
	mux, db := newTestMux(t)
	insertItem(t, db, "ru", "minecraft:stick", "Stick")
	insertItem(t, db, "ru", "mod:sticky", "Смола")

	rec := do(t, mux, http.MethodPost, "/api/itemcompletions", `{"query":"stick","limit":10}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
	}
	got := decode[dto.ItemCompletionDTO](t, rec)
	if got.Count != len(got.Items) {
		t.Fatalf("count=%d len(items)=%d, ожидается равенство", got.Count, len(got.Items))
	}
	if len(got.Items) != 2 {
		t.Fatalf("len(items)=%d, ожидается 2 (%v)", len(got.Items), got.Items)
	}
	// Совпадение по item_name (группа 1) идёт раньше совпадения по item_id (группа 2).
	if got.Items[0] != "minecraft:stick" {
		t.Fatalf("items[0]=%q, ожидается minecraft:stick", got.Items[0])
	}
}

func TestItemCompletionsBadInput(t *testing.T) {
	mux, _ := newTestMux(t)

	tests := []struct {
		name string
		body string
	}{
		{"пустой query", `{"query":"","limit":10}`},
		{"limit=0", `{"query":"x","limit":0}`},
		{"limit больше 100", `{"query":"x","limit":101}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, mux, http.MethodPost, "/api/itemcompletions", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestItemCompletionsBadJSON(t *testing.T) {
	mux, _ := newTestMux(t)

	rec := do(t, mux, http.MethodPost, "/api/itemcompletions", `{`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
	}
}

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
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
