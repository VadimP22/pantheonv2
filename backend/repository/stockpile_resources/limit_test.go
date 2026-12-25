package stockpile_resources

import (
	"errors"
	"math"
	"testing"

	model "backend/model/stockpile_resources"
)

func TestDepositWithdrawCountBounds(t *testing.T) {
	r, db := newRepo(t)
	seedResourceItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db, "склад")

	for _, count := range []int64{0, -1, model.MaxResourceCount + 1} {
		if _, err := r.Deposit(sp, "minecraft:stick", count); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("Deposit count=%d: ожидалась ErrInvalidInput, получено %v", count, err)
		}
		if err := r.Withdraw(sp, "minecraft:stick", count); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("Withdraw count=%d: ожидалась ErrInvalidInput, получено %v", count, err)
		}
	}

	if _, err := r.Deposit(sp, "minecraft:stick", 10); err != nil {
		t.Fatalf("подготовить Deposit: %v", err)
	}
	if err := r.Withdraw(sp, "minecraft:stick", model.MaxResourceCount+1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Withdraw сверх предела: ожидалась ErrInvalidInput, получено %v", err)
	}
	got, err := r.GetByStockpileAndItem(sp, "minecraft:stick")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem: %v", err)
	}
	if got.ItemCount != 10 {
		t.Fatalf("ItemCount = %d, ожидается 10", got.ItemCount)
	}
}

func TestRepositoryCreateAndUpdateValidation(t *testing.T) {
	r, db := newRepo(t)
	seedResourceItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db, "склад")

	cases := []struct {
		name string
		rec  model.StockpileResource
	}{
		{"нулевой склад", model.StockpileResource{StockpileID: 0, ItemID: "minecraft:stick", ItemCount: 1}},
		{"пустой item", model.StockpileResource{StockpileID: sp, ItemID: "   ", ItemCount: 1}},
		{"нулевое количество", model.StockpileResource{StockpileID: sp, ItemID: "minecraft:stick", ItemCount: 0}},
		{"количество больше предела", model.StockpileResource{StockpileID: sp, ItemID: "minecraft:stick", ItemCount: model.MaxResourceCount + 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := tc.rec
			if err := r.Create(&rec); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}

	rec := model.StockpileResource{StockpileID: sp, ItemID: "minecraft:stick", ItemCount: 5}
	if err := r.Create(&rec); err != nil {
		t.Fatalf("Create: %v", err)
	}
	for _, count := range []int64{0, -1, model.MaxResourceCount + 1} {
		ok, err := r.Update(rec.ID, model.UpdateStockpileResourceInput{ItemCount: ptr(count)})
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("Update count=%d: ожидалась ErrInvalidInput, получено %v", count, err)
		}
		if ok {
			t.Fatalf("Update count=%d вернул true", count)
		}
	}
	ok, err := r.Update(rec.ID, model.UpdateStockpileResourceInput{ItemCount: ptr(model.MaxResourceCount)})
	if err != nil || !ok {
		t.Fatalf("Update валидным количеством: ok=%v err=%v", ok, err)
	}
}

func TestDepositRejectsAccumulationOverLimit(t *testing.T) {
	r, db := newRepo(t)
	seedResourceItem(t, db, "minecraft:stick", "Палка")
	seedResourceItem(t, db, "minecraft:stone", "Камень")
	sp := seedStockpile(t, db, "склад")

	rec, err := r.Deposit(sp, "minecraft:stick", model.MaxResourceCount-1)
	if err != nil {
		t.Fatalf("Deposit max-1: %v", err)
	}
	if rec.ItemCount != model.MaxResourceCount-1 {
		t.Fatalf("ItemCount = %d, ожидается %d", rec.ItemCount, model.MaxResourceCount-1)
	}
	rec, err = r.Deposit(sp, "minecraft:stick", 1)
	if err != nil {
		t.Fatalf("Deposit до предела: %v", err)
	}
	if rec.ItemCount != model.MaxResourceCount {
		t.Fatalf("ItemCount = %d, ожидается %d", rec.ItemCount, model.MaxResourceCount)
	}
	if _, err := r.Deposit(sp, "minecraft:stick", 1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Deposit сверх предела: ожидалась ErrInvalidInput, получено %v", err)
	}
	got, err := r.GetByStockpileAndItem(sp, "minecraft:stick")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem: %v", err)
	}
	if got.ItemCount != model.MaxResourceCount {
		t.Fatalf("ItemCount = %d, ожидается %d", got.ItemCount, model.MaxResourceCount)
	}

	created := model.StockpileResource{StockpileID: sp, ItemID: "minecraft:stone", ItemCount: model.MaxResourceCount}
	if err := r.Create(&created); err != nil {
		t.Fatalf("Create max: %v", err)
	}
	if _, err := r.Deposit(sp, "minecraft:stone", 1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Deposit к max: ожидалась ErrInvalidInput, получено %v", err)
	}
}

func TestDepositRejectsStoredCountAtLimit(t *testing.T) {
	r, db := newRepo(t)
	seedResourceItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db, "склад")
	seedResource(t, db, sp, "minecraft:stick", model.MaxResourceCount)

	if _, err := r.Deposit(sp, "minecraft:stick", 1); !errors.Is(err, ErrInvalidInput) {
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
}

func TestCheckRejectsCorruptStoredCount(t *testing.T) {
	_, db := newRepo(t)
	sp := seedStockpile(t, db, "склад")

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
