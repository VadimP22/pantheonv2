package stockpile_resources

import (
	"database/sql"
	"errors"
	"testing"

	"backend/internal/testdb"
	model "backend/model/stockpile_resources"
)

// newRepo открывает тестовую БД и возвращает репозиторий ресурсов склада.
func newRepo(t *testing.T) (*StockpileResourcesRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db), db
}

// ptr возвращает указатель на значение — для полей-указателей входных структур.
func ptr[T any](v T) *T {
	return &v
}

// seedStockpile вставляет склад сырым SQL и возвращает его id.
func seedStockpile(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()

	res, err := db.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, 'overworld', 'minecraft:chest', 0, 0, 0, '')",
		name,
	)
	if err != nil {
		t.Fatalf("вставить склад %q: %v", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id склада %q: %v", name, err)
	}
	return id
}

// seedResource вставляет ресурс склада сырым SQL и возвращает его id.
func seedResource(t *testing.T, db *sql.DB, stockpileID int64, itemID string, count int64) int64 {
	t.Helper()

	res, err := db.Exec(
		"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
		stockpileID, itemID, count,
	)
	if err != nil {
		t.Fatalf("вставить ресурс %s склада %d: %v", itemID, stockpileID, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id ресурса %s: %v", itemID, err)
	}
	return id
}

func TestCreateFillsID(t *testing.T) {
	r, db := newRepo(t)
	stockpileID := seedStockpile(t, db, "склад")

	rec := model.StockpileResource{StockpileID: stockpileID, ItemID: "minecraft:stone", ItemCount: 7}
	if err := r.Create(&rec); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if rec.ID <= 0 {
		t.Fatalf("ID = %d, ожидается > 0", rec.ID)
	}

	got, err := r.GetByID(rec.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.StockpileID != stockpileID || got.ItemID != "minecraft:stone" || got.ItemCount != 7 {
		t.Fatalf("получено %+v", *got)
	}
}

func TestGetByID(t *testing.T) {
	r, db := newRepo(t)
	stockpileID := seedStockpile(t, db, "склад")
	id := seedResource(t, db, stockpileID, "minecraft:stone", 4)

	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ID != id || got.StockpileID != stockpileID || got.ItemID != "minecraft:stone" || got.ItemCount != 4 {
		t.Fatalf("получено %+v", *got)
	}

	if _, err := r.GetByID(999); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("err = %v, ожидается sql.ErrNoRows", err)
	}
}

func TestGetByStockpileAndItem(t *testing.T) {
	r, db := newRepo(t)
	stockpileID := seedStockpile(t, db, "склад")
	other := seedStockpile(t, db, "другой склад")
	seedResource(t, db, stockpileID, "minecraft:stone", 4)

	got, err := r.GetByStockpileAndItem(stockpileID, "minecraft:stone")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem: %v", err)
	}
	if got.ItemCount != 4 || got.StockpileID != stockpileID || got.ItemID != "minecraft:stone" {
		t.Fatalf("получено %+v", *got)
	}

	if _, err := r.GetByStockpileAndItem(stockpileID, "minecraft:dirt"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("другой предмет: err = %v, ожидается sql.ErrNoRows", err)
	}
	if _, err := r.GetByStockpileAndItem(other, "minecraft:stone"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("другой склад: err = %v, ожидается sql.ErrNoRows", err)
	}
}

func TestListByStockpile(t *testing.T) {
	r, db := newRepo(t)

	stockpileID := seedStockpile(t, db, "склад")
	other := seedStockpile(t, db, "другой склад")

	first := seedResource(t, db, stockpileID, "minecraft:stone", 4)
	second := seedResource(t, db, stockpileID, "minecraft:stick", 2)
	seedResource(t, db, other, "minecraft:dirt", 100)

	items, err := r.ListByStockpile(stockpileID)
	if err != nil {
		t.Fatalf("ListByStockpile: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, ожидается 2", len(items))
	}
	if items[0].ID != first || items[1].ID != second {
		t.Fatalf("порядок id = %d, %d, ожидается %d, %d", items[0].ID, items[1].ID, first, second)
	}

	t.Run("пустой склад", func(t *testing.T) {
		empty := seedStockpile(t, db, "пустой")

		items, err := r.ListByStockpile(empty)
		if err != nil {
			t.Fatalf("ListByStockpile: %v", err)
		}
		if items == nil {
			t.Fatal("ListByStockpile вернул nil вместо пустого слайса")
		}
		if len(items) != 0 {
			t.Fatalf("len(items) = %d, ожидается 0", len(items))
		}
	})
}

