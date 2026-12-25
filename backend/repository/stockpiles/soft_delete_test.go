package stockpiles

import (
	"database/sql"
	"errors"
	"testing"

	model "backend/model/stockpiles"
)

func TestSoftDeleteStockpileRepository(t *testing.T) {
	r, db := newRepo(t)
	sp := seedStockpile(t, db, "Склад")
	res := seedResource(t, db, sp, "minecraft:stick", 5)
	resTask := seedTaskWithStockpile(t, db, sp, 1, 0)

	if _, err := r.UpdateReturning(sp, model.UpdateStockpileInput{Name: ptr("Новое имя")}); err != nil {
		t.Fatalf("UpdateReturning активного склада: %v", err)
	}
	if err := r.Delete(sp); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := r.GetByID(sp); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetByID удалённого склада: %v, ожидается sql.ErrNoRows", err)
	}
	if err := r.Delete(sp); err != nil {
		t.Fatalf("повторный Delete: %v", err)
	}
	if err := r.Delete(999); err != nil {
		t.Fatalf("Delete отсутствующего: %v", err)
	}
	if _, err := r.UpdateReturning(sp, model.UpdateStockpileInput{Name: ptr("x")}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("UpdateReturning удалённого: %v, ожидается ErrNotFound", err)
	}
	items, err := r.List()
	if err != nil || len(items) != 0 {
		t.Fatalf("List = %+v (err=%v), ожидается пусто", items, err)
	}
	if n, err := r.Count(); err != nil || n != 0 {
		t.Fatalf("Count = %d (err=%v), ожидается 0", n, err)
	}
	page, total, err := r.ListPagedWithTotal(10, 0)
	if err != nil || len(page) != 0 || total != 0 {
		t.Fatalf("ListPagedWithTotal = %+v total=%d err=%v, ожидается пусто", page, total, err)
	}
	if found, err := r.Search("Склад"); err != nil || len(found) != 0 {
		t.Fatalf("Search = %+v (err=%v), ожидается пусто", found, err)
	}

	var spDeleted, resDeleted, activeRes int
	var taskStockpile sql.NullInt64
	if err := db.QueryRow("SELECT deleted FROM stockpiles WHERE id = ?", sp).Scan(&spDeleted); err != nil {
		t.Fatalf("прочитать склад: %v", err)
	}
	if err := db.QueryRow("SELECT deleted FROM stockpile_resources WHERE id = ?", res).Scan(&resDeleted); err != nil {
		t.Fatalf("прочитать ресурс: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ? AND deleted = 0", sp).Scan(&activeRes); err != nil {
		t.Fatalf("посчитать активные ресурсы: %v", err)
	}
	if err := db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", resTask).Scan(&taskStockpile); err != nil {
		t.Fatalf("прочитать задачу: %v", err)
	}
	if spDeleted != 1 || resDeleted != 1 || activeRes != 0 || taskStockpile.Valid {
		t.Fatalf("spDeleted=%d resDeleted=%d activeRes=%d taskStockpile=%v", spDeleted, resDeleted, activeRes, taskStockpile)
	}
}

func TestSoftDeleteStockpileAggregatesIgnoreDeletedResources(t *testing.T) {
	r, db := newRepo(t)
	sp := seedStockpile(t, db, "Склад")
	seedResource(t, db, sp, "minecraft:stick", 4)
	if _, err := db.Exec("INSERT INTO stockpile_resources (stockpile_id, item_id, item_count, deleted) VALUES (?, 'minecraft:stone', 7, 1)", sp); err != nil {
		t.Fatalf("вставить удалённый ресурс: %v", err)
	}

	got, err := r.GetByID(sp)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ItemCount != 4 || got.ItemTypeCount != 1 {
		t.Fatalf("агрегаты = %d/%d, ожидается 4/1", got.ItemCount, got.ItemTypeCount)
	}
}
