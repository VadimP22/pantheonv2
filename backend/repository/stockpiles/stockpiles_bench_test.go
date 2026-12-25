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

var (
	benchStockpilesIDSink      int64
	benchStockpilesItemSink    *model.Stockpile
	benchStockpilesModelSink   model.Stockpile
	benchStockpilesTotalSink   int64
	benchStockpilesUpdatedSink bool
)

func benchStockpilesIDs(b *testing.B, db *sql.DB) []int64 {
	b.Helper()

	rows, err := db.Query("SELECT id FROM stockpiles ORDER BY id")
	if err != nil {
		b.Fatalf("запросить id складов: %v", err)
	}
	defer rows.Close()

	ids := make([]int64, 0, 200)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			b.Fatalf("прочитать id склада: %v", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		b.Fatalf("перебрать id складов: %v", err)
	}
	return ids
}

func benchSeedStockpilesForDelete(b *testing.B, db *sql.DB) []int64 {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида складов для удаления: %v", err)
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
		b.Fatalf("зафиксировать сид складов для удаления: %v", err)
	}
	return ids
}

func BenchmarkStockpilesCreate(b *testing.B) {
	repo, db := benchNewStockpilesRepo(b)
	benchSeedStockpiles(b, db)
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
		s := in
		if err := repo.Create(&s); err != nil {
			b.Fatalf("Create: %v", err)
		}
		benchStockpilesIDSink = s.ID
	}
}

func BenchmarkStockpilesGetByID(b *testing.B) {
	repo, db := benchNewStockpilesRepo(b)
	benchSeedStockpiles(b, db)
	ids := benchStockpilesIDs(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		item, err := repo.GetByID(ids[i%len(ids)])
		if err != nil {
			b.Fatalf("GetByID: %v", err)
		}
		benchStockpilesItemSink = item
	}
}

func BenchmarkStockpilesListPagedWithTotal(b *testing.B) {
	repo, db := benchNewStockpilesRepo(b)
	benchSeedStockpiles(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, total, err := repo.ListPagedWithTotal(50, 0)
		if err != nil {
			b.Fatalf("ListPagedWithTotal: %v", err)
		}
		benchStockpilesSink = items
		benchStockpilesTotalSink = total
	}
}

func BenchmarkStockpilesUpdate(b *testing.B) {
	repo, db := benchNewStockpilesRepo(b)
	benchSeedStockpiles(b, db)
	ids := benchStockpilesIDs(b, db)
	name := "Обновлённый склад"
	x := 42.0
	in := model.UpdateStockpileInput{Name: &name, X: &x}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ok, err := repo.Update(ids[i%len(ids)], in)
		if err != nil {
			b.Fatalf("Update: %v", err)
		}
		benchStockpilesUpdatedSink = ok
	}
}

func BenchmarkStockpilesUpdateReturning(b *testing.B) {
	repo, db := benchNewStockpilesRepo(b)
	benchSeedStockpiles(b, db)
	ids := benchStockpilesIDs(b, db)
	name := "Обновлённый склад"
	x := 42.0
	in := model.UpdateStockpileInput{Name: &name, X: &x}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		updated, err := repo.UpdateReturning(ids[i%len(ids)], in)
		if err != nil {
			b.Fatalf("UpdateReturning: %v", err)
		}
		benchStockpilesModelSink = updated
	}
}

func BenchmarkStockpilesTouch(b *testing.B) {
	repo, db := benchNewStockpilesRepo(b)
	benchSeedStockpiles(b, db)
	ids := benchStockpilesIDs(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		id := ids[i%len(ids)]
		if err := repo.Touch(id); err != nil {
			b.Fatalf("Touch: %v", err)
		}
		benchStockpilesIDSink = id
	}
}

func BenchmarkStockpilesDelete(b *testing.B) {
	repo, db := benchNewStockpilesRepo(b)
	ids := benchSeedStockpilesForDelete(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := repo.Delete(ids[i]); err != nil {
			b.Fatalf("Delete: %v", err)
		}
		benchStockpilesIDSink = ids[i]
	}
}

func BenchmarkStockpilesSearchVariants(b *testing.B) {
	repo, db := benchNewStockpilesRepo(b)
	benchSeedStockpiles(b, db)
	cases := []struct {
		name  string
		query string
	}{
		{name: "по измерению", query: "nether"},
		{name: "регистр", query: "СКЛАД"},
		{name: "нет совпадений", query: "нет-такого-значения"},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				items, err := repo.Search(tc.query)
				if err != nil {
					b.Fatalf("Search: %v", err)
				}
				benchStockpilesSink = items
			}
		})
	}
}
