package projects

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"backend/internal/testdb"
	model "backend/model/projects"
)

// newRepo открывает тестовую БД и возвращает репозиторий проектов.
func newRepo(t *testing.T) (*ProjectsRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db), db
}

// createProject создаёт проект через репозиторий и возвращает его id.
func createProject(t *testing.T, r *ProjectsRepository, name string) int64 {
	t.Helper()

	in := model.CreateProjectInput{
		Name:        name,
		Description: "описание",
		IconID:      "minecraft:chest",
		Priority:    1,
	}
	if err := r.Create(&in); err != nil {
		t.Fatalf("Create проекта %q: %v", name, err)
	}
	return in.ID
}

// seedTask вставляет задачу сырым SQL и возвращает её id.
func seedTask(t *testing.T, db *sql.DB, itemCount, targetItemCount int64, deleted bool) int64 {
	t.Helper()

	deletedFlag := 0
	if deleted {
		deletedFlag = 1
	}

	res, err := db.Exec(
		"INSERT INTO tasks (name, icon_item_name, item_count, target_item_count, deleted) VALUES (?, 'minecraft:stone', ?, ?, ?)",
		"задача", itemCount, targetItemCount, deletedFlag,
	)
	if err != nil {
		t.Fatalf("вставить задачу: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id задачи: %v", err)
	}
	return id
}

// linkTaskToProject связывает задачу с проектом сырым SQL.
func linkTaskToProject(t *testing.T, db *sql.DB, projectID, taskID int64) {
	t.Helper()

	if _, err := db.Exec(
		"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
		projectID, taskID,
	); err != nil {
		t.Fatalf("связать задачу %d с проектом %d: %v", taskID, projectID, err)
	}
}

// names собирает имена проектов в порядке следования.
func names(items []*model.Project) []string {
	out := make([]string, 0, len(items))
	for _, p := range items {
		out = append(out, p.Name)
	}
	return out
}

func TestCreateFillsIDAndUpdatedAt(t *testing.T) {
	r, _ := newRepo(t)

	in := model.CreateProjectInput{
		Name:        "проект",
		Description: "описание",
		IconID:      "minecraft:chest",
		Priority:    2,
	}
	if err := r.Create(&in); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if in.ID <= 0 {
		t.Fatalf("ID = %d, ожидается > 0", in.ID)
	}
	if in.UpdatedAt.IsZero() {
		t.Fatal("UpdatedAt не заполнен")
	}

	got, err := r.GetByID(in.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "проект" || got.Description != "описание" || got.IconID != "minecraft:chest" || got.Priority != 2 {
		t.Fatalf("получено %+v", *got)
	}
	if !got.UpdatedAt.Equal(in.UpdatedAt.Truncate(time.Second)) {
		t.Fatalf("updated_at = %v, ожидается %v", got.UpdatedAt, in.UpdatedAt.Truncate(time.Second))
	}
}

func TestGetByID(t *testing.T) {
	r, _ := newRepo(t)
	id := createProject(t, r, "проект")

	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ID != id || got.Name != "проект" {
		t.Fatalf("получено %+v", *got)
	}
	if got.TaskCount != 0 || got.ProgressPercent != 0 {
		t.Fatalf("агрегаты = %d/%d, ожидается 0/0", got.TaskCount, got.ProgressPercent)
	}

	if _, err := r.GetByID(999); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("err = %v, ожидается sql.ErrNoRows", err)
	}
}

func TestListPagedSearch(t *testing.T) {
	r, _ := newRepo(t)

	createProject(t, r, "Стройка")
	createProject(t, r, "Добыча ресурсов")
	createProject(t, r, "Alpha_Beta")

	cases := []struct {
		name  string
		query string
		want  []string
	}{
		{"подстрока ASCII без учёта регистра", "alpha", []string{"Alpha_Beta"}},
		{"кириллица: имя в верхнем регистре, запрос в нижнем", "стройка", []string{"Стройка"}},
		{"кириллица: запрос в верхнем регистре", "СТРОЙКА", []string{"Стройка"}},
		{"пустой query возвращает все", "", []string{"Стройка", "Добыча ресурсов", "Alpha_Beta"}},
		{"нет совпадений", "нет-такого", nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, err := r.ListPaged(100, 0, tc.query)
			if err != nil {
				t.Fatalf("ListPaged: %v", err)
			}
			if items == nil {
				t.Fatal("ListPaged вернул nil вместо пустого слайса")
			}

			got := names(items)
			if len(got) != len(tc.want) {
				t.Fatalf("имена = %v, ожидается %v", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("имена = %v, ожидается %v", got, tc.want)
				}
			}
		})
	}

	t.Run("limit и offset", func(t *testing.T) {
		items, err := r.ListPaged(2, 0, "")
		if err != nil {
			t.Fatalf("ListPaged: %v", err)
		}
		if len(items) != 2 {
			t.Fatalf("len(items) = %d, ожидается 2", len(items))
		}

		items, err = r.ListPaged(2, 2, "")
		if err != nil {
			t.Fatalf("ListPaged: %v", err)
		}
		if len(items) != 1 {
			t.Fatalf("len(items) = %d, ожидается 1", len(items))
		}

		items, err = r.ListPaged(2, 10, "")
		if err != nil {
			t.Fatalf("ListPaged: %v", err)
		}
		if items == nil {
			t.Fatal("ListPaged вернул nil вместо пустого слайса")
		}
		if len(items) != 0 {
			t.Fatalf("len(items) = %d, ожидается 0", len(items))
		}
	})
}

