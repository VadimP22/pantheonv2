package stockpile_resources

import (
	"context"
	"errors"
	"math"
	"sync"
	"testing"

	"backend/internal/testdb"
	model "backend/model/stockpile_resources"
	regrepo "backend/repository/item_registry"
	resourcesrepo "backend/repository/stockpile_resources"
	stockpilesrepo "backend/repository/stockpiles"
)

func TestDepositLimitAndAccumulation(t *testing.T) {
	svc, resRepo, db := newEnv(t)
	seedItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db)

	if _, err := svc.Deposit(sp, "minecraft:stick", model.MaxResourceCount+1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Deposit max+1: ожидалась ErrInvalidInput, получено %v", err)
	}
	if err := svc.Withdraw(sp, "minecraft:stick", model.MaxResourceCount+1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Withdraw max+1: ожидалась ErrInvalidInput, получено %v", err)
	}

	rec, err := svc.Deposit(sp, "minecraft:stick", model.MaxResourceCount-1)
	if err != nil {
		t.Fatalf("Deposit max-1: %v", err)
	}
	if rec.ItemCount != model.MaxResourceCount-1 {
		t.Fatalf("ItemCount = %d, ожидается %d", rec.ItemCount, model.MaxResourceCount-1)
	}
	rec, err = svc.Deposit(sp, "minecraft:stick", 1)
	if err != nil {
		t.Fatalf("Deposit до предела: %v", err)
	}
	if rec.ItemCount != model.MaxResourceCount {
		t.Fatalf("ItemCount = %d, ожидается %d", rec.ItemCount, model.MaxResourceCount)
	}
	if _, err := svc.Deposit(sp, "minecraft:stick", 1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Deposit сверх предела: ожидалась ErrInvalidInput, получено %v", err)
	}
	got, err := resRepo.GetByStockpileAndItem(sp, "minecraft:stick")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem: %v", err)
	}
	if got.ItemCount != model.MaxResourceCount {
		t.Fatalf("ItemCount = %d, ожидается %d", got.ItemCount, model.MaxResourceCount)
	}
}

func TestDepositRejectsStoredCountAtLimit(t *testing.T) {
	svc, resRepo, db := newEnv(t)
	seedItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db)
	if _, err := db.Exec(
		"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
		sp, "minecraft:stick", model.MaxResourceCount,
	); err != nil {
		t.Fatalf("засеять ресурс на пределе: %v", err)
	}
	if _, err := svc.Deposit(sp, "minecraft:stick", 1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Deposit к пределу: ожидалась ErrInvalidInput, получено %v", err)
	}
	var stored int64
	var kind string
	if err := db.QueryRow(
		"SELECT item_count, typeof(item_count) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?",
		sp, "minecraft:stick",
	).Scan(&stored, &kind); err != nil {
		t.Fatalf("прочитать ресурс: %v", err)
	}
	if stored != model.MaxResourceCount || kind != "integer" {
		t.Fatalf("stored=%d kind=%q, ожидается %d integer", stored, kind, model.MaxResourceCount)
	}
	got, err := resRepo.GetByStockpileAndItem(sp, "minecraft:stick")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem: %v", err)
	}
	if got.ItemCount != model.MaxResourceCount {
		t.Fatalf("ItemCount = %d, ожидается %d", got.ItemCount, model.MaxResourceCount)
	}
}

func TestCheckRejectsCorruptStoredCount(t *testing.T) {
	_, _, db := newEnv(t)
	sp := seedStockpile(t, db)
	invalid := []struct {
		item  string
		count int64
	}{
		{"minecraft:negative", -1},
		{"minecraft:over", model.MaxResourceCount + 1},
		{"minecraft:maxint64", math.MaxInt64},
	}
	for _, tc := range invalid {
		if _, err := db.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			sp, tc.item, tc.count,
		); err == nil {
			t.Fatalf("вставка %s=%d должна отклоняться CHECK", tc.item, tc.count)
		}
	}
	boundaries := []struct {
		item  string
		count int64
	}{
		{"minecraft:zero", 0},
		{"minecraft:max", model.MaxResourceCount},
	}
	for _, tc := range boundaries {
		if _, err := db.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			sp, tc.item, tc.count,
		); err != nil {
			t.Fatalf("вставка %s=%d должна проходить: %v", tc.item, tc.count, err)
		}
	}
}