func TestUpdate(t *testing.T) {
	r, db := newRepo(t)
	stockpileID := seedStockpile(t, db, "склад")
	id := seedResource(t, db, stockpileID, "minecraft:stone", 5)

	t.Run("только не-nil поля", func(t *testing.T) {
		ok, err := r.Update(id, model.UpdateStockpileResourceInput{ItemCount: ptr(int64(9))})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if !ok {
			t.Fatal("Update вернул false")
		}

		got, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.ItemCount != 9 {
			t.Fatalf("ItemCount = %d, ожидается 9", got.ItemCount)
		}
		if got.StockpileID != stockpileID || got.ItemID != "minecraft:stone" {
			t.Fatalf("остальные поля изменились: %+v", *got)
		}
	})

	// Известное расхождение doc-vs-code: комментарий Update
	// (stockpile_resources.go:117-119) утверждает, что при идентичных значениях
	// возвращается false («SQLite RowsAffected = 0»). Фактически SQLite для
	// UPDATE ... WHERE id = ? сообщает об успехе (RowsAffected = 1) и когда
	// значения не изменились, поэтому здесь фиксируется фактическое поведение.
	t.Run("идентичные значения", func(t *testing.T) {
		before, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}

		ok, err := r.Update(id, model.UpdateStockpileResourceInput{ItemCount: ptr(before.ItemCount)})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if !ok {
			t.Fatal("Update вернул false при идентичном значении, ожидается true (SQLite RowsAffected = 1)")
		}

		after, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if after.ItemCount != before.ItemCount {
			t.Fatalf("ItemCount = %d, ожидается %d", after.ItemCount, before.ItemCount)
		}
	})

	t.Run("нет полей", func(t *testing.T) {
		ok, err := r.Update(id, model.UpdateStockpileResourceInput{})
		if !errors.Is(err, ErrNoUpdateFields) {
			t.Fatalf("err = %v, ожидается ErrNoUpdateFields", err)
		}
		if ok {
			t.Fatal("Update вернул true без полей")
		}
	})

	t.Run("отсутствующий id", func(t *testing.T) {
		ok, err := r.Update(999, model.UpdateStockpileResourceInput{ItemCount: ptr(int64(1))})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if ok {
			t.Fatal("Update вернул true для отсутствующего id")
		}
	})
}

func TestDelete(t *testing.T) {
	r, db := newRepo(t)
	stockpileID := seedStockpile(t, db, "склад")
	id := seedResource(t, db, stockpileID, "minecraft:stone", 5)

	if err := r.Delete(id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := r.GetByID(id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("после удаления: err = %v, ожидается sql.ErrNoRows", err)
	}

	if err := r.Delete(id); err != nil {
		t.Fatalf("повторный Delete: %v", err)
	}
}

func TestServiceLikeCycle(t *testing.T) {
	r, db := newRepo(t)
	stockpileID := seedStockpile(t, db, "склад")

	if _, err := r.GetByStockpileAndItem(stockpileID, "minecraft:stone"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("до создания: err = %v, ожидается sql.ErrNoRows", err)
	}

	created := model.StockpileResource{StockpileID: stockpileID, ItemID: "minecraft:stone", ItemCount: 3}
	if err := r.Create(&created); err != nil {
		t.Fatalf("Create: %v", err)
	}

	found, err := r.GetByStockpileAndItem(stockpileID, "minecraft:stone")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem: %v", err)
	}
	if found.ID != created.ID {
		t.Fatalf("ID = %d, ожидается %d", found.ID, created.ID)
	}

	total := found.ItemCount + 2
	ok, err := r.Update(found.ID, model.UpdateStockpileResourceInput{ItemCount: &total})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !ok {
		t.Fatal("Update вернул false")
	}

	after, err := r.GetByStockpileAndItem(stockpileID, "minecraft:stone")
	if err != nil {
		t.Fatalf("GetByStockpileAndItem после пополнения: %v", err)
	}
	if after.ItemCount != 5 {
		t.Fatalf("ItemCount = %d, ожидается 5", after.ItemCount)
	}

	if err := r.Delete(after.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	items, err := r.ListByStockpile(stockpileID)
	if err != nil {
		t.Fatalf("ListByStockpile: %v", err)
	}
	if items == nil {
		t.Fatal("ListByStockpile вернул nil вместо пустого слайса")
	}
	if len(items) != 0 {
		t.Fatalf("len(items) = %d, ожидается 0", len(items))
	}
}
