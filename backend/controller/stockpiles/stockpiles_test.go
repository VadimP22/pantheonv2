package stockpiles

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"backend/dto"
	"backend/internal/testdb"
	"backend/lib"
	repo "backend/repository/stockpiles"
	svc "backend/services/stockpiles"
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

func insertStockpile(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()

	res, err := db.Exec(
		`INSERT INTO stockpiles (name, dimension, icon_name, x, y, z) VALUES (?, ?, ?, ?, ?, ?)`,
		name, "minecraft:overworld", "minecraft:chest", 0.0, 64.0, 0.0)
	if err != nil {
		t.Fatalf("вставить склад: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id склада: %v", err)
	}
	return id
}

func TestStockpilesList(t *testing.T) {
	mux, db := newTestMux(t)

	t.Run("пустая база", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/stockpiles", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		page := decode[dto.StockpilePageDTO](t, rec)
		if page.Total != 0 || len(page.Items) != 0 {
			t.Fatalf("total=%d len(items)=%d, ожидается 0 и 0", page.Total, len(page.Items))
		}
		if page.Page != lib.DefaultPage || page.PageSize != lib.DefaultPageSize {
			t.Fatalf("page=%d page_size=%d, ожидается %d и %d",
				page.Page, page.PageSize, lib.DefaultPage, lib.DefaultPageSize)
		}
	})

	t.Run("два склада", func(t *testing.T) {
		insertStockpile(t, db, "Склад A")
		insertStockpile(t, db, "Склад B")

		rec := do(t, mux, http.MethodGet, "/api/stockpiles", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		page := decode[dto.StockpilePageDTO](t, rec)
		if page.Total != 2 || len(page.Items) != 2 {
			t.Fatalf("total=%d len(items)=%d, ожидается 2 и 2", page.Total, len(page.Items))
		}
	})
}

func TestStockpilesListBadQuery(t *testing.T) {
	mux, _ := newTestMux(t)

	tests := []struct {
		name  string
		query string
	}{
		{"page=0", "page=0"},
		{"page отрицательный", "page=-1"},
		{"page не число", "page=abc"},
		{"page_size=0", "page_size=0"},
		{"page_size больше максимума", "page_size=101"},
		{"page_size не число", "page_size=abc"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, mux, http.MethodGet, "/api/stockpiles?"+tc.query, "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestStockpilesCreate(t *testing.T) {
	t.Run("успешное создание", func(t *testing.T) {
		mux, _ := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/stockpiles", `{"name":"Склад","dimension":"minecraft:overworld"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		got := decode[dto.StockpileDTO](t, rec)
		if got.ID == 0 || got.Name != "Склад" || got.Dimension != "minecraft:overworld" {
			t.Fatalf("ответ = %+v, ожидается непустой id и совпадающие поля", got)
		}
	})

	t.Run("битый json", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPost, "/api/stockpiles", `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("пустое имя", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPost, "/api/stockpiles", `{"dimension":"minecraft:overworld"}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("пустая размерность", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPost, "/api/stockpiles", `{"name":"Склад"}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestStockpilesGetByID(t *testing.T) {
	mux, db := newTestMux(t)
	id := insertStockpile(t, db, "Склад")

	t.Run("найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/stockpiles/"+itoa(id), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.StockpileDTO](t, rec)
		if got.ID != id {
			t.Fatalf("id = %d, ожидается %d", got.ID, id)
		}
	})

	t.Run("не найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/stockpiles/999", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/stockpiles/abc", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestStockpilesUpdate(t *testing.T) {
	mux, db := newTestMux(t)
	id := insertStockpile(t, db, "Склад")

	t.Run("успешно", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/stockpiles/"+itoa(id), `{"name":"Новый"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.StockpileDTO](t, rec)
		if got.Name != "Новый" {
			t.Fatalf("name = %q, ожидается Новый", got.Name)
		}
	})

	t.Run("не найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/stockpiles/999", `{"name":"x"}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("пустое тело", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/stockpiles/"+itoa(id), `{}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("битый json", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/stockpiles/"+itoa(id), `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestStockpilesDelete(t *testing.T) {
	mux, db := newTestMux(t)
	id := insertStockpile(t, db, "Склад")

	t.Run("удаление", func(t *testing.T) {
		rec := do(t, mux, http.MethodDelete, "/api/stockpiles/"+itoa(id), "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
	})

	t.Run("повторное удаление идемпотентно", func(t *testing.T) {
		rec := do(t, mux, http.MethodDelete, "/api/stockpiles/999", "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := do(t, mux, http.MethodDelete, "/api/stockpiles/abc", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"не найдено", svc.ErrNotFound, http.StatusNotFound},
		{"невалидный ввод", svc.ErrInvalidInput, http.StatusBadRequest},
		{"конфликт", svc.ErrConflict, http.StatusConflict},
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

func TestWriteStockpileDeleteError(t *testing.T) {
	t.Run("конфликт", func(t *testing.T) {
		rec := httptest.NewRecorder()
		writeStockpileDeleteError(rec, 1, svc.ErrConflict)
		if rec.Code != http.StatusConflict {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
		}
		body := decode[map[string]string](t, rec)
		if _, ok := body["error"]; !ok {
			t.Fatalf("в теле нет ключа error: %v", body)
		}
	})

	t.Run("обычная ошибка", func(t *testing.T) {
		rec := httptest.NewRecorder()
		writeStockpileDeleteError(rec, 1, errors.New("boom"))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "delete stockpile 1: boom" {
			t.Fatalf("error = %q, ожидается delete stockpile 1: boom", body["error"])
		}
	})
}

func TestWriteStockpileListError(t *testing.T) {
	t.Run("конфликт", func(t *testing.T) {
		rec := httptest.NewRecorder()
		writeStockpileListError(rec, "list stockpiles", svc.ErrConflict)
		if rec.Code != http.StatusConflict {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
		}
		body := decode[map[string]string](t, rec)
		if !strings.Contains(body["error"], "list stockpiles:") {
			t.Fatalf("error = %q, ожидается префикс list stockpiles:", body["error"])
		}
	})

	t.Run("конфликт count", func(t *testing.T) {
		rec := httptest.NewRecorder()
		writeStockpileListError(rec, "count stockpiles", svc.ErrConflict)
		if rec.Code != http.StatusConflict {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
		}
		body := decode[map[string]string](t, rec)
		if !strings.Contains(body["error"], "count stockpiles:") {
			t.Fatalf("error = %q, ожидается префикс count stockpiles:", body["error"])
		}
	})

	t.Run("обычная ошибка", func(t *testing.T) {
		rec := httptest.NewRecorder()
		writeStockpileListError(rec, "list stockpiles", errors.New("boom"))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "list stockpiles: boom" {
			t.Fatalf("error = %q, ожидается list stockpiles: boom", body["error"])
		}
	})
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
