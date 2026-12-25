package stockpile_resources

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"backend/internal/benchdb"
	model "backend/model/stockpile_resources"
	regrepo "backend/repository/item_registry"
	resourcesrepo "backend/repository/stockpile_resources"
	stockpilesrepo "backend/repository/stockpiles"
)

var (
	benchStockpileResourcesListSink  []model.StockpileResource
	benchStockpileResourcesItemSink  model.StockpileResource
	benchStockpileResourcesIDSink    int64
	benchStockpileResourcesErrorSink error
)

type benchStockpileResourcesServiceSeed struct {
	stockpileID    int64
	existingItemID string
	partialItemID  string
	query          string
}

func benchNewStockpileResourcesService(b *testing.B) (*StockpileResourcesService, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(resourcesrepo.New(db), stockpilesrepo.New(db), regrepo.New(db)), db
}

func benchSeedStockpileResourcesService(b *testing.B, db *sql.DB) benchStockpileResourcesServiceSeed {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида ресурсов сервиса: %v", err)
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

	for i := 0; i < 120; i++ {
		if _, err := tx.Exec(
			"INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', ?, ?)",
			fmt.Sprintf("minecraft:item_%03d", i), fmt.Sprintf("Предмет %d", i+1),
		); err != nil {
			b.Fatalf("вставить локализацию %d: %v", i, err)
		}
	}

	for i := 0; i < 120; i++ {
		count := int64((i*7)%10 + 1)
		if i == 0 {
			count = model.MaxResourceCount
		}
		if i == 1 {
			count = 10
		}
		if _, err := tx.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			stockpileID, fmt.Sprintf("minecraft:item_%03d", i), count,
		); err != nil {
			b.Fatalf("вставить ресурс %d: %v", i, err)
		}
	}

	for i := 0; i < 10; i++ {
		if _, err := tx.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			otherID, fmt.Sprintf("minecraft:item_%03d", i), int64(i+1),
		); err != nil {
			b.Fatalf("вставить ресурс %d другого склада: %v", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид ресурсов сервиса: %v", err)
	}

	return benchStockpileResourcesServiceSeed{
		stockpileID:    stockpileID,
		existingItemID: "minecraft:item_001",
		partialItemID:  "minecraft:item_000",
		query:          "предмет 1",
	}
}

func benchSeedStockpileResourcesServiceForDepositNew(b *testing.B, db *sql.DB) (int64, []string) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида нового ресурса сервиса: %v", err)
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
		b.Fatalf("зафиксировать сид нового ресурса сервиса: %v", err)
	}
	return stockpileID, itemIDs
}

func benchSeedStockpileResourcesServiceForWithdrawToZero(b *testing.B, db *sql.DB) (int64, []string) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида списания в ноль сервиса: %v", err)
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
		b.Fatalf("зафиксировать сид списания в ноль сервиса: %v", err)
	}
	return stockpileID, itemIDs
}

func BenchmarkStockpileResourcesListByStockpile(b *testing.B) {
	b.Run("без запроса", func(b *testing.B) {
		svc, db := benchNewStockpileResourcesService(b)
		seed := benchSeedStockpileResourcesService(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			items, err := svc.ListByStockpile(seed.stockpileID, "")
			if err != nil {
				b.Fatalf("ListByStockpile: %v", err)
			}
			benchStockpileResourcesListSink = items
		}
	})
	b.Run("с запросом", func(b *testing.B) {
		svc, db := benchNewStockpileResourcesService(b)
		seed := benchSeedStockpileResourcesService(b, db)
		if _, err := svc.ListByStockpile(seed.stockpileID, seed.query); err != nil {
			b.Fatalf("ListByStockpile прогрев: %v", err)
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			items, err := svc.ListByStockpile(seed.stockpileID, seed.query)
			if err != nil {
				b.Fatalf("ListByStockpile: %v", err)
			}
			benchStockpileResourcesListSink = items
		}
	})
}

func BenchmarkStockpileResourcesDeposit(b *testing.B) {
	b.Run("новый ресурс", func(b *testing.B) {
		svc, db := benchNewStockpileResourcesService(b)
		stockpileID, itemIDs := benchSeedStockpileResourcesServiceForDepositNew(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec, err := svc.Deposit(stockpileID, itemIDs[i], 1)
			if err != nil {
				b.Fatalf("Deposit: %v", err)
			}
			benchStockpileResourcesItemSink = rec
		}
	})
	b.Run("существующий ресурс", func(b *testing.B) {
		svc, db := benchNewStockpileResourcesService(b)
		seed := benchSeedStockpileResourcesService(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec, err := svc.Deposit(seed.stockpileID, seed.existingItemID, 1)
			if err != nil {
				b.Fatalf("Deposit: %v", err)
			}
			benchStockpileResourcesItemSink = rec
		}
	})
}

