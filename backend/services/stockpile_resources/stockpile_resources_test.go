package stockpile_resources

import (
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	"backend/internal/testdb"
	regrepo "backend/repository/item_registry"
	resourcesrepo "backend/repository/stockpile_resources"
	stockpilesrepo "backend/repository/stockpiles"
)

func newEnv(t *testing.T) (*StockpileResourcesService, *resourcesrepo.StockpileResourcesRepository, *sql.DB) {
	t.Helper()
	db := testdb.New(t)
	reg := regrepo.New(db)
	spRepo := stockpilesrepo.New(db)
	resRepo := resourcesrepo.New(db)
	return New(resRepo, spRepo, reg), resRepo, db
}

func seedItem(t *testing.T, db *sql.DB, itemID, name string) {
	t.Helper()
	if _, err := db.Exec(
		"INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', ?, ?)",
		itemID, name,
	); err != nil {
		t.Fatalf("засеять предмет %q: %v", itemID, err)
	}
}

func seedStockpile(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	res, err := db.Exec(
		`INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at)
		 VALUES ('склад', 'minecraft:overworld', 'minecraft:chest', 0, 64, 0, ?)`,
		time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		t.Fatalf("засеять склад: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id склада: %v", err)
	}
	return id
}

func TestDepositCreatesThenIncrementsAndTouches(t *testing.T) {
	svc, resRepo, db := newEnv(t)
	seedItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db)

	const old = "2000-01-01T00:00:00Z"
	if _, err := db.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
		t.Fatalf("выставить старое updated_at: %v", err)
	}

	rec, err := svc.Deposit(sp, "minecraft:stick", 4)
	if err != nil {
		t.Fatalf("первый Deposit: %v", err)
	}
	if rec.ItemCount != 4 {
		t.Fatalf("ItemCount = %d, ожидается 4", rec.ItemCount)
	}

	rec, err = svc.Deposit(sp, "minecraft:stick", 6)
	if err != nil {
		t.Fatalf("второй Deposit: %v", err)
	}
	if rec.ItemCount != 10 {
		t.Fatalf("ItemCount = %d, ожидается 10", rec.ItemCount)
	}

	got, err := resRepo.GetByStockpileAndItem(sp, "minecraft:stick")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem: %v", err)
	}
	if got.ItemCount != 10 {
		t.Fatalf("в БД ItemCount = %d, ожидается 10", got.ItemCount)
	}

	var rows int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?", sp, "minecraft:stick",
	).Scan(&rows); err != nil {
		t.Fatalf("посчитать строки ресурса: %v", err)
	}
	if rows != 1 {
		t.Fatalf("строк ресурса = %d, ожидается 1", rows)
	}

	var updatedAt string
	if err := db.QueryRow("SELECT updated_at FROM stockpiles WHERE id = ?", sp).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at: %v", err)
	}
	if updatedAt == old {
		t.Fatal("updated_at не обновлён (Touch не сработал)")
	}
	parsed, err := time.Parse(time.RFC3339, updatedAt)
	if err != nil {
		t.Fatalf("updated_at = %q не RFC3339: %v", updatedAt, err)
	}
	oldTime, _ := time.Parse(time.RFC3339, old)
	if !parsed.After(oldTime) {
		t.Fatalf("updated_at = %v, ожидается позже %v", parsed, oldTime)
	}
}

func TestWithdrawToZeroSoftDeletesRow(t *testing.T) {
	svc, resRepo, db := newEnv(t)
	seedItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db)

	first, err := svc.Deposit(sp, "minecraft:stick", 4)
	if err != nil {
		t.Fatalf("Deposit: %v", err)
	}
	if err := svc.Withdraw(sp, "minecraft:stick", 4); err != nil {
		t.Fatalf("Withdraw: %v", err)
	}

	if _, err := resRepo.GetByStockpileAndItem(sp, "minecraft:stick"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("ожидалась sql.ErrNoRows (строка удалена), получено %v", err)
	}
	var deleted int
	var count int64
	if err := db.QueryRow("SELECT deleted, item_count FROM stockpile_resources WHERE id = ?", first.ID).Scan(&deleted, &count); err != nil {
		t.Fatalf("чтение удалённой строки: %v", err)
	}
	if deleted != 1 || count != 4 {
		t.Fatalf("deleted=%d item_count=%d, ожидается 1 и 4", deleted, count)
	}

	second, err := svc.Deposit(sp, "minecraft:stick", 2)
	if err != nil {
		t.Fatalf("повторный Deposit: %v", err)
	}
	if second.ID == first.ID || second.ItemCount != 2 {
		t.Fatalf("вторая строка = %+v, ожидается новый id и ItemCount=2", second)
	}
	var total, active int
	if err := db.QueryRow("SELECT COUNT(*), COALESCE(SUM(CASE WHEN deleted = 0 THEN 1 ELSE 0 END), 0) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?", sp, "minecraft:stick").Scan(&total, &active); err != nil {
		t.Fatalf("подсчёт строк ресурса: %v", err)
	}
	if total != 2 || active != 1 {
		t.Fatalf("total=%d active=%d, ожидается 2 и 1", total, active)
	}
}

