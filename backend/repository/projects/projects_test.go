package projects

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"backend/internal/testdb"
	model "backend/model/projects"
)

func newRepo(t *testing.T) (*ProjectsRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db), db
}

func applyTestMigrations(t *testing.T, db *sql.DB) {
	t.Helper()

	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		t.Fatalf("драйвер миграций: %v", err)
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("не удалось определить путь тестового файла")
	}
	dir := filepath.Join(filepath.Dir(file), "..", "..", "migrations")
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatalf("абсолютный путь миграций: %v", err)
	}
	sourceURL := "file://" + filepath.ToSlash(abs)
	m, err := migrate.NewWithDatabaseInstance(sourceURL, "sqlite", driver)
	if err != nil {
		t.Fatalf("инициализация миграций: %v", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("применение миграций: %v", err)
	}
}

func newFileRepoWithBusyTimeout(t *testing.T, timeoutMS int) (*ProjectsRepository, *sql.DB) {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "projects.db")
	db, err := sql.Open("sqlite", busyDSN(dbPath, timeoutMS))
	if err != nil {
		t.Fatalf("открыть файловую sqlite: %v", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	t.Cleanup(func() {
		_ = db.Close()
	})
	applyTestMigrations(t, db)
	return New(db), db
}

func setOldUpdatedAt(t *testing.T, db *sql.DB, projectID int64) {
	t.Helper()

	if _, err := db.Exec(
		"UPDATE projects SET updated_at = '2000-01-01T00:00:00Z' WHERE id = ?",
		projectID,
	); err != nil {
		t.Fatalf("выставить старое updated_at: %v", err)
	}
}

func projectTaskIDs(t *testing.T, db *sql.DB, projectID int64) []int64 {
	t.Helper()

	rows, err := db.Query(
		"SELECT task_id FROM project_tasks WHERE project_id = ? AND deleted = 0 ORDER BY task_id",
		projectID,
	)
	if err != nil {
		t.Fatalf("прочитать связи проекта: %v", err)
	}
	defer rows.Close()
	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("просканировать связь: %v", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("итерация связей: %v", err)
	}
	return ids
}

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

func linkTaskToProject(t *testing.T, db *sql.DB, projectID, taskID int64) {
	t.Helper()

	if _, err := db.Exec(
		"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
		projectID, taskID,
	); err != nil {
		t.Fatalf("связать задачу %d с проектом %d: %v", taskID, projectID, err)
	}
}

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

func TestCreateWithVersion(t *testing.T) {
	r, _ := newRepo(t)

	in := model.CreateProjectInput{
		Name:        "проект",
		Description: "описание",
		IconID:      "minecraft:chest",
		Priority:    2,
	}
	version, err := r.CreateWithVersion(&in)
	if err != nil {
		t.Fatalf("CreateWithVersion: %v", err)
	}
	if version == "" || in.ID == 0 {
		t.Fatalf("id = %d, version = %q", in.ID, version)
	}
	_, gotVersion, err := r.GetByIDWithVersion(in.ID)
	if err != nil {
		t.Fatalf("GetByIDWithVersion: %v", err)
	}
	if gotVersion != version {
		t.Fatalf("версия = %q, после чтения = %q", version, gotVersion)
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
		"SELECT COUNT(*) FROM project_tasks WHERE project_id = ? AND task_id = ? AND deleted = 0",
		projectID, taskID,
	).Scan(&count); err != nil {
		t.Fatalf("посчитать связи: %v", err)
	}
	if count != 1 {
		t.Fatalf("связей = %d, ожидается 1", count)
	}

	if err := r.LinkTask(projectID, taskID); !errors.Is(err, ErrTaskAlreadyLinked) {
		t.Fatalf("повторный LinkTask: err = %v, ожидается ErrTaskAlreadyLinked", err)
	}
}

func TestLinkTaskValidation(t *testing.T) {
	t.Run("несуществующий проект", func(t *testing.T) {
		r, db := newRepo(t)
		taskID := seedTask(t, db, 0, 0, false)

		if err := r.LinkTask(999, taskID); !errors.Is(err, ErrProjectNotFound) {
			t.Fatalf("err = %v, ожидается ErrProjectNotFound", err)
		}
	})

	t.Run("несуществующая задача", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := createProject(t, r, "проект")

		if err := r.LinkTask(projectID, 999); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("err = %v, ожидается ErrTaskNotFound", err)
		}
		if countProjectTaskLinks(t, db, projectID) != 0 {
			t.Fatal("связь создана для несуществующей задачи")
		}
	})

	t.Run("удалённая задача", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := createProject(t, r, "проект")
		taskID := seedTask(t, db, 0, 0, true)

		if err := r.LinkTask(projectID, taskID); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("err = %v, ожидается ErrTaskNotFound", err)
		}
		if countProjectTaskLinks(t, db, projectID) != 0 {
			t.Fatal("связь создана для удалённой задачи")
		}
	})

	t.Run("задача уже привязана к этому проекту", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := createProject(t, r, "проект")
		taskID := seedTask(t, db, 0, 0, false)
		if err := r.LinkTask(projectID, taskID); err != nil {
			t.Fatalf("первый LinkTask: %v", err)
		}

		if err := r.LinkTask(projectID, taskID); !errors.Is(err, ErrTaskAlreadyLinked) {
			t.Fatalf("err = %v, ожидается ErrTaskAlreadyLinked", err)
		}
		if countProjectTaskLinks(t, db, projectID) != 1 {
			t.Fatalf("связей = %d, ожидается 1", countProjectTaskLinks(t, db, projectID))
		}
	})

	t.Run("задача привязана к другому проекту", func(t *testing.T) {
		r, db := newRepo(t)
		p1 := createProject(t, r, "p1")
		p2 := createProject(t, r, "p2")
		taskID := seedTask(t, db, 0, 0, false)
		if err := r.LinkTask(p2, taskID); err != nil {
			t.Fatalf("LinkTask p2: %v", err)
		}

		if err := r.LinkTask(p1, taskID); !errors.Is(err, ErrTaskInAnotherProject) {
			t.Fatalf("err = %v, ожидается ErrTaskInAnotherProject", err)
		}
		if !isTaskLinkedToProject(t, db, p2, taskID) {
			t.Fatal("связь задачи с другим проектом потеряна")
		}
		if countProjectTaskLinks(t, db, p1) != 0 {
			t.Fatalf("связей p1 = %d, ожидается 0", countProjectTaskLinks(t, db, p1))
		}
	})
}

