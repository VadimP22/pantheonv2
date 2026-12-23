package stockpile_resources

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	model "backend/model/stockpile_resources"
	regrepo "backend/repository/item_registry"
	repo "backend/repository/stockpile_resources"
)

func TestUniqueConflictTranslatesToServiceConflict(t *testing.T) {
	_, resRepo, db := newEnv(t)
	sp := seedStockpile(t, db)

	first := model.StockpileResource{StockpileID: sp, ItemID: "minecraft:stone", ItemCount: 2}
	if err := resRepo.Create(&first); err != nil {
		t.Fatalf("первый Create: %v", err)
	}
	dup := model.StockpileResource{StockpileID: sp, ItemID: "minecraft:stone", ItemCount: 1}
	err := resRepo.Create(&dup)
	if !errors.Is(err, repo.ErrConflict) {
		t.Fatalf("дублирующий Create: ожидалась repo.ErrConflict, получено %v", err)
	}

	mapped := mapRepoError(err)
	if !errors.Is(mapped, ErrConflict) {
		t.Fatalf("mapRepoError: ожидалась ErrConflict, получено %v", mapped)
	}
	if !errors.Is(mapRepoError(repo.ErrConflict), ErrConflict) {
		t.Fatal("mapRepoError(repo.ErrConflict) не даёт ErrConflict")
	}
	other := errors.New("boom")
	if got := mapRepoError(other); !errors.Is(got, other) || errors.Is(got, ErrConflict) {
		t.Fatalf("обычная ошибка изменилась: %v", got)
	}
}

func TestMapRepoErrorMapping(t *testing.T) {
	cases := []struct {
		name string
		in   error
		want error
	}{
		{"conflict", repo.ErrConflict, ErrConflict},
		{"wrapped conflict", fmt.Errorf("wrap: %w", repo.ErrConflict), ErrConflict},
		{"registry conflict", regrepo.ErrConflict, ErrConflict},
		{"not found", repo.ErrNotFound, ErrNotFound},
		{"invalid input", repo.ErrInvalidInput, ErrInvalidInput},
		{"insufficient", repo.ErrInsufficient, ErrInsufficient},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mapped := mapRepoError(tc.in)
			if !errors.Is(mapped, tc.want) {
				t.Fatalf("mapRepoError(%v) = %v, ожидается %v", tc.in, mapped, tc.want)
			}
			if tc.want != ErrConflict && errors.Is(mapped, ErrConflict) {
				t.Fatalf("mapRepoError(%v) не должен давать ErrConflict", tc.in)
			}
		})
	}
}

func TestResourcesBusyExhaustionReturnsConflict(t *testing.T) {
	path, admin := openConcurrentResourcesDB(t)
	seedItem(t, admin, "minecraft:stick", "Палка")
	sp := seedStockpile(t, admin)
	if _, err := admin.Exec(
		"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
		sp, "minecraft:stick", 10,
	); err != nil {
		t.Fatalf("засеять ресурс: %v", err)
	}

	svcDB := openConcurrentResourcesHandleTimeout(t, path, 0)
	svcDB.SetMaxOpenConns(16)
	svc := newConcurrentResourceService(svcDB)
	lockDB := openConcurrentResourcesHandleTimeout(t, path, 0)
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

	type result struct {
		name string
		err  error
	}
	results := make(chan result, 3)
	start := make(chan struct{})
	var wg sync.WaitGroup
	run := func(name string, call func() error) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results <- result{name: name, err: call()}
		}()
	}
	run("ListByStockpile", func() error {
		_, err := svc.ListByStockpile(sp, "")
		return err
	})
	run("Deposit", func() error {
		_, err := svc.Deposit(sp, "minecraft:stick", 5)
		return err
	})
	run("Withdraw", func() error {
		return svc.Withdraw(sp, "minecraft:stick", 2)
	})
	close(start)
	wg.Wait()
	close(results)

	if _, err := lockConn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("снять блокировку: %v", err)
	}
	released = true

	for res := range results {
		if !errors.Is(res.err, ErrConflict) {
			t.Errorf("%s: err = %v, ожидается ErrConflict", res.name, res.err)
		}
	}

	var count int64
	if err := admin.QueryRow(
		"SELECT item_count FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?",
		sp, "minecraft:stick",
	).Scan(&count); err != nil {
		t.Fatalf("прочитать ресурс: %v", err)
	}
	if count != 10 {
		t.Fatalf("item_count = %d, ожидается 10", count)
	}

	rec, err := svc.Deposit(sp, "minecraft:stick", 5)
	if err != nil {
		t.Fatalf("Deposit после снятия блокировки: %v", err)
	}
	if rec.ItemCount != 15 {
		t.Fatalf("ItemCount = %d, ожидается 15", rec.ItemCount)
	}
}
