package stockpiles

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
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

func insertTask(t *testing.T, db *sql.DB, stockpileID int64, isCheckbox, deleted int) int64 {
	t.Helper()

	res, err := db.Exec(
		"INSERT INTO tasks (name, icon_item_name, is_checkbox, stockpile_id, deleted) VALUES ('задача', 'minecraft:stick', ?, ?, ?)",
		isCheckbox, stockpileID, deleted,
	)
	if err != nil {
		t.Fatalf("вставить задачу: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id задачи: %v", err)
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
			body := decode[map[string]string](t, rec)
			if body["error"] != "некорректные параметры пагинации" {
				t.Fatalf("error = %q, ожидается некорректные параметры пагинации", body["error"])
			}
		})
	}
}

func TestStockpilesListPagination(t *testing.T) {
	mux, db := newTestMux(t)
	ids := make([]int64, 0, 7)
	for i := 1; i <= 7; i++ {
		ids = append(ids, insertStockpile(t, db, "Склад "+strconv.Itoa(i)))
	}

	cases := []struct {
		name           string
		query          string
		wantIDs        []int64
		wantTotal      int64
		wantPage       int
		wantPageSize   int
		wantTotalPages int
	}{
		{
			name:           "вторая страница по умолчанию",
			query:          "page=2",
			wantIDs:        []int64{ids[6]},
			wantTotal:      7,
			wantPage:       2,
			wantPageSize:   6,
			wantTotalPages: 2,
		},
		{
			name:           "вторая страница размером 2",
			query:          "page=2&page_size=2",
			wantIDs:        []int64{ids[2], ids[3]},
			wantTotal:      7,
			wantPage:       2,
			wantPageSize:   2,
			wantTotalPages: 4,
		},
		{
			name:           "страница за пределами списка",
			query:          "page=10&page_size=2",
			wantIDs:        nil,
			wantTotal:      7,
			wantPage:       10,
			wantPageSize:   2,
			wantTotalPages: 4,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, mux, http.MethodGet, "/api/stockpiles?"+tc.query, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
			}
			page := decode[dto.StockpilePageDTO](t, rec)
			if page.Total != tc.wantTotal || page.Page != tc.wantPage ||
				page.PageSize != tc.wantPageSize || page.TotalPages != tc.wantTotalPages {
				t.Fatalf("page=%+v, ожидается total=%d page=%d page_size=%d total_pages=%d",
					page, tc.wantTotal, tc.wantPage, tc.wantPageSize, tc.wantTotalPages)
			}
			if len(page.Items) != len(tc.wantIDs) {
				t.Fatalf("len(items)=%d, ожидается %d", len(page.Items), len(tc.wantIDs))
			}
			for i, wantID := range tc.wantIDs {
				if page.Items[i].ID != wantID {
					t.Fatalf("items[%d].id = %d, ожидается %d", i, page.Items[i].ID, wantID)
				}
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
		body := decode[map[string]string](t, rec)
		if body["error"] != "некорректный JSON" {
			t.Fatalf("error = %q, ожидается некорректный JSON", body["error"])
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
		body := decode[map[string]string](t, rec)
		if !strings.Contains(body["error"], "не найден") {
			t.Fatalf("error = %q, ожидается сообщение с 'не найден'", body["error"])
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/stockpiles/abc", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "некорректный идентификатор склада" {
			t.Fatalf("error = %q, ожидается некорректный идентификатор склада", body["error"])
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

	t.Run("пустое имя", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/stockpiles/"+itoa(id), `{"name":"   "}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "некорректные данные склада" {
			t.Fatalf("error = %q, ожидается некорректные данные склада", body["error"])
		}
		gotRec := do(t, mux, http.MethodGet, "/api/stockpiles/"+itoa(id), "")
		got := decode[dto.StockpileDTO](t, gotRec)
		if got.Name != "Новый" {
			t.Fatalf("name = %q, ожидается Новый (имя не должно измениться)", got.Name)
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

	t.Run("некорректный id", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/stockpiles/abc", `{"name":"x"}`)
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

	t.Run("активная ресурсная задача", func(t *testing.T) {
		mux, db := newTestMux(t)
		spID := insertStockpile(t, db, "Склад")
		if _, err := db.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			spID, "minecraft:stick", 5,
		); err != nil {
			t.Fatalf("вставить ресурс: %v", err)
		}
		taskID := insertTask(t, db, spID, 0, 0)

		rec := do(t, mux, http.MethodDelete, "/api/stockpiles/"+itoa(spID), "")
		if rec.Code != http.StatusConflict {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "конфликт при удалении склада" {
			t.Fatalf("error = %q, ожидается конфликт при удалении склада", body["error"])
		}
		var spRows, resourceRows int
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpiles WHERE id = ?", spID).Scan(&spRows); err != nil {
			t.Fatalf("посчитать склады: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ?", spID).Scan(&resourceRows); err != nil {
			t.Fatalf("посчитать ресурсы: %v", err)
		}
		if spRows != 1 || resourceRows != 1 {
			t.Fatalf("spRows=%d resourceRows=%d, ожидается 1 и 1", spRows, resourceRows)
		}
		var stockpileID sql.NullInt64
		if err := db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", taskID).Scan(&stockpileID); err != nil {
			t.Fatalf("прочитать задачу: %v", err)
		}
		if !stockpileID.Valid || stockpileID.Int64 != spID {
			t.Fatalf("tasks.stockpile_id = %v, ожидается %d", stockpileID, spID)
		}
	})

	t.Run("чекбоксная задача", func(t *testing.T) {
		mux, db := newTestMux(t)
		spID := insertStockpile(t, db, "Склад")
		if _, err := db.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			spID, "minecraft:stick", 5,
		); err != nil {
			t.Fatalf("вставить ресурс: %v", err)
		}
		taskID := insertTask(t, db, spID, 1, 0)

		rec := do(t, mux, http.MethodDelete, "/api/stockpiles/"+itoa(spID), "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
		var spRows, resourceRows int
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpiles WHERE id = ? AND deleted = 1", spID).Scan(&spRows); err != nil {
			t.Fatalf("посчитать склады: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ? AND deleted = 1", spID).Scan(&resourceRows); err != nil {
			t.Fatalf("посчитать ресурсы: %v", err)
		}
		if spRows != 1 || resourceRows != 1 {
			t.Fatalf("spRows=%d resourceRows=%d, ожидается 1 и 1", spRows, resourceRows)
		}
		var stockpileID sql.NullInt64
		if err := db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", taskID).Scan(&stockpileID); err != nil {
			t.Fatalf("прочитать задачу: %v", err)
		}
		if stockpileID.Valid {
			t.Fatalf("tasks.stockpile_id = %d, ожидается NULL", stockpileID.Int64)
		}
	})

	t.Run("мягко удалённая ресурсная задача", func(t *testing.T) {
		mux, db := newTestMux(t)
		spID := insertStockpile(t, db, "Склад")
		taskID := insertTask(t, db, spID, 0, 1)

		rec := do(t, mux, http.MethodDelete, "/api/stockpiles/"+itoa(spID), "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
		var spRows int
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpiles WHERE id = ? AND deleted = 1", spID).Scan(&spRows); err != nil {
			t.Fatalf("посчитать склады: %v", err)
		}
		if spRows != 1 {
			t.Fatalf("spRows = %d, ожидается 1", spRows)
		}
		var stockpileID sql.NullInt64
		if err := db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", taskID).Scan(&stockpileID); err != nil {
			t.Fatalf("прочитать задачу: %v", err)
		}
		if stockpileID.Valid {
			t.Fatalf("tasks.stockpile_id = %d, ожидается NULL", stockpileID.Int64)
		}
	})
}

func TestStockpilesDatabaseErrors(t *testing.T) {
	tests := []struct {
		name      string
		method    string
		target    string
		body      string
		wantError string
	}{
		{"список", http.MethodGet, "/api/stockpiles", "", "internal error"},
		{"создание", http.MethodPost, "/api/stockpiles", `{"name":"Склад","dimension":"minecraft:overworld"}`, "internal error"},
		{"получение", http.MethodGet, "/api/stockpiles/1", "", "internal error"},
		{"обновление", http.MethodPut, "/api/stockpiles/1", `{"name":"Новый"}`, "internal error"},
		{"удаление", http.MethodDelete, "/api/stockpiles/1", "", "internal error"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, db := newTestMux(t)
			if err := db.Close(); err != nil {
				t.Fatalf("закрыть БД: %v", err)
			}
			rec := do(t, mux, tc.method, tc.target, tc.body)
			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
			}
			body := decode[map[string]string](t, rec)
			if len(body) != 1 || body["error"] != tc.wantError {
				t.Fatalf("тело = %v, ожидается error=%q", body, tc.wantError)
			}
		})
	}
}

func TestStockpilesHandlerConflict(t *testing.T) {
	t.Run("создание", func(t *testing.T) {
		mux, db := newTestMux(t)
		if _, err := db.Exec("CREATE UNIQUE INDEX ux_test_stockpiles_name ON stockpiles(name)"); err != nil {
			t.Fatalf("создать уникальный индекс: %v", err)
		}
		insertStockpile(t, db, "Склад")

		rec := do(t, mux, http.MethodPost, "/api/stockpiles", `{"name":"Склад","dimension":"minecraft:overworld"}`)
		if rec.Code != http.StatusConflict {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "конфликт при сохранении склада" {
			t.Fatalf("error = %q, ожидается конфликт при сохранении склада", body["error"])
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpiles").Scan(&count); err != nil {
			t.Fatalf("посчитать склады: %v", err)
		}
		if count != 1 {
			t.Fatalf("складов = %d, ожидается 1", count)
		}
	})

	t.Run("обновление", func(t *testing.T) {
		mux, db := newTestMux(t)
		if _, err := db.Exec("CREATE UNIQUE INDEX ux_test_stockpiles_name ON stockpiles(name)"); err != nil {
			t.Fatalf("создать уникальный индекс: %v", err)
		}
		insertStockpile(t, db, "A")
		idB := insertStockpile(t, db, "B")

		rec := do(t, mux, http.MethodPut, "/api/stockpiles/"+itoa(idB), `{"name":"A"}`)
		if rec.Code != http.StatusConflict {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "конфликт при сохранении склада" {
			t.Fatalf("error = %q, ожидается конфликт при сохранении склада", body["error"])
		}
		var name string
		if err := db.QueryRow("SELECT name FROM stockpiles WHERE id = ?", idB).Scan(&name); err != nil {
			t.Fatalf("прочитать склад: %v", err)
		}
		if name != "B" {
			t.Fatalf("name = %q, ожидается B", name)
		}
	})

	t.Run("удаление", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertStockpile(t, db, "Склад")
		if _, err := db.Exec("CREATE TABLE delete_conflict_guard (id INTEGER PRIMARY KEY)"); err != nil {
			t.Fatalf("создать guard-таблицу: %v", err)
		}
		if _, err := db.Exec("INSERT INTO delete_conflict_guard (id) VALUES (1)"); err != nil {
			t.Fatalf("заполнить guard-таблицу: %v", err)
		}
		if _, err := db.Exec("CREATE TRIGGER fail_stockpile_delete BEFORE UPDATE OF deleted ON stockpiles BEGIN INSERT INTO delete_conflict_guard (id) VALUES (1); END"); err != nil {
			t.Fatalf("создать триггер: %v", err)
		}

		rec := do(t, mux, http.MethodDelete, "/api/stockpiles/"+itoa(id), "")
		if rec.Code != http.StatusConflict {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "конфликт при удалении склада" {
			t.Fatalf("error = %q, ожидается конфликт при удалении склада", body["error"])
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpiles WHERE id = ?", id).Scan(&count); err != nil {
			t.Fatalf("посчитать склад: %v", err)
		}
		if count != 1 {
			t.Fatalf("склад после конфликта: count = %d, ожидается 1", count)
		}
	})
}

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		want    int
		wantMsg string
	}{
		{"не найдено", svc.ErrNotFound, http.StatusNotFound, "склад не найден"},
		{"обёрнутое не найдено", fmt.Errorf("wrap: %w", svc.ErrNotFound), http.StatusNotFound, "склад не найден"},
		{"невалидный ввод", svc.ErrInvalidInput, http.StatusBadRequest, "некорректные данные склада"},
		{"конфликт", svc.ErrConflict, http.StatusConflict, "конфликт при сохранении склада"},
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

func TestStockpilesInternalError(t *testing.T) {
	mux, db := newTestMux(t)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}

	rec := do(t, mux, http.MethodGet, "/api/stockpiles", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
	}
	body := decode[map[string]string](t, rec)
	if body["error"] != "internal error" {
		t.Fatalf("error = %q, ожидается internal error", body["error"])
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
		if body["error"] != "конфликт при удалении склада" {
			t.Fatalf("error = %q, ожидается конфликт при удалении склада", body["error"])
		}
	})

	t.Run("обычная ошибка", func(t *testing.T) {
		rec := httptest.NewRecorder()
		writeStockpileDeleteError(rec, 1, errors.New("boom"))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "internal error" {
			t.Fatalf("error = %q, ожидается internal error", body["error"])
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
		if body["error"] != "конфликт при чтении складов" {
			t.Fatalf("error = %q, ожидается конфликт при чтении складов", body["error"])
		}
	})

	t.Run("конфликт count", func(t *testing.T) {
		rec := httptest.NewRecorder()
		writeStockpileListError(rec, "count stockpiles", svc.ErrConflict)
		if rec.Code != http.StatusConflict {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "конфликт при чтении складов" {
			t.Fatalf("error = %q, ожидается конфликт при чтении складов", body["error"])
		}
	})

	t.Run("обычная ошибка", func(t *testing.T) {
		rec := httptest.NewRecorder()
		writeStockpileListError(rec, "list stockpiles", errors.New("boom"))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "internal error" {
			t.Fatalf("error = %q, ожидается internal error", body["error"])
		}
	})
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