func TestLinkTaskClosedDBReturnsError(t *testing.T) {
	db := testdb.New(t)
	r := New(db)
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if err := r.LinkTask(1, 1); err == nil {
		t.Fatal("LinkTask на закрытой БД не вернул ошибку")
	}
}

func createSearchProject(t *testing.T, r *ProjectsRepository, name, description string) int64 {
	t.Helper()

	in := model.CreateProjectInput{
		Name:        name,
		Description: description,
		IconID:      "minecraft:chest",
		Priority:    1,
	}
	if err := r.Create(&in); err != nil {
		t.Fatalf("Create проекта %q: %v", name, err)
	}
	return in.ID
}

func searchProjectNames(items []*model.Project) []string {
	out := make([]string, 0, len(items))
	for _, p := range items {
		out = append(out, p.Name)
	}
	return out
}

func TestProjectsSearchFields(t *testing.T) {
	r, _ := newRepo(t)

	createSearchProject(t, r, "Стройка", "обычное описание")
	byDescription := createSearchProject(t, r, "Добыча", "МАРКЕР поиска")

	t.Run("имя", func(t *testing.T) {
		items, err := r.Search("стройка")
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		got := searchProjectNames(items)
		if len(got) != 1 || got[0] != "Стройка" {
			t.Fatalf("имена = %v, ожидается [Стройка]", got)
		}
	})

	t.Run("описание", func(t *testing.T) {
		items, err := r.Search("маркер")
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if len(items) != 1 || items[0].ID != byDescription {
			t.Fatalf("результаты = %v, ожидается проект %d", items, byDescription)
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
		createSearchProject(t, r, "Alpha_Beta", "")
		createSearchProject(t, r, "AlphaXBeta", "")
		createSearchProject(t, r, "Alpha  Beta", "")

		items, err := r.Search("a_b")
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		got := searchProjectNames(items)
		if len(got) != 1 || got[0] != "Alpha_Beta" {
			t.Fatalf("имена = %v, ожидается [Alpha_Beta]", got)
		}

		items, err = r.Search("Alpha Beta")
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if len(items) != 0 {
			t.Fatalf("Search = %v, ожидается пустой (пробелы не нормализуются)", searchProjectNames(items))
		}
	})
}

func TestProjectsSearchCaseInsensitive(t *testing.T) {
	r, _ := newRepo(t)

	createSearchProject(t, r, "Alpha_Project", "")
	createSearchProject(t, r, "Стройка", "")

	cases := []struct {
		name  string
		query string
		want  string
	}{
		{"ASCII: запрос в нижнем регистре", "alpha", "Alpha_Project"},
		{"ASCII: запрос в верхнем регистре", "ALPHA_PROJECT", "Alpha_Project"},
		{"кириллица: запрос в нижнем регистре", "стройка", "Стройка"},
		{"кириллица: запрос в верхнем регистре", "СТРОЙКА", "Стройка"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, err := r.Search(tc.query)
			if err != nil {
				t.Fatalf("Search: %v", err)
			}
			got := searchProjectNames(items)
			if len(got) != 1 || got[0] != tc.want {
				t.Fatalf("имена = %v, ожидается [%s]", got, tc.want)
			}
		})
	}
}

