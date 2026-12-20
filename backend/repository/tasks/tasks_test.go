package tasks

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"backend/internal/testdb"
	model "backend/model/tasks"
)

func newRepo(t *testing.T) (*TasksRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db), db
}

func ptr[T any](v T) *T {
	return &v
}

func seedTask(t *testing.T, db *sql.DB, name string, deleted bool, stockpileID int64) int64 {
	t.Helper()

	deletedFlag := 0
	if deleted {
		deletedFlag = 1
	}

	var stockpile any
	if stockpileID != 0 {
		stockpile = stockpileID
	}

	res, err := db.Exec(
		`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, stockpile_id, deleted)
		 VALUES (?, '', 'minecraft:stone', 0, 0, '', 0, 0, ?, ?)`,
		name, stockpile, deletedFlag,
	)
	if err != nil {
		t.Fatalf("вставить задачу %q: %v", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id задачи %q: %v", name, err)
	}
	return id
}

func seedUser(t *testing.T, db *sql.DB, nickname string) int64 {
	t.Helper()

	res, err := db.Exec(
		"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, 'x', ?)",
		nickname, time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		t.Fatalf("вставить пользователя %q: %v", nickname, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id пользователя %q: %v", nickname, err)
	}
	return id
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

func seedProject(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()

	res, err := db.Exec(
		"INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES (?, '', '', 1, '')",
		name,
	)
	if err != nil {
		t.Fatalf("вставить проект %q: %v", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id проекта %q: %v", name, err)
	}
	return id
}

func linkTaskToProject(t *testing.T, db *sql.DB, projectID, taskID int64) {
	t.Helper()

	if _, err := db.Exec(
		"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
		projectID, taskID,
	); err != nil {
		t.Fatalf("связать задачу %d с проектом %d: %v", taskID, projectID, err)
	}
}

func addParticipant(t *testing.T, db *sql.DB, taskID, userID int64) {
	t.Helper()

	if _, err := db.Exec(
		"INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)",
		taskID, userID,
	); err != nil {
		t.Fatalf("добавить участника задачи %d: %v", taskID, err)
	}
}

func TestCreateAndGetByID(t *testing.T) {
	r, db := newRepo(t)

	t.Run("все поля сохраняются", func(t *testing.T) {
		id, err := r.Create("задача", "описание", "minecraft:stone", false, true, "minecraft:stone", 5, 10, nil)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		got, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.ID != id || got.Name != "задача" || got.Description != "описание" || got.IconItemName != "minecraft:stone" {
			t.Fatalf("получено %+v", *got)
		}
		if got.IsCheckbox || !got.Done {
			t.Fatalf("флаги: is_checkbox=%v done=%v", got.IsCheckbox, got.Done)
		}
		if got.ItemID != "minecraft:stone" || got.ItemCount != 5 || got.TargetItemCount != 10 {
			t.Fatalf("количества: %+v", *got)
		}
		if got.Deleted {
			t.Fatal("новая задача помечена удалённой")
		}
		if got.StockpileID != nil {
			t.Fatalf("stockpile_id не nil: %d", *got.StockpileID)
		}
		if got.ProjectID != nil {
			t.Fatalf("project_id не nil: %d", *got.ProjectID)
		}
	})

	t.Run("stockpile_id задан", func(t *testing.T) {
		stockpileID := seedStockpile(t, db, "склад")

		id, err := r.Create("задача со складом", "", "minecraft:stone", false, false, "minecraft:stone", 0, 0, &stockpileID)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		got, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.StockpileID == nil {
			t.Fatal("stockpile_id = nil, ожидается указатель")
		}
		if *got.StockpileID != stockpileID {
			t.Fatalf("stockpile_id = %d, ожидается %d", *got.StockpileID, stockpileID)
		}
	})
}

func TestGetByIDNotFound(t *testing.T) {
	r, _ := newRepo(t)

	if _, err := r.GetByID(999); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("err = %v, ожидается sql.ErrNoRows", err)
	}
}

func TestDeleteSoftDeletes(t *testing.T) {
	r, db := newRepo(t)
	id := seedTask(t, db, "задача", false, 0)

	ok, err := r.Delete(id)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !ok {
		t.Fatal("первый Delete вернул false")
	}

	ok, err = r.Delete(id)
	if err != nil {
		t.Fatalf("повторный Delete: %v", err)
	}
	if ok {
		t.Fatal("повторный Delete вернул true")
	}

	ok, err = r.Delete(999)
	if err != nil {
		t.Fatalf("Delete отсутствующего id: %v", err)
	}
	if ok {
		t.Fatal("Delete отсутствующего id вернул true")
	}

	if _, err := r.GetByID(id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetByID удалённой задачи: err = %v, ожидается sql.ErrNoRows", err)
	}

	var deleted int
	if err := db.QueryRow("SELECT deleted FROM tasks WHERE id = ?", id).Scan(&deleted); err != nil {
		t.Fatalf("прочитать deleted: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("deleted = %d, ожидается 1", deleted)
	}
}

func TestListExcludesDeleted(t *testing.T) {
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

	t.Run("порядок и исключение удалённых", func(t *testing.T) {
		first := seedTask(t, db, "первая", false, 0)
		second := seedTask(t, db, "вторая", false, 0)
		deletedID := seedTask(t, db, "удалённая", true, 0)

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
		for _, it := range items {
			if it.ID == deletedID {
				t.Fatalf("удалённая задача %d попала в список", deletedID)
			}
		}
	})
}

func TestListPaged(t *testing.T) {
	r, db := newRepo(t)

	first := seedTask(t, db, "первая", false, 0)
	second := seedTask(t, db, "вторая", false, 0)
	third := seedTask(t, db, "третья", false, 0)
	seedTask(t, db, "удалённая", true, 0)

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

	seedTask(t, db, "первая", false, 0)
	seedTask(t, db, "вторая", false, 0)
	seedTask(t, db, "удалённая", true, 0)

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
		id := seedTask(t, db, "старое имя", false, 0)

		ok, err := r.Update(id, model.UpdateTaskInput{Name: ptr("новое имя")})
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
		if got.Description != "" || got.IconItemName != "minecraft:stone" {
			t.Fatalf("остальные поля изменились: %+v", *got)
		}
		if got.IsCheckbox || got.Done {
			t.Fatalf("флаги изменились: is_checkbox=%v done=%v", got.IsCheckbox, got.Done)
		}
		if got.ItemCount != 0 || got.TargetItemCount != 0 {
			t.Fatalf("количества изменились: %+v", *got)
		}
		if got.StockpileID != nil {
			t.Fatalf("stockpile_id не nil: %d", *got.StockpileID)
		}
	})

	t.Run("каждое поле применяется", func(t *testing.T) {
		stockpileID := seedStockpile(t, db, "склад")

		cases := []struct {
			name  string
			in    model.UpdateTaskInput
			check func(t *testing.T, got *model.Task)
		}{
			{"Name", model.UpdateTaskInput{Name: ptr("имя")}, func(t *testing.T, got *model.Task) {
				if got.Name != "имя" {
					t.Fatalf("Name = %q", got.Name)
				}
			}},
			{"Description", model.UpdateTaskInput{Description: ptr("описание")}, func(t *testing.T, got *model.Task) {
				if got.Description != "описание" {
					t.Fatalf("Description = %q", got.Description)
				}
			}},
			{"IconItemName", model.UpdateTaskInput{IconItemName: ptr("minecraft:dirt")}, func(t *testing.T, got *model.Task) {
				if got.IconItemName != "minecraft:dirt" {
					t.Fatalf("IconItemName = %q", got.IconItemName)
				}
			}},
			{"IsCheckbox", model.UpdateTaskInput{IsCheckbox: ptr(true)}, func(t *testing.T, got *model.Task) {
				if !got.IsCheckbox {
					t.Fatal("IsCheckbox = false, ожидается true")
				}
			}},
			{"Done", model.UpdateTaskInput{Done: ptr(true)}, func(t *testing.T, got *model.Task) {
				if !got.Done {
					t.Fatal("Done = false, ожидается true")
				}
			}},
			{"ItemID", model.UpdateTaskInput{ItemID: ptr("minecraft:dirt")}, func(t *testing.T, got *model.Task) {
				if got.ItemID != "minecraft:dirt" {
					t.Fatalf("ItemID = %q", got.ItemID)
				}
			}},
			{"ItemCount", model.UpdateTaskInput{ItemCount: ptr(int64(7))}, func(t *testing.T, got *model.Task) {
				if got.ItemCount != 7 {
					t.Fatalf("ItemCount = %d", got.ItemCount)
				}
			}},
			{"TargetItemCount", model.UpdateTaskInput{TargetItemCount: ptr(int64(11))}, func(t *testing.T, got *model.Task) {
				if got.TargetItemCount != 11 {
					t.Fatalf("TargetItemCount = %d", got.TargetItemCount)
				}
			}},
			{"StockpileID", model.UpdateTaskInput{StockpileID: &stockpileID}, func(t *testing.T, got *model.Task) {
				if got.StockpileID == nil || *got.StockpileID != stockpileID {
					t.Fatalf("StockpileID = %v", got.StockpileID)
				}
			}},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				id, err := r.Create("исходная", "исходное", "minecraft:stone", false, false, "minecraft:stone", 1, 2, nil)
				if err != nil {
					t.Fatalf("Create: %v", err)
				}

				ok, err := r.Update(id, tc.in)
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
				tc.check(t, got)
			})
		}
	})

	t.Run("нет полей", func(t *testing.T) {
		id := seedTask(t, db, "задача", false, 0)

		ok, err := r.Update(id, model.UpdateTaskInput{})
		if !errors.Is(err, ErrNoUpdateFields) {
			t.Fatalf("err = %v, ожидается ErrNoUpdateFields", err)
		}
		if ok {
			t.Fatal("Update вернул true без полей")
		}
	})

	t.Run("отсутствующий id", func(t *testing.T) {
		ok, err := r.Update(999, model.UpdateTaskInput{Name: ptr("имя")})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if ok {
			t.Fatal("Update вернул true для отсутствующего id")
		}
	})

	t.Run("удалённая строка", func(t *testing.T) {
		id := seedTask(t, db, "удалённая", true, 0)

		ok, err := r.Update(id, model.UpdateTaskInput{Name: ptr("имя")})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if ok {
			t.Fatal("Update вернул true для удалённой задачи")
		}

		var name string
		if err := db.QueryRow("SELECT name FROM tasks WHERE id = ?", id).Scan(&name); err != nil {
			t.Fatalf("прочитать name: %v", err)
		}
		if name != "удалённая" {
			t.Fatalf("Name = %q, ожидается %q", name, "удалённая")
		}
	})
}

