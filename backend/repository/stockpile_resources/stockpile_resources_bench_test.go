package stockpile_resources

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"backend/internal/benchdb"
	model "backend/model/stockpile_resources"
)

var (
	benchStockpileResourcesListSink    []model.StockpileResource
	benchStockpileResourcesItemSink    *model.StockpileResource
	benchStockpileResourcesModelSink   model.StockpileResource
	benchStockpileResourcesIDSink      int64
	benchStockpileResourcesUpdatedSink bool
)

type benchStockpileResourcesSeed struct {
	stockpileID      int64
	otherStockpileID int64
	resourceIDs      []int64
	existingItemID   string
	newItemID        string
	partialItemID    string
}

func benchNewStockpileResourcesRepo(b *testing.B) (*StockpileResourcesRepository, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(db), db
}

func benchSeedStockpileResources(b *testing.B, db *sql.DB) benchStockpileResourcesSeed {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида ресурсов: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		"Склад ресурсов", "overworld", "minecraft:chest", 0, 64, 0, now,
	)
	if err != nil {
		b.Fatalf("вставить склад ресурсов: %v", err)
	}
	stockpileID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id склада ресурсов: %v", err)
	}

	res, err = tx.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		"Другой склад", "nether", "minecraft:chest", 10, 70, 20, now,
	)
	if err != nil {
		b.Fatalf("вставить другой склад: %v", err)
	}
	otherID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id другого склада: %v", err)
	}

	for i := 0; i < 100; i++ {
		if _, err := tx.Exec(
			"INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', ?, ?)",
			fmt.Sprintf("minecraft:item_%03d", i), fmt.Sprintf("Предмет %d", i+1),
		); err != nil {
			b.Fatalf("вставить локализацию %d: %v", i, err)
		}
	}

	resourceIDs := make([]int64, 0, 50)
	for i := 0; i < 50; i++ {
		count := int64(i%10 + 1)
		if i == 0 {
			count = model.MaxResourceCount
		}
		if i == 1 {
			count = 10
		}
		res, err := tx.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			stockpileID, fmt.Sprintf("minecraft:item_%03d", i), count,
		)
		if err != nil {
			b.Fatalf("вставить ресурс %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id ресурса %d: %v", i, err)
		}
		resourceIDs = append(resourceIDs, id)
	}

	for i := 0; i < 20; i++ {
		if _, err := tx.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			otherID, fmt.Sprintf("minecraft:item_%03d", i), int64(i+1),
		); err != nil {
			b.Fatalf("вставить ресурс %d другого склада: %v", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид ресурсов: %v", err)
	}

	return benchStockpileResourcesSeed{
		stockpileID:      stockpileID,
		otherStockpileID: otherID,
		resourceIDs:      resourceIDs,
		existingItemID:   "minecraft:item_001",
		newItemID:        "minecraft:item_050",
		partialItemID:    "minecraft:item_000",
	}
}

func benchStockpileResourcesSeedForCreate(b *testing.B, db *sql.DB) (int64, []string) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида создания ресурса: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		"Склад создания", "overworld", "minecraft:chest", 0, 64, 0, now,
	)
	if err != nil {
		b.Fatalf("вставить склад создания: %v", err)
	}
	stockpileID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id склада создания: %v", err)
	}

	itemIDs := make([]string, b.N)
	for i := range itemIDs {
		itemIDs[i] = fmt.Sprintf("minecraft:create_%d", i+1)
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид создания ресурса: %v", err)
	}
	return stockpileID, itemIDs
}

func benchStockpileResourcesSeedForDepositNew(b *testing.B, db *sql.DB) (int64, []string) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида нового ресурса: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		"Склад депозита", "overworld", "minecraft:chest", 0, 64, 0, now,
	)
	if err != nil {
		b.Fatalf("вставить склад депозита: %v", err)
	}
	stockpileID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id склада депозита: %v", err)
	}

	itemIDs := make([]string, b.N)
	for i := range itemIDs {
		itemID := fmt.Sprintf("minecraft:new_%d", i+1)
		itemIDs[i] = itemID
		if _, err := tx.Exec(
			"INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', ?, ?)",
			itemID, fmt.Sprintf("Новый предмет %d", i+1),
		); err != nil {
			b.Fatalf("вставить локализацию нового предмета %d: %v", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид нового ресурса: %v", err)
	}
	return stockpileID, itemIDs
}

func benchStockpileResourcesSeedForDelete(b *testing.B, db *sql.DB) (int64, []int64) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида удаления ресурсов: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		"Склад удаления", "overworld", "minecraft:chest", 0, 64, 0, now,
	)
	if err != nil {
		b.Fatalf("вставить склад удаления: %v", err)
	}
	stockpileID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id склада удаления: %v", err)
	}

	resourceIDs := make([]int64, 0, b.N)
	for i := 0; i < b.N; i++ {
		res, err := tx.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			stockpileID, fmt.Sprintf("minecraft:delete_%d", i+1), int64(1),
		)
		if err != nil {
			b.Fatalf("вставить ресурс удаления %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id ресурса удаления %d: %v", i, err)
		}
		resourceIDs = append(resourceIDs, id)
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид удаления ресурсов: %v", err)
	}
	return stockpileID, resourceIDs
}