func TestProjectsSearchSortedByID(t *testing.T) {
	r, _ := newRepo(t)

	first := createSearchProject(t, r, "Общий A", "")
	second := createSearchProject(t, r, "Общий B", "")
	third := createSearchProject(t, r, "Общий C", "")

	items, err := r.Search("общий")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	want := []int64{first, second, third}
	if len(items) != len(want) {
		t.Fatalf("len(items) = %d, ожидается %d", len(items), len(want))
	}
	for i, id := range want {
		if items[i].ID != id {
			t.Fatalf("items[%d].ID = %d, ожидается %d", i, items[i].ID, id)
		}
	}
}

func TestProjectsSearchNoLimit(t *testing.T) {
	r, _ := newRepo(t)

	for i := 0; i < 150; i++ {
		createSearchProject(t, r, fmt.Sprintf("Массовый %03d", i), "")
	}
	createSearchProject(t, r, "Посторонний", "")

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

func TestListPagedAndSearchReturnErrorOnClosedDB(t *testing.T) {
	t.Run("ListPaged", func(t *testing.T) {
		db := testdb.New(t)
		r := New(db)
		if err := db.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if _, err := r.ListPaged(10, 0, "запрос"); err == nil {
			t.Fatal("ListPaged на закрытой БД не вернул ошибку")
		}
	})

	t.Run("Search", func(t *testing.T) {
		db := testdb.New(t)
		r := New(db)
		if err := db.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if _, err := r.Search("запрос"); err == nil {
			t.Fatal("Search на закрытой БД не вернул ошибку")
		}
	})
}

func ptr[T any](v T) *T { return &v }

func countProjectTaskLinks(t *testing.T, db *sql.DB, projectID int64) int {
	t.Helper()

	var count int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM project_tasks WHERE project_id = ? AND deleted = 0",
		projectID,
	).Scan(&count); err != nil {
		t.Fatalf("посчитать связи проекта: %v", err)
	}
	return count
}

func isTaskLinkedToProject(t *testing.T, db *sql.DB, projectID, taskID int64) bool {
	t.Helper()

	var count int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM project_tasks WHERE project_id = ? AND task_id = ? AND deleted = 0",
		projectID, taskID,
	).Scan(&count); err != nil {
		t.Fatalf("проверить связь задачи: %v", err)
	}
	return count > 0
}

