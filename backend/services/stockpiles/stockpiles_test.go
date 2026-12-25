package stockpiles

import (
	"database/sql"
	"errors"
	"testing"

	"backend/internal/testdb"
	model "backend/model/stockpiles"
	repo "backend/repository/stockpiles"
)

func ptr[T any](v T) *T { return &v }

func newService(t *testing.T) *StockpilesService {
	t.Helper()
	return New(repo.New(testdb.New(t)))
}

func validStockpile() model.Stockpile {
	return model.Stockpile{
		Name:      "база",
		Dimension: "minecraft:overworld",
		IconName:  "minecraft:chest",
		X:         1,
		Y:         64,
		Z:         2,
	}
}

func TestCreateValidation(t *testing.T) {
	svc := newService(t)

	tests := []struct {
		name string
		in   model.Stockpile
	}{
		{name: "пустое имя", in: model.Stockpile{Name: "", Dimension: "minecraft:overworld"}},
		{name: "имя из пробелов", in: model.Stockpile{Name: "   ", Dimension: "minecraft:overworld"}},
		{name: "пустой dimension", in: model.Stockpile{Name: "база", Dimension: ""}},
		{name: "dimension из пробелов", in: model.Stockpile{Name: "база", Dimension: "   "}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.Create(tc.in); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Create: ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}
}

func TestCreateGetListCount(t *testing.T) {
	svc := newService(t)

	first, err := svc.Create(validStockpile())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if first.ID < 1 {
		t.Fatalf("ID = %d, ожидается положительный", first.ID)
	}
	if first.UpdatedAt.IsZero() {
		t.Fatal("UpdatedAt пустой")
	}

	got, err := svc.GetByID(first.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != first.Name || got.Dimension != first.Dimension || got.IconName != first.IconName {
		t.Fatalf("GetByID = %+v, ожидается %+v", got, first)
	}

	second := validStockpile()
	second.Name = "вторая"
	if _, err := svc.Create(second); err != nil {
		t.Fatalf("Create второго: %v", err)
	}

	list, err := svc.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("List: %d записей, ожидается 2", len(list))
	}

	paged, err := svc.ListPaged(10, 0)
	if err != nil {
		t.Fatalf("ListPaged: %v", err)
	}
	if len(paged) != 2 {
		t.Fatalf("ListPaged: %d записей, ожидается 2", len(paged))
	}

	pagedWithTotal, total, err := svc.ListPagedWithTotal(10, 0)
	if err != nil {
		t.Fatalf("ListPagedWithTotal: %v", err)
	}
	if len(pagedWithTotal) != 2 || total != 2 {
		t.Fatalf("ListPagedWithTotal: %d записей total=%d, ожидается 2 и 2", len(pagedWithTotal), total)
	}

	if n, err := svc.Count(); err != nil || n != 2 {
		t.Fatalf("Count = %d (err=%v), ожидается 2", n, err)
	}
}

func TestListEmptyNonNil(t *testing.T) {
	svc := newService(t)

	list, err := svc.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if list == nil {
		t.Fatal("List вернул nil, ожидался пустой не-nil слайс")
	}
	if len(list) != 0 {
		t.Fatalf("List: %d записей, ожидается 0", len(list))
	}
}

func TestGetByIDNotFound(t *testing.T) {
	svc := newService(t)

	if _, err := svc.GetByID(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetByID: ожидалась ErrNotFound, получено %v", err)
	}
}

func TestUpdate(t *testing.T) {
	svc := newService(t)

	created, err := svc.Create(validStockpile())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	t.Run("нет полей", func(t *testing.T) {
		if _, err := svc.Update(created.ID, model.UpdateStockpileInput{}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("dimension из пробелов", func(t *testing.T) {
		if _, err := svc.Update(created.ID, model.UpdateStockpileInput{Dimension: ptr("   ")}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("пустое имя", func(t *testing.T) {
		if _, err := svc.Update(created.ID, model.UpdateStockpileInput{Name: ptr("")}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("имя из пробелов", func(t *testing.T) {
		if _, err := svc.Update(created.ID, model.UpdateStockpileInput{Name: ptr("   ")}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
		got, err := svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.Name != "база" {
			t.Fatalf("Name = %q, ожидается база (имя не должно измениться)", got.Name)
		}
	})

	t.Run("успешное обновление", func(t *testing.T) {
		updated, err := svc.Update(created.ID, model.UpdateStockpileInput{Name: ptr("новое"), X: ptr(9.0)})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if updated.Name != "новое" || updated.X != 9.0 {
			t.Fatalf("Update = %+v, ожидается Name=новое X=9", updated)
		}
	})

	t.Run("не найдено", func(t *testing.T) {
		if _, err := svc.Update(999, model.UpdateStockpileInput{Name: ptr("x")}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("ожидалась ErrNotFound, получено %v", err)
		}
	})
}

func TestDelete(t *testing.T) {
	svc := newService(t)

	created, err := svc.Create(validStockpile())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := svc.Delete(created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.GetByID(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("после Delete GetByID: ожидалась ErrNotFound, получено %v", err)
	}

	if err := svc.Delete(999); err != nil {
		t.Fatalf("Delete отсутствующего вернул ошибку: %v", err)
	}
}

func TestDeleteWithTaskReferences(t *testing.T) {
	t.Run("активная ресурсная задача", func(t *testing.T) {
		db := testdb.New(t)
		svc := New(repo.New(db))
		created, err := svc.Create(validStockpile())
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if _, err := db.Exec(
			"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
			created.ID, "minecraft:stone", 5,
		); err != nil {
			t.Fatalf("засеять ресурс: %v", err)
		}
		res, err := db.Exec(
			"INSERT INTO tasks (name, icon_item_name, is_checkbox, stockpile_id, deleted) VALUES ('задача', 'minecraft:stick', 0, ?, 0)",
			created.ID,
		)
		if err != nil {
			t.Fatalf("засеять задачу: %v", err)
		}
		taskID, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("id задачи: %v", err)
		}

		if err := svc.Delete(created.ID); !errors.Is(err, ErrConflict) {
			t.Fatalf("Delete: ожидалась ErrConflict, получено %v", err)
		}
		got, err := svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("склад должен остаться: %v", err)
		}
		if got.ID != created.ID {
			t.Fatalf("GetByID = %+v, ожидается id=%d", got, created.ID)
		}
		var resources int
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ?", created.ID).Scan(&resources); err != nil {
			t.Fatalf("посчитать ресурсы: %v", err)
		}
		if resources != 1 {
			t.Fatalf("ресурсов = %d, ожидается 1", resources)
		}
		var stockpileID sql.NullInt64
		if err := db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", taskID).Scan(&stockpileID); err != nil {
			t.Fatalf("прочитать задачу: %v", err)
		}
		if !stockpileID.Valid || stockpileID.Int64 != created.ID {
			t.Fatalf("tasks.stockpile_id = %v, ожидается %d", stockpileID, created.ID)
		}
	})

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
			db := testdb.New(t)
			svc := New(repo.New(db))
			created, err := svc.Create(validStockpile())
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			if _, err := db.Exec(
				"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
				created.ID, "minecraft:stone", 5,
			); err != nil {
				t.Fatalf("засеять ресурс: %v", err)
			}
			res, err := db.Exec(
				"INSERT INTO tasks (name, icon_item_name, is_checkbox, stockpile_id, deleted) VALUES ('задача', 'minecraft:stick', ?, ?, ?)",
				tc.isCheckbox, created.ID, tc.deleted,
			)
			if err != nil {
				t.Fatalf("засеять задачу: %v", err)
			}
			taskID, err := res.LastInsertId()
			if err != nil {
				t.Fatalf("id задачи: %v", err)
			}

			if err := svc.Delete(created.ID); err != nil {
				t.Fatalf("Delete: %v", err)
			}
			if _, err := svc.GetByID(created.ID); !errors.Is(err, ErrNotFound) {
				t.Fatalf("после Delete GetByID: ожидалась ErrNotFound, получено %v", err)
			}
			var resources int
			if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ? AND deleted = 1", created.ID).Scan(&resources); err != nil {
				t.Fatalf("посчитать ресурсы: %v", err)
			}
			if resources != 1 {
				t.Fatalf("удалённых ресурсов = %d, ожидается 1", resources)
			}
			var activeResources int
			if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ? AND deleted = 0", created.ID).Scan(&activeResources); err != nil {
				t.Fatalf("посчитать активные ресурсы: %v", err)
			}
			if activeResources != 0 {
				t.Fatalf("активных ресурсов = %d, ожидается 0", activeResources)
			}
			var stockpileDeleted int
			if err := db.QueryRow("SELECT deleted FROM stockpiles WHERE id = ?", created.ID).Scan(&stockpileDeleted); err != nil {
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

func TestSearchPropagatesResults(t *testing.T) {
	svc := newService(t)

	created, err := svc.Create(model.Stockpile{
		Name: "База", Dimension: "minecraft:overworld", IconName: "minecraft:chest",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	other := validStockpile()
	other.Name = "Склад"
	if _, err := svc.Create(other); err != nil {
		t.Fatalf("Create: %v", err)
	}

	items, err := svc.Search("база")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(items) != 1 || items[0].ID != created.ID || items[0].Name != "База" ||
		items[0].Dimension != "minecraft:overworld" || items[0].IconName != "minecraft:chest" {
		t.Fatalf("Search = %+v, ожидается склад %+v", items, created)
	}

	empty, err := svc.Search("нет-такого")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("Search = %+v, ожидается пустой не-nil слайс", empty)
	}
}

func TestRepositoryErrorsPropagate(t *testing.T) {
	db := testdb.New(t)
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	svc := New(repo.New(db))

	cases := []struct {
		name string
		call func(t *testing.T) error
	}{
		{
			name: "создание",
			call: func(t *testing.T) error {
				t.Helper()
				got, err := svc.Create(validStockpile())
				if got != (model.Stockpile{}) {
					t.Fatalf("Create = %+v, ожидается нулевая структура", got)
				}
				return err
			},
		},
		{
			name: "получение по id",
			call: func(t *testing.T) error {
				t.Helper()
				got, err := svc.GetByID(1)
				if got != (model.Stockpile{}) {
					t.Fatalf("GetByID = %+v, ожидается нулевая структура", got)
				}
				return err
			},
		},
		{
			name: "список",
			call: func(t *testing.T) error {
				t.Helper()
				items, err := svc.List()
				if items != nil {
					t.Fatalf("List = %+v, ожидается nil", items)
				}
				return err
			},
		},
		{
			name: "постраничный список",
			call: func(t *testing.T) error {
				t.Helper()
				items, err := svc.ListPaged(10, 0)
				if items != nil {
					t.Fatalf("ListPaged = %+v, ожидается nil", items)
				}
				return err
			},
		},
		{
			name: "количество",
			call: func(t *testing.T) error {
				t.Helper()
				n, err := svc.Count()
				if n != 0 {
					t.Fatalf("Count = %d, ожидается 0", n)
				}
				return err
			},
		},
		{
			name: "поиск",
			call: func(t *testing.T) error {
				t.Helper()
				items, err := svc.Search("база")
				if items != nil {
					t.Fatalf("Search = %+v, ожидается nil", items)
				}
				return err
			},
		},
		{
			name: "обновление",
			call: func(t *testing.T) error {
				t.Helper()
				got, err := svc.Update(1, model.UpdateStockpileInput{Name: ptr("новое")})
				if got != (model.Stockpile{}) {
					t.Fatalf("Update = %+v, ожидается нулевая структура", got)
				}
				return err
			},
		},
		{
			name: "удаление",
			call: func(t *testing.T) error {
				t.Helper()
				return svc.Delete(1)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call(t)
			if err == nil {
				t.Fatal("ожидалась ошибка БД")
			}
			if errors.Is(err, ErrConflict) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrInvalidInput) {
				t.Fatalf("ошибка не должна классифицироваться как sentinel: %v", err)
			}
		})
	}
}
