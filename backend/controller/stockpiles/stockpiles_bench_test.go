package stockpiles

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"backend/dto"
	"backend/internal/benchdb"
	model "backend/model/stockpiles"
	repo "backend/repository/stockpiles"
	svc "backend/services/stockpiles"
)

var (
	benchStockpilesResponseSink *httptest.ResponseRecorder
	benchStockpilesDTOSink      dto.StockpileDTO
	benchStockpilesDTOListSink  []dto.StockpileDTO
)

func benchNewStockpilesMux(b *testing.B) (*http.ServeMux, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	ctrl := New(svc.New(repo.New(db)))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, db
}

func benchSeedStockpilesController(b *testing.B, db *sql.DB) []int64 {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида складов контроллера: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	dimensions := []string{"overworld", "nether", "end"}
	ids := make([]int64, 0, 200)
	for i := 0; i < 200; i++ {
		res, err := tx.Exec(
			"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
			fmt.Sprintf("Склад %d", i+1), dimensions[i%len(dimensions)], "minecraft:chest", i, i*2, i*3, now,
		)
		if err != nil {
			b.Fatalf("вставить склад %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id склада %d: %v", i, err)
		}
		ids = append(ids, id)
		for j := 0; j < 10; j++ {
			if _, err := tx.Exec(
				"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
				id, fmt.Sprintf("minecraft:item_%d", j), int64((j+1)*8),
			); err != nil {
				b.Fatalf("вставить ресурс %d склада %d: %v", j, i, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид складов контроллера: %v", err)
	}
	return ids
}

func benchSeedStockpilesControllerForDelete(b *testing.B, db *sql.DB) []int64 {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида складов контроллера для удаления: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	ids := make([]int64, 0, b.N)
	for i := 0; i < b.N; i++ {
		res, err := tx.Exec(
			"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
			fmt.Sprintf("Склад удаления %d", i+1), "overworld", "minecraft:chest", i, i*2, i*3, now,
		)
		if err != nil {
			b.Fatalf("вставить склад удаления %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id склада удаления %d: %v", i, err)
		}
		ids = append(ids, id)
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид складов контроллера для удаления: %v", err)
	}
	return ids
}

func BenchmarkStockpilesList(b *testing.B) {
	mux, db := benchNewStockpilesMux(b)
	benchSeedStockpilesController(b, db)
	cases := []struct {
		name   string
		target string
	}{
		{name: "по умолчанию", target: "/api/stockpiles"},
		{name: "вторая страница", target: "/api/stockpiles?page=2&page_size=50"},
	}
	for _, tc := range cases {
		tc := tc
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				req := httptest.NewRequest(http.MethodGet, tc.target, nil)
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
				}
				benchStockpilesResponseSink = rec
			}
		})
	}
}

func BenchmarkStockpilesCreate(b *testing.B) {
	mux, db := benchNewStockpilesMux(b)
	benchSeedStockpilesController(b, db)
	const body = `{"name":"Новый склад","dimension":"minecraft:overworld","icon_name":"minecraft:chest","x":1,"y":64,"z":2}`

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/stockpiles", strings.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		benchStockpilesResponseSink = rec
	}
}

func BenchmarkStockpilesGetByID(b *testing.B) {
	mux, db := benchNewStockpilesMux(b)
	ids := benchSeedStockpilesController(b, db)
	targets := make([]string, len(ids))
	for i, id := range ids {
		targets[i] = fmt.Sprintf("/api/stockpiles/%d", id)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, targets[i%len(targets)], nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchStockpilesResponseSink = rec
	}
}

func BenchmarkStockpilesUpdate(b *testing.B) {
	mux, db := benchNewStockpilesMux(b)
	ids := benchSeedStockpilesController(b, db)
	targets := make([]string, len(ids))
	for i, id := range ids {
		targets[i] = fmt.Sprintf("/api/stockpiles/%d", id)
	}
	const body = `{"name":"Обновлённый склад","x":42}`

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPut, targets[i%len(targets)], strings.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchStockpilesResponseSink = rec
	}
}

func BenchmarkStockpilesDelete(b *testing.B) {
	mux, db := benchNewStockpilesMux(b)
	ids := benchSeedStockpilesControllerForDelete(b, db)
	targets := make([]string, len(ids))
	for i, id := range ids {
		targets[i] = fmt.Sprintf("/api/stockpiles/%d", id)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodDelete, targets[i], nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
		benchStockpilesResponseSink = rec
	}
}

func BenchmarkStockpilesValidation(b *testing.B) {
	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		wantStatus int
	}{
		{name: "некорректный id", method: http.MethodGet, target: "/api/stockpiles/abc", wantStatus: http.StatusBadRequest},
		{name: "некорректная пагинация", method: http.MethodGet, target: "/api/stockpiles?page=0", wantStatus: http.StatusBadRequest},
		{name: "битый JSON", method: http.MethodPost, target: "/api/stockpiles", body: "{", wantStatus: http.StatusBadRequest},
		{name: "пустое имя", method: http.MethodPost, target: "/api/stockpiles", body: `{"dimension":"minecraft:overworld"}`, wantStatus: http.StatusBadRequest},
		{name: "пустая размерность", method: http.MethodPost, target: "/api/stockpiles", body: `{"name":"Склад"}`, wantStatus: http.StatusBadRequest},
		{name: "битый JSON обновления", method: http.MethodPut, target: "/api/stockpiles/1", body: "{", wantStatus: http.StatusBadRequest},
		{name: "пустое тело обновления", method: http.MethodPut, target: "/api/stockpiles/1", body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "неизвестный склад", method: http.MethodGet, target: "/api/stockpiles/999", wantStatus: http.StatusNotFound},
	}

	for _, tc := range cases {
		tc := tc
		b.Run(tc.name, func(b *testing.B) {
			mux, _ := benchNewStockpilesMux(b)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				req := httptest.NewRequest(tc.method, tc.target, strings.NewReader(tc.body))
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)
				if rec.Code != tc.wantStatus {
					b.Fatalf("статус = %d, ожидается %d", rec.Code, tc.wantStatus)
				}
				benchStockpilesResponseSink = rec
			}
		})
	}
}

func BenchmarkStockpilesToDTO(b *testing.B) {
	m := model.Stockpile{
		ID:            1,
		Name:          "Склад",
		Dimension:     "minecraft:overworld",
		IconName:      "minecraft:chest",
		X:             1,
		Y:             64,
		Z:             2,
		UpdatedAt:     time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		ItemCount:     100,
		ItemTypeCount: 10,
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchStockpilesDTOSink = toDTO(m)
	}
}

func BenchmarkStockpilesToDTOList(b *testing.B) {
	items := make([]model.Stockpile, 200)
	for i := range items {
		items[i] = model.Stockpile{
			ID:            int64(i + 1),
			Name:          fmt.Sprintf("Склад %d", i+1),
			Dimension:     "minecraft:overworld",
			IconName:      "minecraft:chest",
			X:             float64(i),
			Y:             64,
			Z:             0,
			UpdatedAt:     time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
			ItemCount:     int64(i * 10),
			ItemTypeCount: int64(i % 10),
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchStockpilesDTOListSink = toDTOList(items)
	}
}