func TestUpdatePartialFields(t *testing.T) {
	r, db := newRepo(t)
	id := createProject(t, r, "проект")
	if _, err := db.Exec(
		"UPDATE projects SET updated_at = '2000-01-01T00:00:00Z' WHERE id = ?", id,
	); err != nil {
		t.Fatalf("выставить старое updated_at: %v", err)
	}

	updated, err := r.Update(id, model.UpdateProjectInput{Description: ptr("новое описание")})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !updated {
		t.Fatal("Update вернул false для существующего проекта")
	}

	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "проект" || got.Description != "новое описание" ||
		got.IconID != "minecraft:chest" || got.Priority != 1 {
		t.Fatalf("получено %+v", *got)
	}
	if got.UpdatedAt.IsZero() || got.UpdatedAt.Year() == 2000 {
		t.Fatalf("updated_at не обновился: %v", got.UpdatedAt)
	}
}

func TestUpdateNoFields(t *testing.T) {
	r, _ := newRepo(t)
	id := createProject(t, r, "проект")

	if _, err := r.Update(id, model.UpdateProjectInput{}); !errors.Is(err, ErrNoUpdateFields) {
		t.Fatalf("err = %v, ожидается ErrNoUpdateFields", err)
	}
}

func TestUpdateNotFound(t *testing.T) {
	r, _ := newRepo(t)

	updated, err := r.Update(999, model.UpdateProjectInput{Name: ptr("x")})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated {
		t.Fatal("Update вернул true для несуществующего проекта")
	}
}

