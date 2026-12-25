package stockpiles

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"backend/internal/testdb"
	model "backend/model/stockpiles"
)

const oldUpdatedAt = "2000-01-01T00:00:00Z"

func newRepo(t *testing.T) (*StockpilesRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db), db
}

func ptr[T any](v T) *T {
	return &v
}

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

func setOldUpdatedAt(t *testing.T, db *sql.DB, id int64) {
	t.Helper()

	if _, err := db.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", oldUpdatedAt, id); err != nil {
		t.Fatalf("перезаписать updated_at склада %d: %v", id, err)
	}
}

func TestCreateFillsIDAndUpdatedAt(t *testing.T) {
	r, _ := newRepo(t)

	s := model.Stockpile{
		Name:      "склад",
		Dimension: "overworld",
		IconName:  "minecraft:chest",
		X:         1.5,
		Y:         2,
		Z:         -3,
	}
	if err := r.Create(&s); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if s.ID <= 0 {
		t.Fatalf("ID = %d, ожидается > 0", s.ID)
	}
	if s.UpdatedAt.IsZero() {
		t.Fatal("UpdatedAt не заполнен")
	}

	got, err := r.GetByID(s.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "склад" || got.Dimension != "overworld" || got.IconName != "minecraft:chest" {
		t.Fatalf("получено %+v", *got)
	}
	if got.X != 1.5 || got.Y != 2 || got.Z != -3 {
		t.Fatalf("координаты = %v, %v, %v", got.X, got.Y, got.Z)
	}
	if !got.UpdatedAt.Equal(s.UpdatedAt.Truncate(time.Second)) {
		t.Fatalf("updated_at = %v, ожидается %v", got.UpdatedAt, s.UpdatedAt.Truncate(time.Second))
	}
}

func TestGetByID(t *testing.T) {
	r, db := newRepo(t)
	id := seedStockpile(t, db, "склад")

	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ID != id || got.Name != "склад" || got.Dimension != "overworld" {
		t.Fatalf("получено %+v", *got)
	}
	if got.ItemCount != 0 || got.ItemTypeCount != 0 {
		t.Fatalf("агрегаты = %d/%d, ожидается 0/0", got.ItemCount, got.ItemTypeCount)
	}

	if _, err := r.GetByID(999); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("err = %v, ожидается sql.ErrNoRows", err)
	}
}

func TestGetByIDAggregates(t *testing.T) {
	r, db := newRepo(t)

	id := seedStockpile(t, db, "склад")
	other := seedStockpile(t, db, "другой склад")

	seedResource(t, db, id, "minecraft:stone", 5)
	seedResource(t, db, id, "minecraft:stick", 3)
	seedResource(t, db, id, "minecraft:dirt", 2)
	seedResource(t, db, other, "minecraft:torch", 100)

	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ItemCount != 10 {
		t.Fatalf("ItemCount = %d, ожидается 10", got.ItemCount)
	}
	if got.ItemTypeCount != 3 {
		t.Fatalf("ItemTypeCount = %d, ожидается 3", got.ItemTypeCount)
	}

	t.Run("без ресурсов", func(t *testing.T) {
		empty := seedStockpile(t, db, "пустой")

		got, err := r.GetByID(empty)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.ItemCount != 0 || got.ItemTypeCount != 0 {
			t.Fatalf("агрегаты = %d/%d, ожидается 0/0", got.ItemCount, got.ItemTypeCount)
		}
	})
}

func TestList(t *testing.T) {
	r, db := newRepo(t)

	t.Run("пустая таблица", func(t *testing.T) {
		items, err := r.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if items == nil {
			t.Fatal("List вернул nil вместо пустого слайса")
		}
		if len(items) != 0 {
			t.Fatalf("len(items) = %d, ожидается 0", len(items))
		}
	})

	t.Run("порядок по id", func(t *testing.T) {
		first := seedStockpile(t, db, "первый")
		second := seedStockpile(t, db, "второй")

		items, err := r.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(items) != 2 {
			t.Fatalf("len(items) = %d, ожидается 2", len(items))
		}
		if items[0].ID != first || items[1].ID != second {
			t.Fatalf("порядок id = %d, %d, ожидается %d, %d", items[0].ID, items[1].ID, first, second)
		}
	})
}

