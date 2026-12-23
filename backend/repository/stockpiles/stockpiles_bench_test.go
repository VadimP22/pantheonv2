package stockpiles

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"backend/internal/benchdb"
	model "backend/model/stockpiles"
)

var (
	benchStockpilesSink      []model.Stockpile
	benchStockpilesCountSink int64
)

func benchNewStockpilesRepo(b *testing.B) (*StockpilesRepository, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(db), db
}

func benchSeedStockpiles(b *testing.B, db *sql.DB) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида складов: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	dimensions := []string{"overworld", "nether", "end"}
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
		b.Fatalf("зафиксировать сид складов: %v", err)
	}
}

func BenchmarkStockpilesList(b *testing.B) {
	repo, db := benchNewStockpilesRepo(b)
	benchSeedStockpiles(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := repo.List()
		if err != nil {
			b.Fatalf("List: %v", err)
		}
		benchStockpilesSink = items
	}
}

func BenchmarkStockpilesListPaged(b *testing.B) {
	repo, db := benchNewStockpilesRepo(b)
	benchSeedStockpiles(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := repo.ListPaged(50, 0)
		if err != nil {
			b.Fatalf("ListPaged: %v", err)
		}
		benchStockpilesSink = items
	}
}

func BenchmarkStockpilesCount(b *testing.B) {
	repo, db := benchNewStockpilesRepo(b)
	benchSeedStockpiles(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n, err := repo.Count()
		if err != nil {
			b.Fatalf("Count: %v", err)
		}
		benchStockpilesCountSink = n
	}
}

func BenchmarkStockpilesSearch(b *testing.B) {
	repo, db := benchNewStockpilesRepo(b)
	benchSeedStockpiles(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := repo.Search("склад")
		if err != nil {
			b.Fatalf("Search: %v", err)
		}
		benchStockpilesSink = items
	}
}