func TestWithdrawPartial(t *testing.T) {
	svc, resRepo, db := newEnv(t)
	seedItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db)

	if _, err := svc.Deposit(sp, "minecraft:stick", 10); err != nil {
		t.Fatalf("Deposit: %v", err)
	}
	if err := svc.Withdraw(sp, "minecraft:stick", 4); err != nil {
		t.Fatalf("Withdraw: %v", err)
	}

	got, err := resRepo.GetByStockpileAndItem(sp, "minecraft:stick")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem: %v", err)
	}
	if got.ItemCount != 6 {
		t.Fatalf("ItemCount = %d, ожидается 6", got.ItemCount)
	}
}

func TestWithdrawInsufficient(t *testing.T) {
	svc, _, db := newEnv(t)
	seedItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db)

	if _, err := svc.Deposit(sp, "minecraft:stick", 3); err != nil {
		t.Fatalf("Deposit: %v", err)
	}
	if err := svc.Withdraw(sp, "minecraft:stick", 5); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("ожидалась ErrInsufficient, получено %v", err)
	}
}

func TestValidation(t *testing.T) {
	svc, _, _ := newEnv(t)

	tests := []struct {
		name string
		call func() error
		want error
	}{
		{name: "Deposit: склад <= 0", call: func() error { _, err := svc.Deposit(0, "minecraft:stick", 1); return err }, want: ErrInvalidInput},
		{name: "Deposit: пустой item", call: func() error { _, err := svc.Deposit(1, "   ", 1); return err }, want: ErrInvalidInput},
		{name: "Deposit: count < 1", call: func() error { _, err := svc.Deposit(1, "minecraft:stick", 0); return err }, want: ErrInvalidInput},
		{name: "Deposit: count > max", call: func() error { _, err := svc.Deposit(1, "minecraft:stick", 1_000_000_001); return err }, want: ErrInvalidInput},
		{name: "Deposit: неизвестный склад", call: func() error { _, err := svc.Deposit(999, "minecraft:stick", 1); return err }, want: ErrNotFound},
		{name: "Withdraw: склад <= 0", call: func() error { return svc.Withdraw(0, "minecraft:stick", 1) }, want: ErrInvalidInput},
		{name: "Withdraw: пустой item", call: func() error { return svc.Withdraw(1, "   ", 1) }, want: ErrInvalidInput},
		{name: "Withdraw: count < 1", call: func() error { return svc.Withdraw(1, "minecraft:stick", 0) }, want: ErrInvalidInput},
		{name: "Withdraw: count > max", call: func() error { return svc.Withdraw(1, "minecraft:stick", 1_000_000_001) }, want: ErrInvalidInput},
		{name: "Withdraw: неизвестный склад", call: func() error { return svc.Withdraw(999, "minecraft:stick", 1) }, want: ErrNotFound},
		{name: "список по складу: склад <= 0", call: func() error { _, err := svc.ListByStockpile(0, ""); return err }, want: ErrInvalidInput},
		{name: "список по складу: отрицательный склад", call: func() error { _, err := svc.ListByStockpile(-1, ""); return err }, want: ErrInvalidInput},
		{name: "список по складу: неизвестный склад", call: func() error { _, err := svc.ListByStockpile(999, ""); return err }, want: ErrNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !errors.Is(err, tc.want) {
				t.Fatalf("ожидалась %v, получено %v", tc.want, err)
			}
		})
	}
}

func TestDepositUnknownItemInvalidInput(t *testing.T) {
	svc, _, db := newEnv(t)
	sp := seedStockpile(t, db)

	if _, err := svc.Deposit(sp, "minecraft:unknown", 1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Deposit неизвестного item: ожидалась ErrInvalidInput, получено %v", err)
	}
}