func TestListPaged(t *testing.T) {
	r, db := newRepo(t)

	first := seedStockpile(t, db, "первый")
	second := seedStockpile(t, db, "второй")
	third := seedStockpile(t, db, "третий")

	items, err := r.ListPaged(2, 0)
	if err != nil {
		t.Fatalf("ListPaged: %v", err)
	}
	if len(items) != 2 || items[0].ID != first || items[1].ID != second {
		t.Fatalf("первая страница = %v", items)
	}

	items, err = r.ListPaged(2, 2)
	if err != nil {
		t.Fatalf("ListPaged: %v", err)
	}
	if len(items) != 1 || items[0].ID != third {
		t.Fatalf("вторая страница = %v", items)
	}

	items, err = r.ListPaged(2, 10)
	if err != nil {
		t.Fatalf("ListPaged: %v", err)
	}
	if items == nil {
		t.Fatal("ListPaged вернул nil вместо пустого слайса")
	}
	if len(items) != 0 {
		t.Fatalf("len(items) = %d, ожидается 0", len(items))
	}
}

func TestCount(t *testing.T) {
	r, db := newRepo(t)

	n, err := r.Count()
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if n != 0 {
		t.Fatalf("Count = %d, ожидается 0", n)
	}

	seedStockpile(t, db, "первый")
	seedStockpile(t, db, "второй")

	n, err = r.Count()
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if n != 2 {
		t.Fatalf("Count = %d, ожидается 2", n)
	}
}

func TestUpdate(t *testing.T) {
	r, db := newRepo(t)

	t.Run("только не-nil поля", func(t *testing.T) {
		id := seedStockpile(t, db, "старое имя")
		setOldUpdatedAt(t, db, id)

		ok, err := r.Update(id, model.UpdateStockpileInput{Name: ptr("новое имя")})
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
		if got.Name != "новое имя" {
			t.Fatalf("Name = %q, ожидается %q", got.Name, "новое имя")
		}
		if got.Dimension != "overworld" || got.IconName != "minecraft:chest" {
			t.Fatalf("остальные поля изменились: %+v", *got)
		}
		if !got.UpdatedAt.After(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) {
			t.Fatalf("updated_at = %v, ожидается новее 2000-01-01", got.UpdatedAt)
		}
	})

	t.Run("нет полей", func(t *testing.T) {
		id := seedStockpile(t, db, "склад")

		ok, err := r.Update(id, model.UpdateStockpileInput{})
		if !errors.Is(err, ErrNoUpdateFields) {
			t.Fatalf("err = %v, ожидается ErrNoUpdateFields", err)
		}
		if ok {
			t.Fatal("Update вернул true без полей")
		}
	})

	t.Run("отсутствующий id", func(t *testing.T) {
		ok, err := r.Update(999, model.UpdateStockpileInput{Name: ptr("имя")})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if ok {
			t.Fatal("Update вернул true для отсутствующего id")
		}
	})
}

func TestTouch(t *testing.T) {
	r, db := newRepo(t)

	id := seedStockpile(t, db, "склад")
	setOldUpdatedAt(t, db, id)

	if err := r.Touch(id); err != nil {
		t.Fatalf("Touch: %v", err)
	}

	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if !got.UpdatedAt.After(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("updated_at = %v, ожидается новее 2000-01-01", got.UpdatedAt)
	}

	if err := r.Touch(999); err != nil {
		t.Fatalf("Touch отсутствующего id: %v", err)
	}
}