func benchStockpileResourcesSeedForWithdrawToZero(b *testing.B, db *sql.DB) (int64, []string) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида списания в ноль: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		"Склад списания", "overworld", "minecraft:chest", 0, 64, 0, now,
	)
	if err != nil {
		b.Fatalf("вставить склад списания: %v", err)
	}
	stockpileID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id склада списания: %v", err)
	}

	itemIDs := make([]string, b.N)
	for i := range itemIDs {
		itemID := fmt.Sprintf("minecraft:zero_%d", i+1)
		itemIDs[i] = itemID
		if _, err := tx.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			stockpileID, itemID, int64(1),
		); err != nil {
			b.Fatalf("вставить ресурс списания %d: %v", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид списания в ноль: %v", err)
	}
	return stockpileID, itemIDs
}

func BenchmarkStockpileResourcesGetByID(b *testing.B) {
	repo, db := benchNewStockpileResourcesRepo(b)
	seed := benchSeedStockpileResources(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		item, err := repo.GetByID(seed.resourceIDs[i%len(seed.resourceIDs)])
		if err != nil {
			b.Fatalf("GetByID: %v", err)
		}
		benchStockpileResourcesItemSink = item
	}
}

func BenchmarkStockpileResourcesGetByStockpileAndItem(b *testing.B) {
	repo, db := benchNewStockpileResourcesRepo(b)
	seed := benchSeedStockpileResources(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		item, err := repo.GetByStockpileAndItem(seed.stockpileID, seed.existingItemID)
		if err != nil {
			b.Fatalf("GetByStockpileAndItem: %v", err)
		}
		benchStockpileResourcesItemSink = item
	}
}

func BenchmarkStockpileResourcesListByStockpile(b *testing.B) {
	repo, db := benchNewStockpileResourcesRepo(b)
	seed := benchSeedStockpileResources(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := repo.ListByStockpile(seed.stockpileID)
		if err != nil {
			b.Fatalf("ListByStockpile: %v", err)
		}
		benchStockpileResourcesListSink = items
	}
}

func BenchmarkStockpileResourcesCreate(b *testing.B) {
	repo, db := benchNewStockpileResourcesRepo(b)
	stockpileID, itemIDs := benchStockpileResourcesSeedForCreate(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := model.StockpileResource{StockpileID: stockpileID, ItemID: itemIDs[i], ItemCount: 1}
		if err := repo.Create(&rec); err != nil {
			b.Fatalf("Create: %v", err)
		}
		benchStockpileResourcesIDSink = rec.ID
	}
}

func BenchmarkStockpileResourcesUpdate(b *testing.B) {
	repo, db := benchNewStockpileResourcesRepo(b)
	seed := benchSeedStockpileResources(b, db)
	count := int64(42)
	in := model.UpdateStockpileResourceInput{ItemCount: &count}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ok, err := repo.Update(seed.resourceIDs[i%len(seed.resourceIDs)], in)
		if err != nil {
			b.Fatalf("Update: %v", err)
		}
		benchStockpileResourcesUpdatedSink = ok
	}
}

func BenchmarkStockpileResourcesDelete(b *testing.B) {
	repo, db := benchNewStockpileResourcesRepo(b)
	_, resourceIDs := benchStockpileResourcesSeedForDelete(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := repo.Delete(resourceIDs[i]); err != nil {
			b.Fatalf("Delete: %v", err)
		}
		benchStockpileResourcesIDSink = resourceIDs[i]
	}
}

func BenchmarkStockpileResourcesDeposit(b *testing.B) {
	b.Run("новый ресурс", func(b *testing.B) {
		repo, db := benchNewStockpileResourcesRepo(b)
		stockpileID, itemIDs := benchStockpileResourcesSeedForDepositNew(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec, err := repo.Deposit(stockpileID, itemIDs[i], 1)
			if err != nil {
				b.Fatalf("Deposit: %v", err)
			}
			benchStockpileResourcesModelSink = rec
		}
	})
	b.Run("существующий ресурс", func(b *testing.B) {
		repo, db := benchNewStockpileResourcesRepo(b)
		seed := benchSeedStockpileResources(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec, err := repo.Deposit(seed.stockpileID, seed.existingItemID, 1)
			if err != nil {
				b.Fatalf("Deposit: %v", err)
			}
			benchStockpileResourcesModelSink = rec
		}
	})
}

func BenchmarkStockpileResourcesWithdraw(b *testing.B) {
	b.Run("частичное списание", func(b *testing.B) {
		repo, db := benchNewStockpileResourcesRepo(b)
		seed := benchSeedStockpileResources(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := repo.Withdraw(seed.stockpileID, seed.partialItemID, 1); err != nil {
				b.Fatalf("Withdraw: %v", err)
			}
			benchStockpileResourcesIDSink = seed.stockpileID
		}
	})
	b.Run("списание до нуля", func(b *testing.B) {
		repo, db := benchNewStockpileResourcesRepo(b)
		stockpileID, itemIDs := benchStockpileResourcesSeedForWithdrawToZero(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := repo.Withdraw(stockpileID, itemIDs[i], 1); err != nil {
				b.Fatalf("Withdraw: %v", err)
			}
			benchStockpileResourcesIDSink = stockpileID
		}
	})
}