func TestReplaceTasks(t *testing.T) {
	t.Run("привязка и замена набора", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := createProject(t, r, "проект")
		a := seedTask(t, db, 0, 0, false)
		b := seedTask(t, db, 3, 10, false)
		c := seedTask(t, db, 1, 10, false)

		if err := r.ReplaceTasks(projectID, []int64{a, b}); err != nil {
			t.Fatalf("ReplaceTasks [a,b]: %v", err)
		}
		if countProjectTaskLinks(t, db, projectID) != 2 {
			t.Fatalf("связей = %d, ожидается 2", countProjectTaskLinks(t, db, projectID))
		}

		if err := r.ReplaceTasks(projectID, []int64{b, c}); err != nil {
			t.Fatalf("ReplaceTasks [b,c]: %v", err)
		}
		if countProjectTaskLinks(t, db, projectID) != 2 {
			t.Fatalf("связей = %d, ожидается 2", countProjectTaskLinks(t, db, projectID))
		}
		if isTaskLinkedToProject(t, db, projectID, a) {
			t.Fatal("задача a осталась привязанной")
		}
		if !isTaskLinkedToProject(t, db, projectID, b) || !isTaskLinkedToProject(t, db, projectID, c) {
			t.Fatal("задачи b и c должны быть привязаны")
		}

		got, err := r.GetByID(projectID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.TaskCount != 2 || got.ProgressPercent != 20 {
			t.Fatalf("агрегаты = %d/%d, ожидается 2/20", got.TaskCount, got.ProgressPercent)
		}
	})

	t.Run("пустой набор отвязывает все", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := createProject(t, r, "проект")
		taskID := seedTask(t, db, 0, 0, false)
		if err := r.ReplaceTasks(projectID, []int64{taskID}); err != nil {
			t.Fatalf("ReplaceTasks: %v", err)
		}

		if err := r.ReplaceTasks(projectID, []int64{}); err != nil {
			t.Fatalf("ReplaceTasks []: %v", err)
		}
		if countProjectTaskLinks(t, db, projectID) != 0 {
			t.Fatalf("связей = %d, ожидается 0", countProjectTaskLinks(t, db, projectID))
		}
		got, err := r.GetByID(projectID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.TaskCount != 0 {
			t.Fatalf("TaskCount = %d, ожидается 0", got.TaskCount)
		}
	})

	t.Run("идемпотентность и обновление updated_at", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := createProject(t, r, "проект")
		taskID := seedTask(t, db, 0, 0, false)
		if err := r.ReplaceTasks(projectID, []int64{taskID}); err != nil {
			t.Fatalf("первый ReplaceTasks: %v", err)
		}
		if _, err := db.Exec(
			"UPDATE projects SET updated_at = '2000-01-01T00:00:00Z' WHERE id = ?", projectID,
		); err != nil {
			t.Fatalf("выставить старое updated_at: %v", err)
		}

		if err := r.ReplaceTasks(projectID, []int64{taskID}); err != nil {
			t.Fatalf("повторный ReplaceTasks: %v", err)
		}
		if countProjectTaskLinks(t, db, projectID) != 1 {
			t.Fatalf("связей = %d, ожидается 1", countProjectTaskLinks(t, db, projectID))
		}
		got, err := r.GetByID(projectID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.UpdatedAt.IsZero() || got.UpdatedAt.Year() == 2000 {
			t.Fatalf("updated_at не обновился: %v", got.UpdatedAt)
		}
	})

	t.Run("неизвестная задача откатывает изменения", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := createProject(t, r, "проект")
		a := seedTask(t, db, 0, 0, false)
		b := seedTask(t, db, 0, 0, false)
		linkTaskToProject(t, db, projectID, a)
		if _, err := db.Exec(
			"UPDATE projects SET updated_at = '2000-01-01T00:00:00Z' WHERE id = ?", projectID,
		); err != nil {
			t.Fatalf("выставить старое updated_at: %v", err)
		}

		err := r.ReplaceTasks(projectID, []int64{b, 999})
		if !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("err = %v, ожидается ErrTaskNotFound", err)
		}
		if !isTaskLinkedToProject(t, db, projectID, a) || countProjectTaskLinks(t, db, projectID) != 1 {
			t.Fatal("связи проекта изменились после ошибки")
		}
		got, err := r.GetByID(projectID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.UpdatedAt.Year() != 2000 {
			t.Fatalf("updated_at изменился после отката: %v", got.UpdatedAt)
		}
	})

	t.Run("удалённая задача", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := createProject(t, r, "проект")
		deleted := seedTask(t, db, 0, 0, true)

		if err := r.ReplaceTasks(projectID, []int64{deleted}); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("err = %v, ожидается ErrTaskNotFound", err)
		}
	})

	t.Run("задача другого проекта", func(t *testing.T) {
		r, db := newRepo(t)
		p1 := createProject(t, r, "p1")
		p2 := createProject(t, r, "p2")
		a := seedTask(t, db, 0, 0, false)
		foreign := seedTask(t, db, 0, 0, false)
		linkTaskToProject(t, db, p1, a)
		linkTaskToProject(t, db, p2, foreign)

		err := r.ReplaceTasks(p1, []int64{a, foreign})
		if !errors.Is(err, ErrTaskInAnotherProject) {
			t.Fatalf("err = %v, ожидается ErrTaskInAnotherProject", err)
		}
		if !isTaskLinkedToProject(t, db, p1, a) || countProjectTaskLinks(t, db, p1) != 1 {
			t.Fatal("связи первого проекта изменились после ошибки")
		}
		if !isTaskLinkedToProject(t, db, p2, foreign) {
			t.Fatal("связь задачи с другим проектом была потеряна")
		}
	})

	t.Run("несуществующий проект", func(t *testing.T) {
		r, _ := newRepo(t)

		if err := r.ReplaceTasks(999, []int64{}); !errors.Is(err, ErrProjectNotFound) {
			t.Fatalf("err = %v, ожидается ErrProjectNotFound", err)
		}
	})
}

