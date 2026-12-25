package stockpile_resources

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"backend/dto"
	"backend/internal/benchdb"
	model "backend/model/stockpile_resources"
	regrepo "backend/repository/item_registry"
	resourcesrepo "backend/repository/stockpile_resources"
	stockpilesrepo "backend/repository/stockpiles"
	svc "backend/services/stockpile_resources"
)

var (
	benchStockpileResourcesResponseSink *httptest.ResponseRecorder
	benchStockpileResourcesDTOSink      dto.StockpileResourceDTO
	benchStockpileResourcesDTOListSink  []dto.StockpileResourceDTO
)

type benchStockpileResourcesControllerSeed struct {
	stockpileID    int64
	existingItemID string
	partialItemID  string
	query          string
}

func benchNewStockpileResourcesMux(b *testing.B) (*http.ServeMux, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	ctrl := New(svc.New(
		resourcesrepo.New(db),
		stockpilesrepo.New(db),
		regrepo.New(db),
	))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, db
}

func benchSeedStockpileResourcesController(b *testing.B, db *sql.DB) benchStockpileResourcesControllerSeed {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида ресурсов контроллера: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		"Склад ресурсов", "minecraft:overworld", "minecraft:chest", 0, 64, 0, now,
	)
	if err != nil {
		b.Fatalf("вставить склад ресурсов: %v", err)
	}
	stockpileID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id склада ресурсов: %v", err)
	}

	for i := 0; i < 50; i++ {
		if _, err := tx.Exec(
			"INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', ?, ?)",
			fmt.Sprintf("minecraft:item_%03d", i), fmt.Sprintf("Предмет %d", i+1),
		); err != nil {
			b.Fatalf("вставить локализацию %d: %v", i, err)
		}
	}
	if _, err := tx.Exec(
		"INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', 'minecraft:stick', 'Палка')",
	); err != nil {
		b.Fatalf("вставить локализацию stick: %v", err)
	}
	if _, err := tx.Exec(
		"INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', 'minecraft:stone', 'Камень')",
	); err != nil {
		b.Fatalf("вставить локализацию stone: %v", err)
	}

	for i := 0; i < 50; i++ {
		count := int64((i*7)%10 + 1)
		if i == 0 {
			count = model.MaxResourceCount
		}
		if i == 1 {
			count = 100
		}
		if _, err := tx.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			stockpileID, fmt.Sprintf("minecraft:item_%03d", i), count,
		); err != nil {
			b.Fatalf("вставить ресурс %d: %v", i, err)
		}
	}
	if _, err := tx.Exec(
		"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, 'minecraft:stick', 5)",
		stockpileID,
	); err != nil {
		b.Fatalf("вставить ресурс stick: %v", err)
	}
	if _, err := tx.Exec(
		"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, 'minecraft:stone', 3)",
		stockpileID,
	); err != nil {
		b.Fatalf("вставить ресурс stone: %v", err)
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид ресурсов контроллера: %v", err)
	}

	return benchStockpileResourcesControllerSeed{
		stockpileID:    stockpileID,
		existingItemID: "minecraft:item_001",
		partialItemID:  "minecraft:item_000",
		query:          "палка",
	}
}

func BenchmarkStockpileResourcesList(b *testing.B) {
	b.Run("без запроса", func(b *testing.B) {
		mux, db := benchNewStockpileResourcesMux(b)
		seed := benchSeedStockpileResourcesController(b, db)
		target := fmt.Sprintf("/api/stockpiles/%d/resources", seed.stockpileID)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, target, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
			}
			benchStockpileResourcesResponseSink = rec
		}
	})
	b.Run("с запросом", func(b *testing.B) {
		mux, db := benchNewStockpileResourcesMux(b)
		seed := benchSeedStockpileResourcesController(b, db)
		target := fmt.Sprintf("/api/stockpiles/%d/resources?query=%s", seed.stockpileID, url.QueryEscape(seed.query))
		warmReq := httptest.NewRequest(http.MethodGet, target, nil)
		warmRec := httptest.NewRecorder()
		mux.ServeHTTP(warmRec, warmReq)
		if warmRec.Code != http.StatusOK {
			b.Fatalf("прогрев: статус = %d, ожидается %d", warmRec.Code, http.StatusOK)
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, target, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
			}
			benchStockpileResourcesResponseSink = rec
		}
	})
}

func BenchmarkStockpileResourcesDeposit(b *testing.B) {
	mux, db := benchNewStockpileResourcesMux(b)
	seed := benchSeedStockpileResourcesController(b, db)
	target := fmt.Sprintf("/api/stockpiles/%d/resources/deposit", seed.stockpileID)
	body := fmt.Sprintf(`{"item_id":%q,"count":1}`, seed.existingItemID)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchStockpileResourcesResponseSink = rec
	}
}

