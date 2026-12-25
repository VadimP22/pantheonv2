package stockpiles

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"backend/internal/benchdb"
	model "backend/model/stockpiles"
	repo "backend/repository/stockpiles"
)

var (
	benchStockpilesSink        []model.Stockpile
	benchStockpilesItemSink    model.Stockpile
	benchStockpilesCountSink   int64
	benchStockpilesTotalSink   int64
	benchStockpilesIDSink      int64
	benchStockpilesUpdatedSink model.Stockpile
)

func benchNewStockpilesService(b *testing.B) (*StockpilesService, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(repo.New(db)), db
}

func benchSeedStockpilesService(b *testing.B, db *sql.DB) []int64 {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида складов сервиса: %v", err)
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
		b.Fatalf("зафиксировать сид складов сервиса: %v", err)
	}
	return ids
}

func benchSeedStockpilesServiceForDelete(b *testing.B, db *sql.DB) []int64 {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида складов сервиса для удаления: %v", err)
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
		b.Fatalf("зафиксировать сид складов сервиса для удаления: %v", err)
	}
	return ids
}

func BenchmarkStockpilesList(b *testing.B) {
	svc, db := benchNewStockpilesService(b)
	benchSeedStockpilesService(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := svc.List()
		if err != nil {
			b.Fatalf("List: %v", err)
		}
		benchStockpilesSink = items
	}
}

func BenchmarkStockpilesListPaged(b *testing.B) {
	svc, db := benchNewStockpilesService(b)
	benchSeedStockpilesService(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := svc.ListPaged(50, 0)
		if err != nil {
			b.Fatalf("ListPaged: %v", err)
		}
		benchStockpilesSink = items
	}
}

func BenchmarkStockpilesListPagedWithTotal(b *testing.B) {
	svc, db := benchNewStockpilesService(b)
	benchSeedStockpilesService(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, total, err := svc.ListPagedWithTotal(50, 0)
		if err != nil {
			b.Fatalf("ListPagedWithTotal: %v", err)
		}
		benchStockpilesSink = items
		benchStockpilesTotalSink = total
	}
}

func BenchmarkStockpilesCount(b *testing.B) {
	svc, db := benchNewStockpilesService(b)
	benchSeedStockpilesService(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n, err := svc.Count()
		if err != nil {
			b.Fatalf("Count: %v", err)
		}
		benchStockpilesCountSink = n
	}
}

func BenchmarkStockpilesGetByID(b *testing.B) {
	svc, db := benchNewStockpilesService(b)
	ids := benchSeedStockpilesService(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		item, err := svc.GetByID(ids[i%len(ids)])
		if err != nil {
			b.Fatalf("GetByID: %v", err)
		}
		benchStockpilesItemSink = item
	}
}

func BenchmarkStockpilesSearch(b *testing.B) {
	svc, db := benchNewStockpilesService(b)
	benchSeedStockpilesService(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := svc.Search("склад")
		if err != nil {
			b.Fatalf("Search: %v", err)
		}
		benchStockpilesSink = items
	}
}

func BenchmarkStockpilesCreate(b *testing.B) {
	svc, db := benchNewStockpilesService(b)
	benchSeedStockpilesService(b, db)
	in := model.Stockpile{
		Name:      "Новый склад",
		Dimension: "overworld",
		IconName:  "minecraft:chest",
		X:         1,
		Y:         64,
		Z:         2,
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		created, err := svc.Create(in)
		if err != nil {
			b.Fatalf("Create: %v", err)
		}
		benchStockpilesItemSink = created
	}
}

func BenchmarkStockpilesUpdate(b *testing.B) {
	svc, db := benchNewStockpilesService(b)
	ids := benchSeedStockpilesService(b, db)
	name := "Обновлённый склад"
	x := 42.0
	in := model.UpdateStockpileInput{Name: &name, X: &x}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		updated, err := svc.Update(ids[i%len(ids)], in)
		if err != nil {
			b.Fatalf("Update: %v", err)
		}
		benchStockpilesUpdatedSink = updated
	}
}

func BenchmarkStockpilesDelete(b *testing.B) {
	svc, db := benchNewStockpilesService(b)
	ids := benchSeedStockpilesServiceForDelete(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := svc.Delete(ids[i]); err != nil {
			b.Fatalf("Delete: %v", err)
		}
		benchStockpilesIDSink = ids[i]
	}
}