func TestGetByIDWithVersion(t *testing.T) {
	r, db := newRepo(t)
	projectID := createProject(t, r, "проект")
	taskID := seedTask(t, db, 0, 0, false)

	first, version, err := r.GetByIDWithVersion(projectID)
	if err != nil {
		t.Fatalf("GetByIDWithVersion: %v", err)
	}
	if first.ID != projectID || version == "" {
		t.Fatalf("проект = %+v, версия = %q", *first, version)
	}

	if _, err := r.Update(projectID, model.UpdateProjectInput{Name: ptr("новое имя")}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	_, afterUpdate, err := r.GetByIDWithVersion(projectID)
	if err != nil {
		t.Fatalf("GetByIDWithVersion после Update: %v", err)
	}
	if afterUpdate == version || afterUpdate == "" {
		t.Fatalf("версия не изменилась после Update: %q", afterUpdate)
	}

	if err := r.LinkTask(projectID, taskID); err != nil {
		t.Fatalf("LinkTask: %v", err)
	}
	_, afterLink, err := r.GetByIDWithVersion(projectID)
	if err != nil {
		t.Fatalf("GetByIDWithVersion после LinkTask: %v", err)
	}
	if afterLink == afterUpdate || afterLink == "" {
		t.Fatalf("версия не изменилась после LinkTask: %q", afterLink)
	}

	if _, _, err := r.GetByIDWithVersion(999); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("err = %v, ожидается sql.ErrNoRows", err)
	}
}

func TestSaveCombinedAtomic(t *testing.T) {
	t.Run("поля и задачи одной операцией", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := createProject(t, r, "проект")
		a := seedTask(t, db, 0, 0, false)
		b := seedTask(t, db, 0, 0, false)
		if err := r.LinkTask(projectID, a); err != nil {
			t.Fatalf("LinkTask: %v", err)
		}
		setOldUpdatedAt(t, db, projectID)
		_, before, err := r.GetByIDWithVersion(projectID)
		if err != nil {
			t.Fatalf("GetByIDWithVersion: %v", err)
		}

		got, version, err := r.Save(
			projectID,
			model.UpdateProjectInput{Name: ptr("обновлён"), Priority: ptr(3)},
			&[]int64{b},
			before,
		)
		if err != nil {
			t.Fatalf("Save: %v", err)
		}
		if got.Name != "обновлён" || got.Priority != 3 || got.TaskCount != 1 {
			t.Fatalf("проект = %+v", *got)
		}
		if version == "" || version == before {
			t.Fatalf("версия = %q, была %q", version, before)
		}
		if got.UpdatedAt.Year() == 2000 {
			t.Fatalf("updated_at не обновлён: %v", got.UpdatedAt)
		}
		ids := projectTaskIDs(t, db, projectID)
		if len(ids) != 1 || ids[0] != b {
			t.Fatalf("связи = %v, ожидается [%d]", ids, b)
		}
	})

	t.Run("устаревшая версия не меняет данные", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := createProject(t, r, "проект")
		a := seedTask(t, db, 0, 0, false)
		if err := r.LinkTask(projectID, a); err != nil {
			t.Fatalf("LinkTask: %v", err)
		}
		_, version, err := r.GetByIDWithVersion(projectID)
		if err != nil {
			t.Fatalf("GetByIDWithVersion: %v", err)
		}
		if _, _, err := r.Save(
			projectID,
			model.UpdateProjectInput{Name: ptr("первое")},
			&[]int64{a},
			version,
		); err != nil {
			t.Fatalf("первый Save: %v", err)
		}
		setOldUpdatedAt(t, db, projectID)
		before := projectTaskIDs(t, db, projectID)
		_, _, err = r.Save(
			projectID,
			model.UpdateProjectInput{Name: ptr("второе")},
			&[]int64{},
			version,
		)
		if !errors.Is(err, ErrVersionConflict) {
			t.Fatalf("err = %v, ожидается ErrVersionConflict", err)
		}
		got, _, err := r.GetByIDWithVersion(projectID)
		if err != nil {
			t.Fatalf("GetByIDWithVersion: %v", err)
		}
		if got.Name != "первое" || got.UpdatedAt.Year() != 2000 {
			t.Fatalf("проект изменился: %+v", *got)
		}
		after := projectTaskIDs(t, db, projectID)
		if len(after) != len(before) || after[0] != before[0] {
			t.Fatalf("связи изменились: было %v, стало %v", before, after)
		}
	})

	t.Run("ошибка задачи откатывает поля и связи", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := createProject(t, r, "проект")
		a := seedTask(t, db, 0, 0, false)
		if err := r.LinkTask(projectID, a); err != nil {
			t.Fatalf("LinkTask: %v", err)
		}
		setOldUpdatedAt(t, db, projectID)
		_, version, err := r.GetByIDWithVersion(projectID)
		if err != nil {
			t.Fatalf("GetByIDWithVersion: %v", err)
		}
		_, _, err = r.Save(
			projectID,
			model.UpdateProjectInput{Name: ptr("не должно сохраниться")},
			&[]int64{a, 999},
			version,
		)
		if !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("err = %v, ожидается ErrTaskNotFound", err)
		}
		got, _, err := r.GetByIDWithVersion(projectID)
		if err != nil {
			t.Fatalf("GetByIDWithVersion: %v", err)
		}
		if got.Name != "проект" || got.UpdatedAt.Year() != 2000 {
			t.Fatalf("проект изменился после отката: %+v", *got)
		}
		ids := projectTaskIDs(t, db, projectID)
		if len(ids) != 1 || ids[0] != a {
			t.Fatalf("связи изменились после отката: %v", ids)
		}
	})

	t.Run("дубликат задачи даёт конкурентный конфликт", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := createProject(t, r, "проект")
		a := seedTask(t, db, 0, 0, false)
		_, _, err := r.Save(projectID, model.UpdateProjectInput{}, &[]int64{a, a}, "")
		if !errors.Is(err, ErrConcurrentUpdate) {
			t.Fatalf("err = %v, ожидается ErrConcurrentUpdate", err)
		}
		if ids := projectTaskIDs(t, db, projectID); len(ids) != 0 {
			t.Fatalf("связи после отката = %v, ожидается пусто", ids)
		}
	})
}