func TestCountSearch(t *testing.T) {
	r, _ := newRepo(t)

	createProject(t, r, "Стройка")
	createProject(t, r, "Добыча ресурсов")
	createProject(t, r, "Alpha_Beta")

	for _, query := range []string{"", "стройка", "СТРОЙКА", "alpha", "нет-такого"} {
		t.Run("запрос "+query, func(t *testing.T) {
			total, err := r.Count(query)
			if err != nil {
				t.Fatalf("Count: %v", err)
			}

			items, err := r.ListPaged(100, 0, query)
			if err != nil {
				t.Fatalf("ListPaged: %v", err)
			}
			if total != int64(len(items)) {
				t.Fatalf("Count = %d, ListPaged вернул %d", total, len(items))
			}
		})
	}
}

func TestSearchWildcardsAreLiterals(t *testing.T) {
	r, _ := newRepo(t)

	t.Run("подчёркивание — литерал", func(t *testing.T) {
		createProject(t, r, "Alpha_Beta")
		createProject(t, r, "AlphaXBeta")

		items, err := r.ListPaged(100, 0, "a_b")
		if err != nil {
			t.Fatalf("ListPaged: %v", err)
		}
		got := names(items)
		if len(got) != 1 || got[0] != "Alpha_Beta" {
			t.Fatalf("имена = %v, ожидается [Alpha_Beta]", got)
		}
	})

	t.Run("процент — литерал", func(t *testing.T) {
		createProject(t, r, "50% запаса")
		createProject(t, r, "обычный проект")

		items, err := r.ListPaged(100, 0, "%")
		if err != nil {
			t.Fatalf("ListPaged: %v", err)
		}
		got := names(items)
		if len(got) != 1 || got[0] != "50% запаса" {
			t.Fatalf("имена = %v, ожидается [50%% запаса]", got)
		}
	})
}

func TestAggregatesIgnoreDeleted(t *testing.T) {
	r, db := newRepo(t)

	t.Run("удалённые задачи не учитываются", func(t *testing.T) {
		projectID := createProject(t, r, "проект")
		live := seedTask(t, db, 3, 10, false)
		dead := seedTask(t, db, 100, 100, true)
		linkTaskToProject(t, db, projectID, live)
		linkTaskToProject(t, db, projectID, dead)

		got, err := r.GetByID(projectID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.TaskCount != 1 {
			t.Fatalf("TaskCount = %d, ожидается 1", got.TaskCount)
		}
		if got.ProgressPercent != 30 {
			t.Fatalf("ProgressPercent = %d, ожидается 30", got.ProgressPercent)
		}
	})

	t.Run("нулевая цель", func(t *testing.T) {
		projectID := createProject(t, r, "без цели")
		task := seedTask(t, db, 5, 0, false)
		linkTaskToProject(t, db, projectID, task)

		got, err := r.GetByID(projectID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.TaskCount != 1 {
			t.Fatalf("TaskCount = %d, ожидается 1", got.TaskCount)
		}
		if got.ProgressPercent != 0 {
			t.Fatalf("ProgressPercent = %d, ожидается 0", got.ProgressPercent)
		}
	})

	t.Run("нет задач", func(t *testing.T) {
		projectID := createProject(t, r, "пустой")

		got, err := r.GetByID(projectID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.TaskCount != 0 || got.ProgressPercent != 0 {
			t.Fatalf("агрегаты = %d/%d, ожидается 0/0", got.TaskCount, got.ProgressPercent)
		}
	})
}

func TestLinkTask(t *testing.T) {
	r, db := newRepo(t)

	projectID := createProject(t, r, "проект")
	taskID := seedTask(t, db, 0, 0, false)

	if err := r.LinkTask(projectID, taskID); err != nil {
		t.Fatalf("LinkTask: %v", err)
	}

	var count int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM project_tasks WHERE project_id = ? AND task_id = ?",
		projectID, taskID,
	).Scan(&count); err != nil {
		t.Fatalf("посчитать связи: %v", err)
	}
	if count != 1 {
		t.Fatalf("связей = %d, ожидается 1", count)
	}

	if err := r.LinkTask(projectID, taskID); err == nil {
		t.Fatal("повторный LinkTask не вернул ошибку")
	}
}
