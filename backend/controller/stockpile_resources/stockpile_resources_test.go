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

// newTestMux собирает реальную проводку (repo -> svc -> контроллер) на in-memory БД.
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

// insertStockpile вставляет склад и возвращает его id.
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

// insertItem вставляет локализацию предмета в реестр.
func insertItem(t *testing.T, db *sql.DB, itemID, name string) {
	t.Helper()

	if _, err := db.Exec(
		`INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', ?, ?)`,
		itemID, name); err != nil {
		t.Fatalf("вставить предмет: %v", err)
	}
}

// itoa переводит id в строку.
func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

// resourceCount возвращает количество ресурса itemID в списке или -1, если его нет.
func resourceCount(items []dto.StockpileResourceDTO, itemID string) int64 {
	for _, it := range items {
		if it.ItemID == itemID {
			return it.ItemCount
		}
	}
	return -1
}

// itemIDs возвращает список item_id из ответа.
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
	})

	t.Run("неизвестный склад", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/stockpiles/999/resources", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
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
	})

	t.Run("ресурс не найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodPost, base+"/withdraw", `{"item_id":"minecraft:stone","count":1}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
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
		name string
		err  error
		want int
	}{
		{"не найдено", svc.ErrNotFound, http.StatusNotFound},
		{"недостаточно", svc.ErrInsufficient, http.StatusConflict},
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
