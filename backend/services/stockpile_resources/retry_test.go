package stockpile_resources

import (
	"context"
	"testing"
	"time"

	"backend/internal/testdb"
	regrepo "backend/repository/item_registry"
	resourcesrepo "backend/repository/stockpile_resources"
	stockpilesrepo "backend/repository/stockpiles"
)

func TestRegistryRetryTransientBusyThroughService(t *testing.T) {
	tests := []struct {
		name string
		call func(*StockpileResourcesService, int64) error
	}{
		{
			name: "список",
			call: func(svc *StockpileResourcesService, sp int64) error {
				_, err := svc.ListByStockpile(sp, "палка")
				return err
			},
		},
		{
			name: "пополнение",
			call: func(svc *StockpileResourcesService, sp int64) error {
				_, err := svc.Deposit(sp, "minecraft:stick", 1)
				return err
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mainDB := testdb.New(t)
			seedItem(t, mainDB, "minecraft:stick", "Палка")
			sp := seedStockpile(t, mainDB)
			if _, err := mainDB.Exec(
				"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
				sp, "minecraft:stick", 5,
			); err != nil {
				t.Fatalf("засеять ресурс: %v", err)
			}

			regPath, regAdmin := openConcurrentResourcesDB(t)
			seedItem(t, regAdmin, "minecraft:stick", "Палка")
			regDB := openConcurrentResourcesHandleTimeout(t, regPath, 0)
			svc := New(resourcesrepo.New(mainDB), stockpilesrepo.New(mainDB), regrepo.New(regDB))

			lockDB := openConcurrentResourcesHandleTimeout(t, regPath, 0)
			lockConn, err := lockDB.Conn(context.Background())
			if err != nil {
				t.Fatalf("соединение для блокировки: %v", err)
			}
			defer lockConn.Close()
			if _, err := lockConn.ExecContext(context.Background(), "BEGIN EXCLUSIVE"); err != nil {
				t.Fatalf("взять эксклюзивную блокировку: %v", err)
			}
			released := false
			defer func() {
				if !released {
					_, _ = lockConn.ExecContext(context.Background(), "ROLLBACK")
				}
			}()

			done := make(chan error, 1)
			go func() {
				done <- tc.call(svc, sp)
			}()
			time.Sleep(150 * time.Millisecond)
			if _, err := lockConn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
				t.Fatalf("снять блокировку: %v", err)
			}
			released = true

			select {
			case err := <-done:
				if err != nil {
					t.Fatalf("ошибка после снятия блокировки: %v", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("операция не завершилась после снятия блокировки")
			}
		})
	}
}
