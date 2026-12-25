package stockpiles

import (
	"errors"
	"testing"

	model "backend/model/stockpiles"
)

func TestSoftDeleteStockpileService(t *testing.T) {
	svc := newService(t)
	created, err := svc.Create(model.Stockpile{
		Name:      "Склад",
		Dimension: "overworld",
		IconName:  "minecraft:chest",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := svc.Delete(created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.GetByID(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetByID удалённого: %v, ожидается ErrNotFound", err)
	}
	if err := svc.Delete(created.ID); err != nil {
		t.Fatalf("повторный Delete: %v", err)
	}
	if err := svc.Delete(999); err != nil {
		t.Fatalf("Delete отсутствующего: %v", err)
	}
	items, err := svc.List()
	if err != nil || len(items) != 0 {
		t.Fatalf("List = %+v (err=%v), ожидается пусто", items, err)
	}
	if n, err := svc.Count(); err != nil || n != 0 {
		t.Fatalf("Count = %d (err=%v), ожидается 0", n, err)
	}
	if found, err := svc.Search("Склад"); err != nil || len(found) != 0 {
		t.Fatalf("Search = %+v (err=%v), ожидается пусто", found, err)
	}
	if _, err := svc.Update(created.ID, model.UpdateStockpileInput{Name: ptr("Новое")}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Update удалённого: %v, ожидается ErrNotFound", err)
	}
}