func BenchmarkStockpileResourcesWithdraw(b *testing.B) {
	mux, db := benchNewStockpileResourcesMux(b)
	seed := benchSeedStockpileResourcesController(b, db)
	target := fmt.Sprintf("/api/stockpiles/%d/resources/withdraw", seed.stockpileID)
	body := fmt.Sprintf(`{"item_id":%q,"count":1}`, seed.partialItemID)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
		benchStockpileResourcesResponseSink = rec
	}
}

func BenchmarkStockpileResourcesValidation(b *testing.B) {
	cases := []struct {
		name       string
		method     string
		path       func(seed benchStockpileResourcesControllerSeed) string
		body       func(seed benchStockpileResourcesControllerSeed) string
		wantStatus int
	}{
		{
			name:   "некорректный id списка",
			method: http.MethodGet,
			path: func(seed benchStockpileResourcesControllerSeed) string {
				return "/api/stockpiles/0/resources"
			},
			body: func(seed benchStockpileResourcesControllerSeed) string {
				return ""
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "нечисловой id депозита",
			method: http.MethodPost,
			path: func(seed benchStockpileResourcesControllerSeed) string {
				return "/api/stockpiles/abc/resources/deposit"
			},
			body: func(seed benchStockpileResourcesControllerSeed) string {
				return `{"item_id":"minecraft:stick","count":1}`
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "битый JSON",
			method: http.MethodPost,
			path: func(seed benchStockpileResourcesControllerSeed) string {
				return fmt.Sprintf("/api/stockpiles/%d/resources/deposit", seed.stockpileID)
			},
			body: func(seed benchStockpileResourcesControllerSeed) string {
				return "{"
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "пустой item_id",
			method: http.MethodPost,
			path: func(seed benchStockpileResourcesControllerSeed) string {
				return fmt.Sprintf("/api/stockpiles/%d/resources/deposit", seed.stockpileID)
			},
			body: func(seed benchStockpileResourcesControllerSeed) string {
				return `{"item_id":"   ","count":1}`
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "нулевое количество",
			method: http.MethodPost,
			path: func(seed benchStockpileResourcesControllerSeed) string {
				return fmt.Sprintf("/api/stockpiles/%d/resources/deposit", seed.stockpileID)
			},
			body: func(seed benchStockpileResourcesControllerSeed) string {
				return `{"item_id":"minecraft:stick","count":0}`
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "неизвестный предмет",
			method: http.MethodPost,
			path: func(seed benchStockpileResourcesControllerSeed) string {
				return fmt.Sprintf("/api/stockpiles/%d/resources/deposit", seed.stockpileID)
			},
			body: func(seed benchStockpileResourcesControllerSeed) string {
				return `{"item_id":"minecraft:unknown","count":1}`
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "неизвестный склад",
			method: http.MethodGet,
			path: func(seed benchStockpileResourcesControllerSeed) string {
				return "/api/stockpiles/999/resources"
			},
			body: func(seed benchStockpileResourcesControllerSeed) string {
				return ""
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:   "неизвестный ресурс",
			method: http.MethodPost,
			path: func(seed benchStockpileResourcesControllerSeed) string {
				return fmt.Sprintf("/api/stockpiles/%d/resources/withdraw", seed.stockpileID)
			},
			body: func(seed benchStockpileResourcesControllerSeed) string {
				return `{"item_id":"minecraft:missing","count":1}`
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:   "недостаточно ресурсов",
			method: http.MethodPost,
			path: func(seed benchStockpileResourcesControllerSeed) string {
				return fmt.Sprintf("/api/stockpiles/%d/resources/withdraw", seed.stockpileID)
			},
			body: func(seed benchStockpileResourcesControllerSeed) string {
				return fmt.Sprintf(`{"item_id":%q,"count":1000}`, seed.existingItemID)
			},
			wantStatus: http.StatusConflict,
		},
	}

	for _, tc := range cases {
		tc := tc
		b.Run(tc.name, func(b *testing.B) {
			mux, db := benchNewStockpileResourcesMux(b)
			seed := benchSeedStockpileResourcesController(b, db)
			target := tc.path(seed)
			body := tc.body(seed)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				req := httptest.NewRequest(tc.method, target, strings.NewReader(body))
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)
				if rec.Code != tc.wantStatus {
					b.Fatalf("статус = %d, ожидается %d", rec.Code, tc.wantStatus)
				}
				benchStockpileResourcesResponseSink = rec
			}
		})
	}
}

func BenchmarkStockpileResourcesToDTO(b *testing.B) {
	m := model.StockpileResource{
		ID:          1,
		StockpileID: 2,
		ItemID:      "minecraft:stick",
		ItemCount:   5,
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchStockpileResourcesDTOSink = toDTO(m)
	}
}

func BenchmarkStockpileResourcesToDTOList(b *testing.B) {
	items := make([]model.StockpileResource, 200)
	for i := range items {
		items[i] = model.StockpileResource{
			ID:          int64(i + 1),
			StockpileID: 1,
			ItemID:      fmt.Sprintf("minecraft:item_%03d", i),
			ItemCount:   int64(i + 1),
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchStockpileResourcesDTOListSink = toDTOList(items)
	}
}