func TestLinkTaskTouchesUpdatedAt(t *testing.T) {
	r, db := newRepo(t)
	projectID := createProject(t, r, "проект")
	taskID := seedTask(t, db, 0, 0, false)
	setOldUpdatedAt(t, db, projectID)

	if err := r.LinkTask(projectID, taskID); err != nil {
		t.Fatalf("LinkTask: %v", err)
	}
	got, _, err := r.GetByIDWithVersion(projectID)
	if err != nil {
		t.Fatalf("GetByIDWithVersion: %v", err)
	}
	if got.UpdatedAt.IsZero() || got.UpdatedAt.Year() == 2000 {
		t.Fatalf("updated_at не обновлён: %v", got.UpdatedAt)
	}

	setOldUpdatedAt(t, db, projectID)
	if err := r.LinkTask(projectID, taskID); err == nil {
		t.Fatal("повторный LinkTask не вернул ошибку")
	}
	got, _, err = r.GetByIDWithVersion(projectID)
	if err != nil {
		t.Fatalf("GetByIDWithVersion: %v", err)
	}
	if got.UpdatedAt.Year() != 2000 {
		t.Fatalf("updated_at изменился при ошибке: %v", got.UpdatedAt)
	}
}

func TestConcurrentBusyMapsToConflict(t *testing.T) {
	setShortRetryBudgets(t, 40*time.Millisecond, 40*time.Millisecond)
	r, db := newFileRepoWithBusyTimeout(t, 50)
	projectID := createProject(t, r, "проект")
	taskID := seedTask(t, db, 0, 0, false)

	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("Conn: %v", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(context.Background(), "BEGIN IMMEDIATE"); err != nil {
		t.Fatalf("BEGIN IMMEDIATE: %v", err)
	}
	if err := r.LinkTask(projectID, taskID); !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("LinkTask err = %v, ожидается ErrConcurrentUpdate", err)
	}
	if _, _, err := r.Save(projectID, model.UpdateProjectInput{Name: ptr("x")}, nil, ""); !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("Save err = %v, ожидается ErrConcurrentUpdate", err)
	}
	if _, err := conn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("ROLLBACK: %v", err)
	}
}

func busyDSN(path string, timeoutMS int) string {
	values := url.Values{}
	values.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", timeoutMS))
	return path + "?" + values.Encode()
}

