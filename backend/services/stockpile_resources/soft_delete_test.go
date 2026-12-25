package stockpile_resources

import (
	"errors"
	"testing"
)

func TestSoftDeleteStockpileResourcesService(t *testing.T) {
	svc, _, db := newEnv(t)
	seedItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db)

	if _, err := svc.Deposit(sp, "minecraft:stick", 4); err != nil {
		t.Fatalf("Deposit: %v", err)
	}
	if err := svc.Withdraw(sp, "minecraft:stick", 4); err != nil {
		t.Fatalf("Withdraw: %v", err)
	}
	redeposited, err := svc.Deposit(sp, "minecraft:stick", 3)
	if err != nil {
		t.Fatalf("повторный Deposit: %v", err)
	}
	if redeposited.ItemCount != 3 {
		t.Fatalf("ItemCount = %d, ожидается 3", redeposited.ItemCount)
	}
	items, err := svc.ListByStockpile(sp, "")
	if err != nil || len(items) != 1 || items[0].ItemCount != 3 {
		t.Fatalf("ListByStockpile = %+v (err=%v)", items, err)
	}
	if _, err := db.Exec("UPDATE stockpiles SET deleted = 1 WHERE id = ?", sp); err != nil {
		t.Fatalf("мягко удалить склад: %v", err)
	}
	if _, err := svc.ListByStockpile(sp, ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ListByStockpile удалённого склада: %v, ожидается ErrNotFound", err)
	}
	if _, err := svc.Deposit(sp, "minecraft:stick", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Deposit в удалённый склад: %v, ожидается ErrNotFound", err)
	}
	if err := svc.Withdraw(sp, "minecraft:stick", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Withdraw из удалённого склада: %v, ожидается ErrNotFound", err)
	}
}