func TestAddItemCount(t *testing.T) {
	r, db := newRepo(t)

	id, err := r.Create("задача", "", "minecraft:stone", false, false, "minecraft:stone", 5, 10, nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	ok, err := r.AddItemCount(id, 3)
	if err != nil {
		t.Fatalf("AddItemCount: %v", err)
	}
	if !ok {
		t.Fatal("AddItemCount вернул false")
	}

	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ItemCount != 8 {
		t.Fatalf("ItemCount = %d, ожидается 8", got.ItemCount)
	}

	ok, err = r.AddItemCount(id, -2)
	if err != nil {
		t.Fatalf("AddItemCount с отрицательным delta: %v", err)
	}
	if !ok {
		t.Fatal("AddItemCount вернул false")
	}

	got, err = r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ItemCount != 6 {
		t.Fatalf("ItemCount = %d, ожидается 6", got.ItemCount)
	}

	ok, err = r.AddItemCount(999, 1)
	if err != nil {
		t.Fatalf("AddItemCount отсутствующего id: %v", err)
	}
	if ok {
		t.Fatal("AddItemCount вернул true для отсутствующего id")
	}

	deletedID := seedTask(t, db, "удалённая", true, 0)

	ok, err = r.AddItemCount(deletedID, 1)
	if err != nil {
		t.Fatalf("AddItemCount удалённой задачи: %v", err)
	}
	if ok {
		t.Fatal("AddItemCount вернул true для удалённой задачи")
	}

	var itemCount int64
	if err := db.QueryRow("SELECT item_count FROM tasks WHERE id = ?", deletedID).Scan(&itemCount); err != nil {
		t.Fatalf("прочитать item_count: %v", err)
	}
	if itemCount != 0 {
		t.Fatalf("item_count = %d, ожидается 0", itemCount)
	}
}

func TestProjectIDIsDeterministic(t *testing.T) {
	r, db := newRepo(t)

	t.Run("связанная задача", func(t *testing.T) {
		projectID := seedProject(t, db, "проект")
		id := seedTask(t, db, "задача", false, 0)
		linkTaskToProject(t, db, projectID, id)

		got, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.ProjectID == nil {
			t.Fatal("project_id = nil, ожидается указатель")
		}
		if *got.ProjectID != projectID {
			t.Fatalf("project_id = %d, ожидается %d", *got.ProjectID, projectID)
		}
	})

	t.Run("без связи", func(t *testing.T) {
		id := seedTask(t, db, "одинокая", false, 0)

		got, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.ProjectID != nil {
			t.Fatalf("project_id = %d, ожидается nil", *got.ProjectID)
		}
	})

	t.Run("подзапрос детерминирован", func(t *testing.T) {
		if !strings.Contains(buildSelect(""), "ORDER BY pt.project_id LIMIT 1") {
			t.Fatalf("buildSelect не содержит детерминирующий ORDER BY: %s", buildSelect(""))
		}
	})
}

func TestListPagedByUserAndCountByUser(t *testing.T) {
	r, db := newRepo(t)

	userID := seedUser(t, db, "первый")
	otherID := seedUser(t, db, "второй")
	strangerID := seedUser(t, db, "третий")

	first := seedTask(t, db, "первая", false, 0)
	second := seedTask(t, db, "вторая", false, 0)
	deletedID := seedTask(t, db, "удалённая", true, 0)
	foreign := seedTask(t, db, "чужая", false, 0)

	addParticipant(t, db, first, userID)
	addParticipant(t, db, second, userID)
	addParticipant(t, db, second, otherID)
	addParticipant(t, db, deletedID, userID)
	addParticipant(t, db, foreign, otherID)

	t.Run("count", func(t *testing.T) {
		n, err := r.CountByUser(userID)
		if err != nil {
			t.Fatalf("CountByUser: %v", err)
		}
		if n != 2 {
			t.Fatalf("CountByUser = %d, ожидается 2", n)
		}

		n, err = r.CountByUser(otherID)
		if err != nil {
			t.Fatalf("CountByUser: %v", err)
		}
		if n != 2 {
			t.Fatalf("CountByUser = %d, ожидается 2", n)
		}
	})

	t.Run("чужой пользователь", func(t *testing.T) {
		n, err := r.CountByUser(strangerID)
		if err != nil {
			t.Fatalf("CountByUser: %v", err)
		}
		if n != 0 {
			t.Fatalf("CountByUser = %d, ожидается 0", n)
		}

		items, err := r.ListPagedByUser(10, 0, strangerID)
		if err != nil {
			t.Fatalf("ListPagedByUser: %v", err)
		}
		if items == nil {
			t.Fatal("ListPagedByUser вернул nil вместо пустого слайса")
		}
		if len(items) != 0 {
			t.Fatalf("len(items) = %d, ожидается 0", len(items))
		}
	})

	t.Run("список", func(t *testing.T) {
		items, err := r.ListPagedByUser(10, 0, userID)
		if err != nil {
			t.Fatalf("ListPagedByUser: %v", err)
		}
		if len(items) != 2 {
			t.Fatalf("len(items) = %d, ожидается 2", len(items))
		}
		if items[0].ID != first || items[1].ID != second {
			t.Fatalf("порядок id = %d, %d, ожидается %d, %d", items[0].ID, items[1].ID, first, second)
		}
	})

	t.Run("пагинация", func(t *testing.T) {
		items, err := r.ListPagedByUser(1, 1, userID)
		if err != nil {
			t.Fatalf("ListPagedByUser: %v", err)
		}
		if len(items) != 1 || items[0].ID != second {
			t.Fatalf("страница = %v, ожидается [%d]", items, second)
		}

		items, err = r.ListPagedByUser(10, 10, userID)
		if err != nil {
			t.Fatalf("ListPagedByUser: %v", err)
		}
		if items == nil {
			t.Fatal("ListPagedByUser вернул nil вместо пустого слайса")
		}
		if len(items) != 0 {
			t.Fatalf("len(items) = %d, ожидается 0", len(items))
		}
	})
}

func insertSearchTask(t *testing.T, db *sql.DB, name, description string, deleted int) int64 {
	t.Helper()

	res, err := db.Exec(
		`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, deleted)
		 VALUES (?, ?, 'minecraft:stone', 0, 0, '', 0, 0, ?)`,
		name, description, deleted,
	)
	if err != nil {
		t.Fatalf("вставить задачу %q: %v", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id задачи %q: %v", name, err)
	}
	return id
}

func searchTaskIDs(items []model.Task) []int64 {
	out := make([]int64, 0, len(items))
	for _, t := range items {
		out = append(out, t.ID)
	}
	return out
}

func TestTasksSearchFields(t *testing.T) {
	r, db := newRepo(t)

	byName := insertSearchTask(t, db, "Копать", "обычное описание", 0)
	byDescription := insertSearchTask(t, db, "Добыча", "МАРКЕР поиска", 0)

	t.Run("имя", func(t *testing.T) {
		items, err := r.Search("копать")
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if len(items) != 1 || items[0].ID != byName {
			t.Fatalf("результаты = %v, ожидается задача %d", items, byName)
		}
	})

	t.Run("описание", func(t *testing.T) {
		items, err := r.Search("маркер")
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if len(items) != 1 || items[0].ID != byDescription {
			t.Fatalf("результаты = %v, ожидается задача %d", items, byDescription)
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
		under := insertSearchTask(t, db, "Alpha_Beta", "", 0)
		insertSearchTask(t, db, "AlphaXBeta", "", 0)
		insertSearchTask(t, db, "Alpha  Beta", "", 0)

		items, err := r.Search("a_b")
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if got := searchTaskIDs(items); len(got) != 1 || got[0] != under {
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

func TestTasksSearchCaseInsensitive(t *testing.T) {
	r, db := newRepo(t)

	ascii := insertSearchTask(t, db, "Alpha_Job", "", 0)
	cyrillic := insertSearchTask(t, db, "Стройка", "", 0)

	cases := []struct {
		name  string
		query string
		want  int64
	}{
		{"ASCII: запрос в нижнем регистре", "alpha", ascii},
		{"ASCII: запрос в верхнем регистре", "ALPHA_JOB", ascii},
		{"кириллица: запрос в нижнем регистре", "стройка", cyrillic},
		{"кириллица: запрос в верхнем регистре", "СТРОЙКА", cyrillic},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, err := r.Search(tc.query)
			if err != nil {
				t.Fatalf("Search: %v", err)
			}
			if got := searchTaskIDs(items); len(got) != 1 || got[0] != tc.want {
				t.Fatalf("id = %v, ожидается [%d]", got, tc.want)
			}
		})
	}
}

func TestTasksSearchSortedByID(t *testing.T) {
	r, db := newRepo(t)

	first := insertSearchTask(t, db, "Общая A", "", 0)
	second := insertSearchTask(t, db, "Общая B", "", 0)
	third := insertSearchTask(t, db, "Общая C", "", 0)

	items, err := r.Search("общая")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	want := []int64{first, second, third}
	if got := searchTaskIDs(items); len(got) != len(want) {
		t.Fatalf("id = %v, ожидается %v", got, want)
	} else {
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("id = %v, ожидается %v", got, want)
			}
		}
	}
}

func TestTasksSearchExcludesDeleted(t *testing.T) {
	r, db := newRepo(t)

	live := insertSearchTask(t, db, "Удаляемая", "совпадение", 0)
	insertSearchTask(t, db, "Удаляемая", "совпадение", 1)

	items, err := r.Search("удаляемая")
	if err != nil {
		t.Fatalf("Search по имени: %v", err)
	}
	if got := searchTaskIDs(items); len(got) != 1 || got[0] != live {
		t.Fatalf("id = %v, ожидается [%d]", got, live)
	}

	items, err = r.Search("совпадение")
	if err != nil {
		t.Fatalf("Search по описанию: %v", err)
	}
	if got := searchTaskIDs(items); len(got) != 1 || got[0] != live {
		t.Fatalf("id = %v, ожидается [%d]", got, live)
	}
}

func TestTasksSearchNoLimit(t *testing.T) {
	r, db := newRepo(t)

	for i := 0; i < 150; i++ {
		insertSearchTask(t, db, fmt.Sprintf("Массовая %03d", i), "", 0)
	}
	insertSearchTask(t, db, "Посторонняя", "", 0)
	insertSearchTask(t, db, "Массовая удалённая", "", 1)

	items, err := r.Search("массовая")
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
