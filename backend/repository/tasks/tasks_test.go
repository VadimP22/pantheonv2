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

	t.Run("ресурсная задача со всеми полями", func(t *testing.T) {
		stockpileID := seedStockpile(t, db, "склад")
		created, err := r.CreateAtomic("задача", "описание", "minecraft:stone", false, true, "minecraft:stone", 5, 10, &stockpileID, nil)
		if err != nil {
			t.Fatalf("CreateAtomic: %v", err)
		}
		if created.ID < 1 || created.Name != "задача" || created.Description != "описание" || created.IconItemName != "minecraft:stone" {
			t.Fatalf("создано %+v", created)
		}
		if created.IsCheckbox || !created.Done {
			t.Fatalf("флаги: is_checkbox=%v done=%v", created.IsCheckbox, created.Done)
		}
		if created.ItemID != "minecraft:stone" || created.ItemCount != 5 || created.TargetItemCount != 10 {
			t.Fatalf("количества: %+v", created)
		}
		if created.Deleted {
			t.Fatal("новая задача помечена удалённой")
		}
		if created.StockpileID == nil || *created.StockpileID != stockpileID || created.StockpileName != "склад" {
			t.Fatalf("склад: %+v", created)
		}
		if created.ProjectID != nil {
			t.Fatalf("project_id не nil: %d", *created.ProjectID)
		}

		got, err := r.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.ID != created.ID || got.Name != created.Name || got.StockpileName != created.StockpileName {
			t.Fatalf("получено %+v, ожидается %+v", *got, created)
		}
	})

	t.Run("чекбокс без склада", func(t *testing.T) {
		created, err := r.CreateAtomic("чек", "", "minecraft:stone", true, false, "", 0, 0, nil, nil)
		if err != nil {
			t.Fatalf("CreateAtomic: %v", err)
		}
		if created.StockpileID != nil || created.StockpileName != "" {
			t.Fatalf("склад = %+v, ожидается nil и пустое имя", created)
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

func TestListPage(t *testing.T) {
	r, db := newRepo(t)
	userID := seedUser(t, db, "neo")
	firstProject := seedProject(t, db, "Первый")
	secondProject := seedProject(t, db, "Второй")

	first := seedTask(t, db, "первая", false, 0)
	second := seedTask(t, db, "вторая", false, 0)
	foreign := seedTask(t, db, "чужая", false, 0)
	seedTask(t, db, "удалённая", true, 0)
	linkTaskToProject(t, db, firstProject, first)
	linkTaskToProject(t, db, firstProject, second)
	linkTaskToProject(t, db, secondProject, foreign)
	addParticipant(t, db, first, userID)
	addParticipant(t, db, foreign, userID)

	t.Run("без фильтров и пагинация", func(t *testing.T) {
		page, err := r.ListPage(2, 1, userID, false, nil, nil)
		if err != nil {
			t.Fatalf("ListPage: %v", err)
		}
		if page.Total != 3 || page.TotalAll != 3 || page.TotalMine != 2 {
			t.Fatalf("итоги = %d/%d/%d, ожидается 3/3/2", page.Total, page.TotalAll, page.TotalMine)
		}
		if len(page.Items) != 2 || page.Items[0].ID != second || page.Items[1].ID != foreign {
			t.Fatalf("items = %+v, ожидается [%d %d]", page.Items, second, foreign)
		}
	})

	t.Run("пустая страница", func(t *testing.T) {
		page, err := r.ListPage(10, 10, userID, false, nil, nil)
		if err != nil {
			t.Fatalf("ListPage: %v", err)
		}
		if page.Items == nil {
			t.Fatal("ListPage вернул nil вместо пустого слайса")
		}
		if len(page.Items) != 0 {
			t.Fatalf("len(items) = %d, ожидается 0", len(page.Items))
		}
	})

	t.Run("mine", func(t *testing.T) {
		page, err := r.ListPage(10, 0, userID, true, nil, nil)
		if err != nil {
			t.Fatalf("ListPage mine: %v", err)
		}
		if page.Total != 2 || page.TotalAll != 3 || page.TotalMine != 2 {
			t.Fatalf("итоги = %d/%d/%d, ожидается 2/3/2", page.Total, page.TotalAll, page.TotalMine)
		}
		if len(page.Items) != 2 || page.Items[0].ID != first || page.Items[1].ID != foreign {
			t.Fatalf("items = %+v, ожидается [%d %d]", page.Items, first, foreign)
		}
	})

	t.Run("проект", func(t *testing.T) {
		page, err := r.ListPage(10, 0, userID, false, &firstProject, nil)
		if err != nil {
			t.Fatalf("ListPage project: %v", err)
		}
		if page.Total != 2 || page.TotalAll != 3 || page.TotalMine != 2 {
			t.Fatalf("итоги = %d/%d/%d, ожидается 2/3/2", page.Total, page.TotalAll, page.TotalMine)
		}
		if len(page.Items) != 2 || page.Items[0].ID != first || page.Items[1].ID != second {
			t.Fatalf("items = %+v, ожидается [%d %d]", page.Items, first, second)
		}
	})

	t.Run("проект и mine", func(t *testing.T) {
		page, err := r.ListPage(10, 0, userID, true, &firstProject, nil)
		if err != nil {
			t.Fatalf("ListPage project mine: %v", err)
		}
		if page.Total != 1 || page.TotalAll != 3 || page.TotalMine != 2 {
			t.Fatalf("итоги = %d/%d/%d, ожидается 1/3/2", page.Total, page.TotalAll, page.TotalMine)
		}
		if len(page.Items) != 1 || page.Items[0].ID != first {
			t.Fatalf("items = %+v, ожидается [%d]", page.Items, first)
		}
	})

	t.Run("неизвестный проект", func(t *testing.T) {
		missing := int64(999)
		page, err := r.ListPage(10, 0, userID, false, &missing, nil)
		if err != nil {
			t.Fatalf("ListPage неизвестный проект: %v", err)
		}
		if page.Total != 0 || page.TotalAll != 3 || page.TotalMine != 2 || len(page.Items) != 0 {
			t.Fatalf("page = %+v, ожидается пустая выборка и глобальные итоги", page)
		}
	})

	t.Run("done фильтр", func(t *testing.T) {
		if _, err := db.Exec("UPDATE tasks SET done = 1 WHERE id = ?", second); err != nil {
			t.Fatalf("пометить выполненной: %v", err)
		}
		doneTrue := true
		doneFalse := false
		page, err := r.ListPage(10, 0, userID, false, nil, &doneTrue)
		if err != nil {
			t.Fatalf("ListPage done=true: %v", err)
		}
		if page.Total != 1 || page.TotalAll != 3 || page.TotalMine != 2 {
			t.Fatalf("итоги done=true = %d/%d/%d, ожидается 1/3/2", page.Total, page.TotalAll, page.TotalMine)
		}
		if len(page.Items) != 1 || page.Items[0].ID != second {
			t.Fatalf("items done=true = %+v, ожидается [%d]", page.Items, second)
		}
		page, err = r.ListPage(10, 0, userID, false, nil, &doneFalse)
		if err != nil {
			t.Fatalf("ListPage done=false: %v", err)
		}
		if page.Total != 2 || page.TotalAll != 3 || page.TotalMine != 2 {
			t.Fatalf("итоги done=false = %d/%d/%d, ожидается 2/3/2", page.Total, page.TotalAll, page.TotalMine)
		}
		if len(page.Items) != 2 || page.Items[0].ID != first || page.Items[1].ID != foreign {
			t.Fatalf("items done=false = %+v, ожидается [%d %d]", page.Items, first, foreign)
		}
	})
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