func openFileDBWithBusy(t *testing.T, path string, timeoutMS int) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", busyDSN(path, timeoutMS))
	if err != nil {
		t.Fatalf("открыть файловую sqlite: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	applyTestMigrations(t, db)
	return db
}

func TestOperationsPreservePoolBusyTimeout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "projects_busy.db")
	db := openFileDBWithBusy(t, path, 5000)
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	r := New(db)

	projectID := createProject(t, r, "проект")
	taskID := seedTask(t, db, 0, 0, false)
	if err := r.LinkTask(projectID, taskID); err != nil {
		t.Fatalf("LinkTask: %v", err)
	}
	if _, err := r.GetByID(projectID); err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if _, _, err := r.Save(projectID, model.UpdateProjectInput{Name: ptr("новое")}, nil, ""); err != nil {
		t.Fatalf("Save: %v", err)
	}

	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("Conn: %v", err)
	}
	defer conn.Close()
	var timeout int
	if err := conn.QueryRowContext(context.Background(), "PRAGMA busy_timeout").Scan(&timeout); err != nil {
		t.Fatalf("PRAGMA busy_timeout: %v", err)
	}
	if timeout != 5000 {
		t.Fatalf("busy_timeout = %d, ожидается 5000", timeout)
	}
}

func TestShortDSNBusyTimeoutMapsToConflict(t *testing.T) {
	setShortRetryBudgets(t, 40*time.Millisecond, 40*time.Millisecond)
	path := filepath.Join(t.TempDir(), "projects_short_busy.db")
	db := openFileDBWithBusy(t, path, 50)
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	r := New(db)

	projectID := createProject(t, r, "проект")
	taskID := seedTask(t, db, 0, 0, false)

	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("Conn: %v", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(context.Background(), "BEGIN IMMEDIATE"); err != nil {
		t.Fatalf("BEGIN IMMEDIATE: %v", err)
	}
	defer func() {
		_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
	}()

	if err := r.LinkTask(projectID, taskID); !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("LinkTask err = %v, ожидается ErrConcurrentUpdate", err)
	}
	if _, _, err := r.Save(projectID, model.UpdateProjectInput{Name: ptr("x")}, nil, ""); !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("Save err = %v, ожидается ErrConcurrentUpdate", err)
	}
}

func TestConcurrentDetachDoesNotResurrectTask(t *testing.T) {
	r, db := newFileRepoWithBusyTimeout(t, 5000)
	projectID := createProject(t, r, "проект")
	a := seedTask(t, db, 0, 0, false)
	b := seedTask(t, db, 0, 0, false)
	if err := r.ReplaceTasks(projectID, []int64{a, b}); err != nil {
		t.Fatalf("ReplaceTasks: %v", err)
	}
	_, version, err := r.GetByIDWithVersion(projectID)
	if err != nil {
		t.Fatalf("GetByIDWithVersion: %v", err)
	}

	start := make(chan struct{})
	type result struct {
		ids []int64
		err error
	}
	results := make(chan result, 2)
	var wg sync.WaitGroup
	run := func(ids []int64) {
		defer wg.Done()
		<-start
		_, _, err := r.Save(projectID, model.UpdateProjectInput{}, &ids, version)
		results <- result{ids: ids, err: err}
	}
	wg.Add(2)
	go run([]int64{b})
	go run([]int64{a})
	close(start)
	wg.Wait()
	close(results)

	successes := 0
	conflicts := 0
	var winner []int64
	failures := make([]string, 0)
	for res := range results {
		switch {
		case res.err == nil:
			successes++
			winner = res.ids
		case errors.Is(res.err, ErrVersionConflict), errors.Is(res.err, ErrConcurrentUpdate):
			conflicts++
			failures = append(failures, res.err.Error())
		default:
			t.Fatalf("неожиданная ошибка конкурентной отвязки: %v", res.err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("успехов = %d, конфликтов = %d, ожидается 1 и 1 (ошибки: %v)", successes, conflicts, failures)
	}
	final := projectTaskIDs(t, db, projectID)
	if len(final) != 1 || final[0] != winner[0] {
		t.Fatalf("итоговые связи = %v, ожидается %v", final, winner)
	}
}