func BenchmarkStockpileResourcesWithdraw(b *testing.B) {
	b.Run("частичное списание", func(b *testing.B) {
		svc, db := benchNewStockpileResourcesService(b)
		seed := benchSeedStockpileResourcesService(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := svc.Withdraw(seed.stockpileID, seed.partialItemID, 1); err != nil {
				b.Fatalf("Withdraw: %v", err)
			}
			benchStockpileResourcesIDSink = seed.stockpileID
		}
	})
	b.Run("списание до нуля", func(b *testing.B) {
		svc, db := benchNewStockpileResourcesService(b)
		stockpileID, itemIDs := benchSeedStockpileResourcesServiceForWithdrawToZero(b, db)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := svc.Withdraw(stockpileID, itemIDs[i], 1); err != nil {
				b.Fatalf("Withdraw: %v", err)
			}
			benchStockpileResourcesIDSink = stockpileID
		}
	})
}

func BenchmarkStockpileResourcesValidation(b *testing.B) {
	cases := []struct {
		name string
		want error
		call func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error
	}{
		{
			name: "deposit: склад <= 0",
			want: ErrInvalidInput,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				_, err := svc.Deposit(0, seed.existingItemID, 1)
				return err
			},
		},
		{
			name: "deposit: пустой item",
			want: ErrInvalidInput,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				_, err := svc.Deposit(seed.stockpileID, "   ", 1)
				return err
			},
		},
		{
			name: "deposit: count < 1",
			want: ErrInvalidInput,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				_, err := svc.Deposit(seed.stockpileID, seed.existingItemID, 0)
				return err
			},
		},
		{
			name: "deposit: count > max",
			want: ErrInvalidInput,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				_, err := svc.Deposit(seed.stockpileID, seed.existingItemID, model.MaxResourceCount+1)
				return err
			},
		},
		{
			name: "deposit: неизвестный склад",
			want: ErrNotFound,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				_, err := svc.Deposit(999, seed.existingItemID, 1)
				return err
			},
		},
		{
			name: "deposit: неизвестный предмет",
			want: ErrInvalidInput,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				_, err := svc.Deposit(seed.stockpileID, "minecraft:unknown", 1)
				return err
			},
		},
		{
			name: "withdraw: склад <= 0",
			want: ErrInvalidInput,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				return svc.Withdraw(0, seed.existingItemID, 1)
			},
		},
		{
			name: "withdraw: пустой item",
			want: ErrInvalidInput,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				return svc.Withdraw(seed.stockpileID, "   ", 1)
			},
		},
		{
			name: "withdraw: count вне диапазона",
			want: ErrInvalidInput,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				return svc.Withdraw(seed.stockpileID, seed.existingItemID, model.MaxResourceCount+1)
			},
		},
		{
			name: "withdraw: неизвестный склад",
			want: ErrNotFound,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				return svc.Withdraw(999, seed.existingItemID, 1)
			},
		},
		{
			name: "withdraw: ресурс не найден",
			want: ErrNotFound,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				return svc.Withdraw(seed.stockpileID, "minecraft:missing", 1)
			},
		},
		{
			name: "withdraw: недостаточно ресурсов",
			want: ErrInsufficient,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				return svc.Withdraw(seed.stockpileID, seed.existingItemID, 1000)
			},
		},
		{
			name: "list: склад <= 0",
			want: ErrInvalidInput,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				_, err := svc.ListByStockpile(0, "")
				return err
			},
		},
		{
			name: "list: неизвестный склад",
			want: ErrNotFound,
			call: func(svc *StockpileResourcesService, seed benchStockpileResourcesServiceSeed) error {
				_, err := svc.ListByStockpile(999, "")
				return err
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		b.Run(tc.name, func(b *testing.B) {
			svc, db := benchNewStockpileResourcesService(b)
			seed := benchSeedStockpileResourcesService(b, db)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				err := tc.call(svc, seed)
				if !errors.Is(err, tc.want) {
					b.Fatalf("ожидалась %v, получено %v", tc.want, err)
				}
				benchStockpileResourcesErrorSink = err
			}
		})
	}
}