func TestDelete(t *testing.T) {
	r, db := newRepo(t)
	id := seedStockpile(t, db, "склад")

	if err := r.Delete(id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := r.GetByID(id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("после удаления: err = %v, ожидается sql.ErrNoRows", err)
	}

	if err := r.Delete(id); err != nil {
		t.Fatalf("повторный Delete: %v", err)
	}

	if err := r.Delete(999); err != nil {
		t.Fatalf("Delete отсутствующего id: %v", err)
	}
}

func TestDeleteBlockedByActiveResourceTask(t *testing.T) {
	r, db := newRepo(t)
	sp := seedStockpile(t, db, "склад")
	seedResource(t, db, sp, "minecraft:stone", 5)
	resourceTaskID := seedTaskWithStockpile(t, db, sp, 0, 0)
	checkboxTaskID := seedTaskWithStockpile(t, db, sp, 1, 0)

	err := r.Delete(sp)
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("Delete: ожидалась ErrConflict, получено %v", err)
	}
	if _, err := r.GetByID(sp); err != nil {
		t.Fatalf("склад должен остаться: %v", err)
	}
	var resources int
	if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ?", sp).Scan(&resources); err != nil {
		t.Fatalf("посчитать ресурсы: %v", err)
	}
	if resources != 1 {
		t.Fatalf("ресурсов = %d, ожидается 1", resources)
	}
	for _, taskID := range []int64{resourceTaskID, checkboxTaskID} {
		var stockpileID sql.NullInt64
		if err := db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", taskID).Scan(&stockpileID); err != nil {
			t.Fatalf("прочитать задачу %d: %v", taskID, err)
		}
		if !stockpileID.Valid || stockpileID.Int64 != sp {
			t.Fatalf("tasks.stockpile_id задачи %d = %v, ожидается %d", taskID, stockpileID, sp)
		}
	}
}

func TestDeleteAllowedWithNonBlockingTasks(t *testing.T) {
	cases := []struct {
		name       string
		isCheckbox int
		deleted    int
	}{
		{name: "чекбоксная задача", isCheckbox: 1, deleted: 0},
		{name: "мягко удалённая ресурсная задача", isCheckbox: 0, deleted: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, db := newRepo(t)
			sp := seedStockpile(t, db, "склад")
			seedResource(t, db, sp, "minecraft:stone", 5)
			taskID := seedTaskWithStockpile(t, db, sp, tc.isCheckbox, tc.deleted)

			if err := r.Delete(sp); err != nil {
				t.Fatalf("Delete: %v", err)
			}
			if _, err := r.GetByID(sp); !errors.Is(err, sql.ErrNoRows) {
				t.Fatalf("GetByID удалённого склада: err = %v, ожидается sql.ErrNoRows", err)
			}
			var resources int
			if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ? AND deleted = 1", sp).Scan(&resources); err != nil {
				t.Fatalf("посчитать ресурсы: %v", err)
			}
			if resources != 1 {
				t.Fatalf("удалённых ресурсов = %d, ожидается 1", resources)
			}
			var activeResources int
			if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ? AND deleted = 0", sp).Scan(&activeResources); err != nil {
				t.Fatalf("посчитать активные ресурсы: %v", err)
			}
			if activeResources != 0 {
				t.Fatalf("активных ресурсов = %d, ожидается 0", activeResources)
			}
			var stockpileDeleted int
			if err := db.QueryRow("SELECT deleted FROM stockpiles WHERE id = ?", sp).Scan(&stockpileDeleted); err != nil {
				t.Fatalf("прочитать deleted склада: %v", err)
			}
			if stockpileDeleted != 1 {
				t.Fatalf("deleted склада = %d, ожидается 1", stockpileDeleted)
			}
			var stockpileID sql.NullInt64
			if err := db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", taskID).Scan(&stockpileID); err != nil {
				t.Fatalf("прочитать задачу: %v", err)
			}
			if stockpileID.Valid {
				t.Fatalf("tasks.stockpile_id = %d, ожидается NULL", stockpileID.Int64)
			}
		})
	}
}

func seedSearchStockpile(t *testing.T, db *sql.DB, name, dimension string) int64 {
	t.Helper()

	res, err := db.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, 'minecraft:chest', 0, 0, 0, '')",
		name, dimension,
	)
	if err != nil {
		t.Fatalf("вставить склад %q: %v", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id склада %q: %v", name, err)
	}
	return id
}

