package stockpile_resources

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"backend/dto"
	"backend/internal/testdb"
	regrepo "backend/repository/item_registry"
	resourcesrepo "backend/repository/stockpile_resources"
	stockpilesrepo "backend/repository/stockpiles"
	svc "backend/services/stockpile_resources"
)

func newTestMux(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	ctrl := New(svc.New(
		resourcesrepo.New(db),
		stockpilesrepo.New(db),
		regrepo.New(db),
	))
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

func insertStockpile(t *testing.T, db *sql.DB) int64 {
	t.Helper()

	res, err := db.Exec(
		`INSERT INTO stockpiles (name, dimension, icon_name, x, y, z) VALUES ('Склад', 'minecraft:overworld', 'minecraft:chest', 0, 64, 0)`)
	if err != nil {
		t.Fatalf("вставить склад: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id склада: %v", err)
	}
	return id
}

func insertItem(t *testing.T, db *sql.DB, itemID, name string) {
	t.Helper()

	if _, err := db.Exec(
		`INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', ?, ?)`,
		itemID, name); err != nil {
		t.Fatalf("вставить предмет: %v", err)
	}
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func resourceCount(items []dto.StockpileResourceDTO, itemID string) int64 {
	for _, it := range items {
		if it.ItemID == itemID {
			return it.ItemCount
		}
	}
	return -1
}

func itemIDs(items []dto.StockpileResourceDTO) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.ItemID
	}
	return out
}

func TestResourcesList(t *testing.T) {
	mux, db := newTestMux(t)
	stockID := insertStockpile(t, db)

	t.Run("пустой список", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/stockpiles/"+itoa(stockID)+"/resources", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		items := decode[[]dto.StockpileResourceDTO](t, rec)
		if len(items) != 0 {
			t.Fatalf("len(items)=%d, ожидается 0", len(items))
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/stockpiles/0/resources", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "некорректный идентификатор склада" {
			t.Fatalf("error = %q, ожидается некорректный идентификатор склада", body["error"])
		}
	})

	t.Run("неизвестный склад", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/stockpiles/999/resources", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "склад или ресурс не найден" {
			t.Fatalf("error = %q, ожидается склад или ресурс не найден", body["error"])
		}
	})
}

