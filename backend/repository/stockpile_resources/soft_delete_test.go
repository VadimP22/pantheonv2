package stockpile_resources

import (
	"database/sql"
	"errors"
	"testing"
)

func TestSoftDeleteStockpileResourceAndRedeposit(t *testing.T) {
	r, db := newRepo(t)
	seedResourceItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db, "Склад")

	first, err := r.Deposit(sp, "minecraft:stick", 5)
	if err != nil {
		t.Fatalf("Deposit: %v", err)
	}
	if err := r.Withdraw(sp, "minecraft:stick", 5); err != nil {
		t.Fatalf("Withdraw: %v", err)
	}
	if _, err := r.GetByID(first.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetByID удалённого ресурса: %v, ожидается sql.ErrNoRows", err)
	}
	var deleted int
	var storedCount int64
	if err := db.QueryRow("SELECT deleted, item_count FROM stockpile_resources WHERE id = ?", first.ID).Scan(&deleted, &storedCount); err != nil {
		t.Fatalf("прочитать удалённый ресурс: %v", err)
	}
	if deleted != 1 || storedCount != 5 {
		t.Fatalf("deleted=%d item_count=%d, ожидается 1 и 5", deleted, storedCount)
	}
	second, err := r.Deposit(sp, "minecraft:stick", 2)
	if err != nil {
		t.Fatalf("повторный Deposit: %v", err)
	}
	if second.ID == first.ID || second.ItemCount != 2 {
		t.Fatalf("второй ресурс = %+v, ожидается новый id и count=2", second)
	}
	items, err := r.ListByStockpile(sp)
	if err != nil || len(items) != 1 || items[0].ID != second.ID || items[0].ItemCount != 2 {
		t.Fatalf("ListByStockpile = %+v (err=%v)", items, err)
	}
}

func TestSoftDeleteStockpileResourceDeletedStockpile(t *testing.T) {
	r, db := newRepo(t)
	seedResourceItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db, "Склад")
	if _, err := r.Deposit(sp, "minecraft:stick", 3); err != nil {
		t.Fatalf("Deposit: %v", err)
	}
	if _, err := db.Exec("UPDATE stockpiles SET deleted = 1 WHERE id = ?", sp); err != nil {
		t.Fatalf("мягко удалить склад: %v", err)
	}
	if _, err := r.Deposit(sp, "minecraft:stick", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Deposit в удалённый склад: %v, ожидается ErrNotFound", err)
	}
	if err := r.Withdraw(sp, "minecraft:stick", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Withdraw из удалённого склада: %v, ожидается ErrNotFound", err)
	}
}