func searchStockpileIDs(items []model.Stockpile) []int64 {
	out := make([]int64, 0, len(items))
	for _, s := range items {
		out = append(out, s.ID)
	}
	return out
}

func TestStockpilesSearchFields(t *testing.T) {
	r, db := newRepo(t)

	byName := seedSearchStockpile(t, db, "Склад А", "overworld")
	byDimension := seedSearchStockpile(t, db, "Склад Б", "end")

	t.Run("имя", func(t *testing.T) {
		items, err := r.Search("склад а")
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if got := searchStockpileIDs(items); len(got) != 1 || got[0] != byName {
			t.Fatalf("id = %v, ожидается [%d]", got, byName)
		}
	})

	t.Run("измерение", func(t *testing.T) {
		items, err := r.Search("END")
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if got := searchStockpileIDs(items); len(got) != 1 || got[0] != byDimension {
			t.Fatalf("id = %v, ожидается [%d]", got, byDimension)
		}
	})

	t.Run("нет совпадений", func(t *testing.T) {
		items, err := r.Search("нет-такого")
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if items == nil {
			t.Fatal("Search вернул nil вместо пустого слайса")
		}
		if len(items) != 0 {
			t.Fatalf("Search = %v, ожидается пустой", items)
		}
	})

	t.Run("литеральные подстроки", func(t *testing.T) {
		under := seedSearchStockpile(t, db, "Alpha_Beta", "x")
		seedSearchStockpile(t, db, "AlphaXBeta", "x")
		seedSearchStockpile(t, db, "Alpha  Beta", "x")

		items, err := r.Search("a_b")
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if got := searchStockpileIDs(items); len(got) != 1 || got[0] != under {
			t.Fatalf("id = %v, ожидается [%d]", got, under)
		}

		items, err = r.Search("Alpha Beta")
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if len(items) != 0 {
			t.Fatalf("Search = %v, ожидается пустой (пробелы не нормализуются)", items)
		}
	})
}

func TestStockpilesSearchCaseInsensitive(t *testing.T) {
	r, db := newRepo(t)

	ascii := seedSearchStockpile(t, db, "AlphaBase", "overworld")
	cyrillic := seedSearchStockpile(t, db, "Склад", "overworld")

	cases := []struct {
		name  string
		query string
		want  int64
	}{
		{"ASCII: запрос в нижнем регистре", "alpha", ascii},
		{"ASCII: запрос в верхнем регистре", "ALPHABASE", ascii},
		{"кириллица: запрос в нижнем регистре", "склад", cyrillic},
		{"кириллица: запрос в верхнем регистре", "СКЛАД", cyrillic},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, err := r.Search(tc.query)
			if err != nil {
				t.Fatalf("Search: %v", err)
			}
			if got := searchStockpileIDs(items); len(got) != 1 || got[0] != tc.want {
				t.Fatalf("id = %v, ожидается [%d]", got, tc.want)
			}
		})
	}
}

func TestStockpilesSearchSortedByID(t *testing.T) {
	r, db := newRepo(t)

	first := seedSearchStockpile(t, db, "Общий A", "overworld")
	second := seedSearchStockpile(t, db, "Общий B", "overworld")
	third := seedSearchStockpile(t, db, "Общий C", "overworld")

	items, err := r.Search("общий")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	want := []int64{first, second, third}
	if got := searchStockpileIDs(items); len(got) != len(want) {
		t.Fatalf("id = %v, ожидается %v", got, want)
	} else {
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("id = %v, ожидается %v", got, want)
			}
		}
	}
}

func TestStockpilesSearchNoLimit(t *testing.T) {
	r, db := newRepo(t)

	for i := 0; i < 150; i++ {
		seedSearchStockpile(t, db, fmt.Sprintf("Массовый %03d", i), "overworld")
	}
	seedSearchStockpile(t, db, "Посторонний", "overworld")

	items, err := r.Search("массовый")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(items) != 150 {
		t.Fatalf("len(items) = %d, ожидается 150", len(items))
	}
	if items[0].ID > items[len(items)-1].ID {
		t.Fatal("результаты не отсортированы по ID")
	}
}