func TestResourcesDeposit(t *testing.T) {
	mux, db := newTestMux(t)
	stockID := insertStockpile(t, db)
	insertItem(t, db, "minecraft:stick", "Палка")
	base := "/api/stockpiles/" + itoa(stockID) + "/resources/deposit"

	t.Run("создание записи", func(t *testing.T) {
		rec := do(t, mux, http.MethodPost, base, `{"item_id":"minecraft:stick","count":5}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.StockpileResourceDTO](t, rec)
		if got.ItemCount != 5 || got.ItemID != "minecraft:stick" {
			t.Fatalf("ответ = %+v, ожидается item_count=5", got)
		}
	})

	t.Run("накопление", func(t *testing.T) {
		rec := do(t, mux, http.MethodPost, base, `{"item_id":"minecraft:stick","count":5}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.StockpileResourceDTO](t, rec)
		if got.ItemCount != 10 {
			t.Fatalf("item_count = %d, ожидается 10", got.ItemCount)
		}
	})

	t.Run("нулевое количество", func(t *testing.T) {
		rec := do(t, mux, http.MethodPost, base, `{"item_id":"minecraft:stick","count":0}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("неизвестный предмет", func(t *testing.T) {
		rec := do(t, mux, http.MethodPost, base, `{"item_id":"minecraft:unknown","count":1}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("битый json", func(t *testing.T) {
		rec := do(t, mux, http.MethodPost, base, `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "некорректный JSON" {
			t.Fatalf("error = %q, ожидается некорректный JSON", body["error"])
		}
	})

	t.Run("количество больше предела", func(t *testing.T) {
		rec := do(t, mux, http.MethodPost, base, `{"item_id":"minecraft:stick","count":1000000001}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "некорректные данные ресурса" {
			t.Fatalf("error = %q, ожидается некорректные данные ресурса", body["error"])
		}
	})
}

func TestResourcesWithdraw(t *testing.T) {
	mux, db := newTestMux(t)
	stockID := insertStockpile(t, db)
	insertItem(t, db, "minecraft:stick", "Палка")
	base := "/api/stockpiles/" + itoa(stockID) + "/resources"

	if rec := do(t, mux, http.MethodPost, base+"/deposit", `{"item_id":"minecraft:stick","count":5}`); rec.Code != http.StatusOK {
		t.Fatalf("подготовить ресурс: статус %d", rec.Code)
	}

	t.Run("списание", func(t *testing.T) {
		rec := do(t, mux, http.MethodPost, base+"/withdraw", `{"item_id":"minecraft:stick","count":2}`)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}

		list := do(t, mux, http.MethodGet, base, "")
		if list.Code != http.StatusOK {
			t.Fatalf("list: статус = %d, ожидается %d", list.Code, http.StatusOK)
		}
		items := decode[[]dto.StockpileResourceDTO](t, list)
		if got := resourceCount(items, "minecraft:stick"); got != 3 {
			t.Fatalf("item_count = %d, ожидается 3", got)
		}
	})

	t.Run("недостаточно ресурса", func(t *testing.T) {
		rec := do(t, mux, http.MethodPost, base+"/withdraw", `{"item_id":"minecraft:stick","count":100}`)
		if rec.Code != http.StatusConflict {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "недостаточно ресурсов для списания" {
			t.Fatalf("error = %q, ожидается недостаточно ресурсов для списания", body["error"])
		}
	})

	t.Run("ресурс не найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodPost, base+"/withdraw", `{"item_id":"minecraft:stone","count":1}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "склад или ресурс не найден" {
			t.Fatalf("error = %q, ожидается склад или ресурс не найден", body["error"])
		}
	})

	t.Run("нулевое количество", func(t *testing.T) {
		rec := do(t, mux, http.MethodPost, base+"/withdraw", `{"item_id":"minecraft:stick","count":0}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestResourcesListQuery(t *testing.T) {
	mux, db := newTestMux(t)
	stockID := insertStockpile(t, db)
	insertItem(t, db, "minecraft:stick", "Палка")
	insertItem(t, db, "minecraft:stone", "Камень")
	base := "/api/stockpiles/" + itoa(stockID) + "/resources"

	if rec := do(t, mux, http.MethodPost, base+"/deposit", `{"item_id":"minecraft:stick","count":3}`); rec.Code != http.StatusOK {
		t.Fatalf("подготовить stick: статус %d", rec.Code)
	}
	if rec := do(t, mux, http.MethodPost, base+"/deposit", `{"item_id":"minecraft:stone","count":7}`); rec.Code != http.StatusOK {
		t.Fatalf("подготовить stone: статус %d", rec.Code)
	}

	t.Run("по локализованному имени", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, base+"?query="+url.QueryEscape("палка"), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		items := decode[[]dto.StockpileResourceDTO](t, rec)
		if got := itemIDs(items); len(got) != 1 || got[0] != "minecraft:stick" {
			t.Fatalf("items = %v, ожидается [minecraft:stick]", got)
		}
	})

	t.Run("регистронезависимо", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, base+"?query="+url.QueryEscape("ПАЛКА"), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		items := decode[[]dto.StockpileResourceDTO](t, rec)
		if got := itemIDs(items); len(got) != 1 || got[0] != "minecraft:stick" {
			t.Fatalf("items = %v, ожидается [minecraft:stick]", got)
		}
	})

	t.Run("по item_id", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, base+"?query=stone", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		items := decode[[]dto.StockpileResourceDTO](t, rec)
		if got := itemIDs(items); len(got) != 1 || got[0] != "minecraft:stone" {
			t.Fatalf("items = %v, ожидается [minecraft:stone]", got)
		}
	})

	t.Run("без совпадений", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, base+"?query=zzz", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		items := decode[[]dto.StockpileResourceDTO](t, rec)
		if len(items) != 0 {
			t.Fatalf("items = %v, ожидается пустой список", itemIDs(items))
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
		{"не найдено", svc.ErrNotFound, http.StatusNotFound, "склад или ресурс не найден"},
		{"недостаточно", svc.ErrInsufficient, http.StatusConflict, "недостаточно ресурсов для списания"},
		{"конфликт", svc.ErrConflict, http.StatusConflict, "конфликт при изменении ресурсов склада"},
		{"невалидный ввод", svc.ErrInvalidInput, http.StatusBadRequest, "некорректные данные ресурса"},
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

func TestResourcesDepositErrors(t *testing.T) {
	tests := []struct {
		name      string
		target    string
		body      string
		wantCode  int
		wantError string
	}{
		{"нулевой id", "/api/stockpiles/0/resources/deposit", `{"item_id":"minecraft:stick","count":1}`, http.StatusBadRequest, "некорректный идентификатор склада"},
		{"отрицательный id", "/api/stockpiles/-1/resources/deposit", `{"item_id":"minecraft:stick","count":1}`, http.StatusBadRequest, "некорректный идентификатор склада"},
		{"нечисловой id", "/api/stockpiles/abc/resources/deposit", `{"item_id":"minecraft:stick","count":1}`, http.StatusBadRequest, "некорректный идентификатор склада"},
		{"неизвестный склад", "/api/stockpiles/999/resources/deposit", `{"item_id":"minecraft:stick","count":1}`, http.StatusNotFound, "склад или ресурс не найден"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, _ := newTestMux(t)
			rec := do(t, mux, http.MethodPost, tc.target, tc.body)
			if rec.Code != tc.wantCode {
				t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, tc.wantCode, rec.Body.String())
			}
			body := decode[map[string]string](t, rec)
			if body["error"] != tc.wantError {
				t.Fatalf("error = %q, ожидается %q", body["error"], tc.wantError)
			}
		})
	}
}

func TestResourcesWithdrawErrors(t *testing.T) {
	tests := []struct {
		name       string
		target     string
		body       string
		wantCode   int
		wantError  string
		wantPrefix string
	}{
		{"нулевой id", "/api/stockpiles/0/resources/withdraw", `{"item_id":"minecraft:stick","count":1}`, http.StatusBadRequest, "некорректный идентификатор склада", ""},
		{"отрицательный id", "/api/stockpiles/-1/resources/withdraw", `{"item_id":"minecraft:stick","count":1}`, http.StatusBadRequest, "некорректный идентификатор склада", ""},
		{"нечисловой id", "/api/stockpiles/abc/resources/withdraw", `{"item_id":"minecraft:stick","count":1}`, http.StatusBadRequest, "некорректный идентификатор склада", ""},
		{"неизвестный склад", "/api/stockpiles/999/resources/withdraw", `{"item_id":"minecraft:stick","count":1}`, http.StatusNotFound, "склад или ресурс не найден", ""},
		{"битый json", "/api/stockpiles/1/resources/withdraw", `{`, http.StatusBadRequest, "некорректный JSON", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, _ := newTestMux(t)
			rec := do(t, mux, http.MethodPost, tc.target, tc.body)
			if rec.Code != tc.wantCode {
				t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, tc.wantCode, rec.Body.String())
			}
			body := decode[map[string]string](t, rec)
			got := body["error"]
			if tc.wantPrefix != "" {
				if !strings.HasPrefix(got, tc.wantPrefix) || len(got) == len(tc.wantPrefix) {
					t.Fatalf("error = %q, ожидается префикс %q с непустым остатком", got, tc.wantPrefix)
				}
				return
			}
			if got != tc.wantError {
				t.Fatalf("error = %q, ожидается %q", got, tc.wantError)
			}
		})
	}
}

func TestResourcesInternalError(t *testing.T) {
	const wantError = "internal error"
	tests := []struct {
		name   string
		method string
		target string
		body   string
	}{
		{"список", http.MethodGet, "/api/stockpiles/1/resources", ""},
		{"пополнение", http.MethodPost, "/api/stockpiles/1/resources/deposit", `{"item_id":"minecraft:stick","count":1}`},
		{"списание", http.MethodPost, "/api/stockpiles/1/resources/withdraw", `{"item_id":"minecraft:stick","count":1}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, db := newTestMux(t)
			if err := db.Close(); err != nil {
				t.Fatalf("закрыть БД: %v", err)
			}
			rec := do(t, mux, tc.method, tc.target, tc.body)
			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusInternalServerError, rec.Body.String())
			}
			if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
				t.Fatalf("Content-Type = %q, ожидается application/json", ct)
			}
			body := decode[map[string]string](t, rec)
			if len(body) != 1 {
				t.Fatalf("тело = %v, ожидается только ключ error", body)
			}
			if body["error"] != wantError {
				t.Fatalf("error = %q, ожидается %q", body["error"], wantError)
			}
		})
	}
}