func TestConcurrentDepositRespectsLimitFileDB(t *testing.T) {
	path, admin := openConcurrentResourcesDB(t)
	seedItem(t, admin, "minecraft:stick", "Палка")
	sp := seedStockpile(t, admin)

	const handles = 3
	const amount = int64(400_000_000)
	svcs := make([]*StockpileResourcesService, handles)
	for i := 0; i < handles; i++ {
		svcs[i] = newConcurrentResourceService(openConcurrentResourcesHandle(t, path))
	}

	results := make(chan error, handles)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < handles; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, err := svcs[i].Deposit(sp, "minecraft:stick", amount)
			results <- err
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)

	successes := 0
	invalids := 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrInvalidInput):
			invalids++
		default:
			t.Errorf("неожиданная ошибка Deposit: %v", err)
		}
	}
	if successes != 2 || invalids != 1 {
		t.Fatalf("successes=%d invalids=%d, ожидается 2 и 1", successes, invalids)
	}

	rec, err := resourcesrepo.New(admin).GetByStockpileAndItem(sp, "minecraft:stick")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem: %v", err)
	}
	if want := int64(successes) * amount; rec.ItemCount != want {
		t.Fatalf("ItemCount = %d, ожидается %d", rec.ItemCount, want)
	}
	if rec.ItemCount > model.MaxResourceCount {
		t.Fatalf("ItemCount = %d больше предела %d", rec.ItemCount, model.MaxResourceCount)
	}
}

func TestConcurrentWithdrawInsufficientRaceFileDB(t *testing.T) {
	path, admin := openConcurrentResourcesDB(t)
	seedItem(t, admin, "minecraft:stick", "Палка")
	sp := seedStockpile(t, admin)

	const handles = 4
	svcs := make([]*StockpileResourcesService, handles)
	for i := 0; i < handles; i++ {
		svcs[i] = newConcurrentResourceService(openConcurrentResourcesHandle(t, path))
	}
	if _, err := svcs[0].Deposit(sp, "minecraft:stick", 10); err != nil {
		t.Fatalf("подготовить Deposit: %v", err)
	}

	const withdrawers = 10
	const amount = int64(3)
	results := make(chan error, withdrawers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < withdrawers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results <- svcs[i%handles].Withdraw(sp, "minecraft:stick", amount)
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)

	successes := 0
	insufficient := 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrInsufficient):
			insufficient++
		default:
			t.Errorf("неожиданная ошибка Withdraw: %v", err)
		}
	}
	if successes != 3 || insufficient != 7 {
		t.Fatalf("successes=%d insufficient=%d, ожидается 3 и 7", successes, insufficient)
	}

	rec, err := resourcesrepo.New(admin).GetByStockpileAndItem(sp, "minecraft:stick")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem: %v", err)
	}
	if rec.ItemCount != 1 {
		t.Fatalf("ItemCount = %d, ожидается 1", rec.ItemCount)
	}
}

func TestRegistryFailureMapsToConflict(t *testing.T) {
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

	if _, err := svc.Deposit(sp, "minecraft:stick", 1); !errors.Is(err, ErrConflict) {
		t.Fatalf("Deposit при занятом реестре: err = %v, ожидается ErrConflict", err)
	}
	if _, err := svc.ListByStockpile(sp, "палка"); !errors.Is(err, ErrConflict) {
		t.Fatalf("ListByStockpile при занятом реестре: err = %v, ожидается ErrConflict", err)
	}

	if _, err := lockConn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("снять блокировку: %v", err)
	}
	released = true

	if _, err := svc.Deposit(sp, "minecraft:stick", 1); err != nil {
		t.Fatalf("Deposit после снятия блокировки: %v", err)
	}
	items, err := svc.ListByStockpile(sp, "палка")
	if err != nil {
		t.Fatalf("ListByStockpile после снятия блокировки: %v", err)
	}
	if len(items) != 1 || items[0].ItemID != "minecraft:stick" {
		t.Fatalf("items = %+v, ожидается minecraft:stick", items)
	}
}