func TestWithdrawUnknownItemNotFound(t *testing.T) {
	svc, _, db := newEnv(t)
	sp := seedStockpile(t, db)

	if err := svc.Withdraw(sp, "minecraft:unknown", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Withdraw неизвестного item: ожидалась ErrNotFound, получено %v", err)
	}
}

func TestListByStockpileOrdering(t *testing.T) {
	svc, _, db := newEnv(t)
	sp := seedStockpile(t, db)

	for _, row := range []struct {
		item  string
		count int64
	}{
		{"a", 5},
		{"b", 5},
		{"c", 9},
		{"d", 5},
	} {
		if _, err := db.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			sp, row.item, row.count,
		); err != nil {
			t.Fatalf("вставить ресурс: %v", err)
		}
	}

	items, err := svc.ListByStockpile(sp, "")
	if err != nil {
		t.Fatalf("ListByStockpile: %v", err)
	}

	want := []struct {
		item  string
		count int64
	}{
		{"c", 9},
		{"a", 5},
		{"b", 5},
		{"d", 5},
	}
	if len(items) != len(want) {
		t.Fatalf("получено %d записей, ожидается %d: %+v", len(items), len(want), items)
	}
	for i, w := range want {
		if items[i].ItemID != w.item || items[i].ItemCount != w.count {
			t.Fatalf("позиция %d = (%s,%d), ожидается (%s,%d)", i, items[i].ItemID, items[i].ItemCount, w.item, w.count)
		}
	}

	emptySP := seedStockpile(t, db)
	empty, err := svc.ListByStockpile(emptySP, "")
	if err != nil {
		t.Fatalf("ListByStockpile пустого склада: %v", err)
	}
	if empty == nil {
		t.Fatal("ListByStockpile вернул nil, ожидался пустой не-nil слайс")
	}
	if len(empty) != 0 {
		t.Fatalf("пустой склад вернул %d записей", len(empty))
	}
}

func TestListByStockpileQuery(t *testing.T) {
	svc, _, db := newEnv(t)
	seedItem(t, db, "minecraft:stick", "Палка")
	seedItem(t, db, "minecraft:stone", "Камень")
	sp := seedStockpile(t, db)

	for _, row := range []struct {
		item  string
		count int64
	}{
		{"minecraft:stick", 3},
		{"minecraft:stone", 2},
		{"minecraft:dirt", 1},
	} {
		if _, err := db.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			sp, row.item, row.count,
		); err != nil {
			t.Fatalf("вставить ресурс: %v", err)
		}
	}

	t.Run("по item_id", func(t *testing.T) {
		items, err := svc.ListByStockpile(sp, "minecraft:stone")
		if err != nil {
			t.Fatalf("ListByStockpile: %v", err)
		}
		if len(items) != 1 || items[0].ItemID != "minecraft:stone" {
			t.Fatalf("получено %+v, ожидается только minecraft:stone", items)
		}
	})

	t.Run("по локализованному имени, регистронезависимо", func(t *testing.T) {
		items, err := svc.ListByStockpile(sp, "ПАЛКА")
		if err != nil {
			t.Fatalf("ListByStockpile: %v", err)
		}
		if len(items) != 1 || items[0].ItemID != "minecraft:stick" {
			t.Fatalf("получено %+v, ожидается только minecraft:stick", items)
		}
	})

	t.Run("пробелы — без фильтра", func(t *testing.T) {
		items, err := svc.ListByStockpile(sp, "   ")
		if err != nil {
			t.Fatalf("ListByStockpile: %v", err)
		}
		if len(items) != 3 {
			t.Fatalf("получено %d записей, ожидается 3", len(items))
		}
	})

	t.Run("нет совпадений", func(t *testing.T) {
		items, err := svc.ListByStockpile(sp, "нет-такого")
		if err != nil {
			t.Fatalf("ListByStockpile: %v", err)
		}
		if items == nil {
			t.Fatal("результат nil, ожидался пустой не-nil слайс")
		}
		if len(items) != 0 {
			t.Fatalf("получено %+v, ожидается пустой", items)
		}
	})
}

func TestDepositConcurrent(t *testing.T) {
	const goroutines = 20
	const per = 5

	svc, resRepo, db := newEnv(t)
	seedItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db)

	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.Deposit(sp, "minecraft:stick", per); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("Deposit в горутине: %v", err)
	}

	rec, err := resRepo.GetByStockpileAndItem(sp, "minecraft:stick")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem: %v", err)
	}
	if want := int64(goroutines * per); rec.ItemCount != want {
		t.Fatalf("ItemCount = %d, ожидается %d", rec.ItemCount, want)
	}
}
