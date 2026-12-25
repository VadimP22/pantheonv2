package projects

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"backend/internal/testdb"
	model "backend/model/projects"
	repo "backend/repository/projects"
)

func ptr[T any](v T) *T { return &v }

func newService(t *testing.T) *ProjectsService {
	t.Helper()
	return New(repo.New(testdb.New(t)))
}

func testBusyDSN(path string, timeoutMS int) string {
	values := url.Values{}
	values.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", timeoutMS))
	return path + "?" + values.Encode()
}

func newFileServiceWithBusyTimeout(t *testing.T, timeoutMS int) (*ProjectsService, *sql.DB) {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "projects.db")
	db, err := sql.Open("sqlite", testBusyDSN(dbPath, timeoutMS))
	if err != nil {
		t.Fatalf("открыть файловую sqlite: %v", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	t.Cleanup(func() {
		_ = db.Close()
	})
	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		t.Fatalf("драйвер миграций: %v", err)
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("не удалось определить путь тестового файла")
	}
	abs, err := filepath.Abs(filepath.Join(filepath.Dir(file), "..", "..", "migrations"))
	if err != nil {
		t.Fatalf("абсолютный путь миграций: %v", err)
	}
	m, err := migrate.NewWithDatabaseInstance("file://"+filepath.ToSlash(abs), "sqlite", driver)
	if err != nil {
		t.Fatalf("инициализация миграций: %v", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("применение миграций: %v", err)
	}
	return New(repo.New(db)), db
}

func seedTask(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	res, err := db.Exec("INSERT INTO tasks (name, icon_item_name) VALUES ('t', 'minecraft:stick')")
	if err != nil {
		t.Fatalf("засеять задачу: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id задачи: %v", err)
	}
	return id
}

func TestCreateValidation(t *testing.T) {
	svc := newService(t)

	tests := []struct {
		name string
		in   model.CreateProjectInput
	}{
		{name: "пустое имя", in: model.CreateProjectInput{Name: "", Priority: 1}},
		{name: "priority = 0", in: model.CreateProjectInput{Name: "x", Priority: 0}},
		{name: "priority > 3", in: model.CreateProjectInput{Name: "x", Priority: 4}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.Create(tc.in); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Create: ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}
}

func TestCreateWhitespaceNameRejected(t *testing.T) {
	svc := newService(t)

	cases := []struct {
		name  string
		value string
	}{
		{"пробелы", "   "},
		{"табуляция", "\t"},
		{"перевод строки", "\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.Create(model.CreateProjectInput{Name: tc.value, Priority: 1}); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Create с пробельным именем: err = %v, ожидается ErrInvalidInput", err)
			}
		})
	}

	t.Run("имя с пробелами вокруг сохраняется без изменений", func(t *testing.T) {
		created, err := svc.Create(model.CreateProjectInput{Name: "  Проект  ", Priority: 1})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if created.Name != "  Проект  " {
			t.Fatalf("Name = %q, ожидается %q", created.Name, "  Проект  ")
		}
	})
}

func TestCreateWithVersionService(t *testing.T) {
	svc := newService(t)

	created, version, err := svc.CreateWithVersion(model.CreateProjectInput{
		Name:        "проект",
		Description: "d",
		IconID:      "minecraft:chest",
		Priority:    2,
	})
	if err != nil {
		t.Fatalf("CreateWithVersion: %v", err)
	}
	if created.ID == 0 || version == "" {
		t.Fatalf("проект = %+v, версия = %q", created, version)
	}
	_, fetchedVersion, err := svc.GetByIDWithVersion(created.ID)
	if err != nil {
		t.Fatalf("GetByIDWithVersion: %v", err)
	}
	if fetchedVersion != version {
		t.Fatalf("версия = %q, после чтения = %q", version, fetchedVersion)
	}
	if _, _, err := svc.CreateWithVersion(model.CreateProjectInput{Name: "", Priority: 1}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("err = %v, ожидается ErrInvalidInput", err)
	}
}

func TestCreateGetByID(t *testing.T) {
	svc := newService(t)

	created, err := svc.Create(model.CreateProjectInput{Name: "проект", Description: "d", IconID: "i", Priority: 2})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID < 1 {
		t.Fatalf("ID = %d, ожидается положительный", created.ID)
	}
	if created.UpdatedAt.IsZero() {
		t.Fatal("UpdatedAt пустой")
	}

	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "проект" || got.Priority != 2 || got.Description != "d" || got.IconID != "i" {
		t.Fatalf("GetByID = %+v, ожидается совпадение с входом", got)
	}
}

func TestGetByIDNotFound(t *testing.T) {
	svc := newService(t)

	if _, err := svc.GetByID(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ожидалась ErrNotFound, получено %v", err)
	}
}

func TestListPagedCountNormalize(t *testing.T) {
	svc := newService(t)

	for _, name := range []string{"Alpha", "Beta"} {
		if _, err := svc.Create(model.CreateProjectInput{Name: name, Priority: 1}); err != nil {
			t.Fatalf("Create %q: %v", name, err)
		}
	}

	page, err := svc.ListPaged(10, 0, "  alpha  ")
	if err != nil {
		t.Fatalf("ListPaged: %v", err)
	}
	if len(page) != 1 || page[0].Name != "Alpha" {
		t.Fatalf("ListPaged(\"  alpha  \") = %+v, ожидается [Alpha]", page)
	}

	if n, err := svc.Count("  ALPHA  "); err != nil || n != 1 {
		t.Fatalf("Count(\"  ALPHA  \") = %d (err=%v), ожидается 1", n, err)
	}
	if n, err := svc.Count(""); err != nil || n != 2 {
		t.Fatalf("Count(\"\") = %d (err=%v), ожидается 2", n, err)
	}

	empty, err := svc.ListPaged(10, 0, "нет-такого")
	if err != nil {
		t.Fatalf("ListPaged: %v", err)
	}
	if empty == nil {
		t.Fatal("ListPaged вернул nil, ожидался пустой не-nil слайс")
	}
	if len(empty) != 0 {
		t.Fatalf("ListPaged = %+v, ожидается пустой", empty)
	}
	if n, err := svc.Count("нет-такого"); err != nil || n != 0 {
		t.Fatalf("Count(\"нет-такого\") = %d (err=%v), ожидается 0", n, err)
	}

	secondPage, err := svc.ListPaged(1, 1, "")
	if err != nil {
		t.Fatalf("ListPaged: %v", err)
	}
	if len(secondPage) != 1 || secondPage[0].Name != "Beta" {
		t.Fatalf("ListPaged(1, 1) = %+v, ожидается [Beta]", secondPage)
	}
}

func TestListPagedWithTotalService(t *testing.T) {
	svc := newService(t)

	for _, name := range []string{"Alpha", "Beta", "Gamma"} {
		if _, err := svc.Create(model.CreateProjectInput{Name: name, Priority: 1}); err != nil {
			t.Fatalf("Create %q: %v", name, err)
		}
	}

	items, total, err := svc.ListPagedWithTotal(2, 0, "  alpha  ")
	if err != nil {
		t.Fatalf("ListPagedWithTotal: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].Name != "Alpha" {
		t.Fatalf("ListPagedWithTotal = items %+v, total %d, ожидается [Alpha] и 1", items, total)
	}

	items, total, err = svc.ListPagedWithTotal(2, 1, "")
	if err != nil {
		t.Fatalf("ListPagedWithTotal без фильтра: %v", err)
	}
	if total != 3 || len(items) != 2 || items[0].Name != "Beta" || items[1].Name != "Gamma" {
		t.Fatalf("ListPagedWithTotal = items %+v, total %d, ожидается [Beta Gamma] и 3", items, total)
	}
}

func TestLinkTaskDuplicate(t *testing.T) {
	db := testdb.New(t)
	svc := New(repo.New(db))

	p1, err := svc.Create(model.CreateProjectInput{Name: "p1", Priority: 1})
	if err != nil {
		t.Fatalf("Create p1: %v", err)
	}
	p2, err := svc.Create(model.CreateProjectInput{Name: "p2", Priority: 1})
	if err != nil {
		t.Fatalf("Create p2: %v", err)
	}
	taskID := seedTask(t, db)

	if err := svc.LinkTask(p1.ID, taskID); err != nil {
		t.Fatalf("первый LinkTask: %v", err)
	}
	if err := svc.LinkTask(p1.ID, taskID); !errors.Is(err, ErrInvalidInput) || !errors.Is(err, repo.ErrTaskAlreadyLinked) {
		t.Fatalf("повторный LinkTask: err = %v, ожидаются ErrInvalidInput и ErrTaskAlreadyLinked", err)
	}
	if err := svc.LinkTask(p2.ID, taskID); !errors.Is(err, ErrInvalidInput) || !errors.Is(err, repo.ErrTaskInAnotherProject) {
		t.Fatalf("LinkTask в другой проект: err = %v, ожидаются ErrInvalidInput и ErrTaskInAnotherProject", err)
	}
}

func TestLinkTaskValidation(t *testing.T) {
	t.Run("несуществующая задача", func(t *testing.T) {
		svc, _ := newServiceWithDB(t)
		created, err := svc.Create(model.CreateProjectInput{Name: "проект", Priority: 1})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		if err := svc.LinkTask(created.ID, 999); !errors.Is(err, ErrInvalidInput) || !errors.Is(err, repo.ErrTaskNotFound) {
			t.Fatalf("err = %v, ожидаются ErrInvalidInput и ErrTaskNotFound", err)
		}
		got, err := svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.TaskCount != 0 {
			t.Fatalf("TaskCount = %d, ожидается 0", got.TaskCount)
		}
	})

	t.Run("удалённая задача", func(t *testing.T) {
		svc, db := newServiceWithDB(t)
		created, err := svc.Create(model.CreateProjectInput{Name: "проект", Priority: 1})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		deleted := seedTaskWithCounts(t, db, 0, 0, true)

		if err := svc.LinkTask(created.ID, deleted); !errors.Is(err, ErrInvalidInput) || !errors.Is(err, repo.ErrTaskNotFound) {
			t.Fatalf("err = %v, ожидаются ErrInvalidInput и ErrTaskNotFound", err)
		}
		got, err := svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.TaskCount != 0 {
			t.Fatalf("TaskCount = %d, ожидается 0", got.TaskCount)
		}
	})

	t.Run("несуществующий проект", func(t *testing.T) {
		svc, db := newServiceWithDB(t)
		taskID := seedTaskWithCounts(t, db, 0, 0, false)

		if err := svc.LinkTask(999, taskID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err = %v, ожидается ErrNotFound", err)
		}
	})
}

func TestLinkTaskClosedDBReturnsPromptly(t *testing.T) {
	db := testdb.New(t)
	svc := New(repo.New(db))
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- svc.LinkTask(1, 1)
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("LinkTask на закрытой БД не вернул ошибку")
		}
		if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict) {
			t.Fatalf("err = %v, ожидается непредвиденная ошибка", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("LinkTask завис на закрытой БД")
	}
}

func TestSearchPropagatesResults(t *testing.T) {
	svc := newService(t)

	created, err := svc.Create(model.CreateProjectInput{
		Name: "Альфа", Description: "описание", IconID: "minecraft:chest", Priority: 2,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := svc.Create(model.CreateProjectInput{Name: "Бета", Priority: 1}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	items, err := svc.Search("альфа")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(items) != 1 || items[0].ID != created.ID || items[0].Name != "Альфа" ||
		items[0].Description != "описание" || items[0].IconID != "minecraft:chest" || items[0].Priority != 2 {
		t.Fatalf("Search = %+v, ожидается проект %+v", items, created)
	}

	trimmed, err := svc.Search("  альфа  ")
	if err != nil {
		t.Fatalf("Search с пробелами: %v", err)
	}
	if len(trimmed) != 1 || trimmed[0].ID != created.ID {
		t.Fatalf("Search(\"  альфа  \") = %+v, ожидается проект %d", trimmed, created.ID)
	}

	empty, err := svc.Search("нет-такого")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("Search = %+v, ожидается пустой не-nil слайс", empty)
	}
}

func TestSearchPropagatesRepositoryError(t *testing.T) {
	db := testdb.New(t)
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	svc := New(repo.New(db))

	if items, err := svc.Search("альфа"); err == nil || items != nil {
		t.Fatalf("Search = %+v (err=%v), ожидается ошибка репозитория", items, err)
	}
}

func newServiceWithDB(t *testing.T) (*ProjectsService, *sql.DB) {
	t.Helper()
	db := testdb.New(t)
	return New(repo.New(db)), db
}

func seedTaskWithCounts(t *testing.T, db *sql.DB, itemCount, targetItemCount int64, deleted bool) int64 {
	t.Helper()
	deletedFlag := 0
	if deleted {
		deletedFlag = 1
	}
	res, err := db.Exec(
		"INSERT INTO tasks (name, icon_item_name, item_count, target_item_count, deleted) VALUES ('t', 'minecraft:stick', ?, ?, ?)",
		itemCount, targetItemCount, deletedFlag,
	)
	if err != nil {
		t.Fatalf("засеять задачу: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id задачи: %v", err)
	}
	return id
}

func TestUpdateValidation(t *testing.T) {
	svc := newService(t)

	tests := []struct {
		name string
		in   model.UpdateProjectInput
	}{
		{"нет полей", model.UpdateProjectInput{}},
		{"пустое имя", model.UpdateProjectInput{Name: ptr("")}},
		{"priority = 0", model.UpdateProjectInput{Priority: ptr(0)}},
		{"priority > 3", model.UpdateProjectInput{Priority: ptr(4)}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.Update(1, tc.in); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Update: ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}
}

func TestUpdateWhitespaceNameRejected(t *testing.T) {
	svc := newService(t)
	created, err := svc.Create(model.CreateProjectInput{Name: "проект", Priority: 1})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if _, err := svc.Update(created.ID, model.UpdateProjectInput{Name: ptr("   ")}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Update с пробельным именем: err = %v, ожидается ErrInvalidInput", err)
	}
	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "проект" {
		t.Fatalf("Name = %q, ожидается исходное имя", got.Name)
	}
}

func TestUpdateClearsOptionalFields(t *testing.T) {
	svc := newService(t)
	created, err := svc.Create(model.CreateProjectInput{
		Name: "проект", Description: "d", IconID: "i", Priority: 2,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	updated, err := svc.Update(created.ID, model.UpdateProjectInput{
		Description: ptr(""), IconID: ptr(""),
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "проект" || updated.Priority != 2 || updated.Description != "" || updated.IconID != "" {
		t.Fatalf("Update = %+v, ожидается очистка description и icon_id", updated)
	}
}

func TestUpdatePartialAndAggregates(t *testing.T) {
	svc, db := newServiceWithDB(t)
	created, err := svc.Create(model.CreateProjectInput{
		Name: "проект", Description: "d", IconID: "i", Priority: 2,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	taskID := seedTaskWithCounts(t, db, 3, 10, false)
	if err := svc.LinkTask(created.ID, taskID); err != nil {
		t.Fatalf("LinkTask: %v", err)
	}

	updated, err := svc.Update(created.ID, model.UpdateProjectInput{Name: ptr("новое")})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "новое" || updated.Description != "d" || updated.IconID != "i" || updated.Priority != 2 {
		t.Fatalf("Update = %+v, ожидается частичное обновление", updated)
	}
	if updated.UpdatedAt.IsZero() {
		t.Fatal("UpdatedAt пустой")
	}
	if updated.TaskCount != 1 || updated.ProgressPercent != 30 {
		t.Fatalf("агрегаты = %d/%d, ожидается 1/30", updated.TaskCount, updated.ProgressPercent)
	}
}

func TestUpdateNotFound(t *testing.T) {
	svc := newService(t)

	if _, err := svc.Update(999, model.UpdateProjectInput{Name: ptr("x")}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, ожидается ErrNotFound", err)
	}
}

func TestReplaceTasks(t *testing.T) {
	t.Run("nil task_ids", func(t *testing.T) {
		svc := newService(t)
		if _, err := svc.ReplaceTasks(1, nil); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("err = %v, ожидается ErrInvalidInput", err)
		}
	})

	t.Run("пустой набор отвязывает все", func(t *testing.T) {
		svc, db := newServiceWithDB(t)
		created, err := svc.Create(model.CreateProjectInput{Name: "проект", Priority: 1})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		taskID := seedTaskWithCounts(t, db, 0, 0, false)
		if err := svc.LinkTask(created.ID, taskID); err != nil {
			t.Fatalf("LinkTask: %v", err)
		}

		updated, err := svc.ReplaceTasks(created.ID, []int64{})
		if err != nil {
			t.Fatalf("ReplaceTasks: %v", err)
		}
		if updated.TaskCount != 0 {
			t.Fatalf("TaskCount = %d, ожидается 0", updated.TaskCount)
		}
	})

	t.Run("привязка, дубликаты и идемпотентность", func(t *testing.T) {
		svc, db := newServiceWithDB(t)
		created, err := svc.Create(model.CreateProjectInput{Name: "проект", Priority: 1})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		a := seedTaskWithCounts(t, db, 0, 0, false)
		b := seedTaskWithCounts(t, db, 3, 10, false)

		updated, err := svc.ReplaceTasks(created.ID, []int64{a, b})
		if err != nil {
			t.Fatalf("ReplaceTasks: %v", err)
		}
		if updated.TaskCount != 2 || updated.ProgressPercent != 30 {
			t.Fatalf("агрегаты = %d/%d, ожидается 2/30", updated.TaskCount, updated.ProgressPercent)
		}

		if _, err := db.Exec(
			"UPDATE projects SET updated_at = '2000-01-01T00:00:00Z' WHERE id = ?", created.ID,
		); err != nil {
			t.Fatalf("выставить старое updated_at: %v", err)
		}
		updated, err = svc.ReplaceTasks(created.ID, []int64{a, a, b})
		if err != nil {
			t.Fatalf("повторный ReplaceTasks: %v", err)
		}
		if updated.TaskCount != 2 {
			t.Fatalf("TaskCount = %d, ожидается 2", updated.TaskCount)
		}
		if updated.UpdatedAt.IsZero() || updated.UpdatedAt.Year() == 2000 {
			t.Fatalf("UpdatedAt не обновился: %v", updated.UpdatedAt)
		}
	})

	t.Run("неизвестная задача", func(t *testing.T) {
		svc, db := newServiceWithDB(t)
		created, err := svc.Create(model.CreateProjectInput{Name: "проект", Priority: 1})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		a := seedTaskWithCounts(t, db, 0, 0, false)
		if err := svc.LinkTask(created.ID, a); err != nil {
			t.Fatalf("LinkTask: %v", err)
		}

		if _, err := svc.ReplaceTasks(created.ID, []int64{999}); !errors.Is(err, ErrInvalidInput) || !errors.Is(err, repo.ErrTaskNotFound) {
			t.Fatalf("err = %v, ожидаются ErrInvalidInput и ErrTaskNotFound", err)
		}
		got, err := svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.TaskCount != 1 {
			t.Fatalf("TaskCount = %d, связи должны сохраниться", got.TaskCount)
		}
	})

	t.Run("удалённая задача", func(t *testing.T) {
		svc, db := newServiceWithDB(t)
		created, err := svc.Create(model.CreateProjectInput{Name: "проект", Priority: 1})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		deleted := seedTaskWithCounts(t, db, 0, 0, true)

		if _, err := svc.ReplaceTasks(created.ID, []int64{deleted}); !errors.Is(err, ErrInvalidInput) || !errors.Is(err, repo.ErrTaskNotFound) {
			t.Fatalf("err = %v, ожидаются ErrInvalidInput и ErrTaskNotFound", err)
		}
	})

	t.Run("задача другого проекта", func(t *testing.T) {
		svc, db := newServiceWithDB(t)
		p1, err := svc.Create(model.CreateProjectInput{Name: "p1", Priority: 1})
		if err != nil {
			t.Fatalf("Create p1: %v", err)
		}
		p2, err := svc.Create(model.CreateProjectInput{Name: "p2", Priority: 1})
		if err != nil {
			t.Fatalf("Create p2: %v", err)
		}
		a := seedTaskWithCounts(t, db, 0, 0, false)
		foreign := seedTaskWithCounts(t, db, 0, 0, false)
		if err := svc.LinkTask(p1.ID, a); err != nil {
			t.Fatalf("LinkTask p1: %v", err)
		}
		if err := svc.LinkTask(p2.ID, foreign); err != nil {
			t.Fatalf("LinkTask p2: %v", err)
		}

		if _, err := svc.ReplaceTasks(p1.ID, []int64{a, foreign}); !errors.Is(err, ErrInvalidInput) || !errors.Is(err, repo.ErrTaskInAnotherProject) {
			t.Fatalf("err = %v, ожидаются ErrInvalidInput и ErrTaskInAnotherProject", err)
		}
		got1, err := svc.GetByID(p1.ID)
		if err != nil {
			t.Fatalf("GetByID p1: %v", err)
		}
		if got1.TaskCount != 1 {
			t.Fatalf("TaskCount p1 = %d, ожидается 1", got1.TaskCount)
		}
		got2, err := svc.GetByID(p2.ID)
		if err != nil {
			t.Fatalf("GetByID p2: %v", err)
		}
		if got2.TaskCount != 1 {
			t.Fatalf("TaskCount p2 = %d, ожидается 1", got2.TaskCount)
		}
	})

	t.Run("несуществующий проект", func(t *testing.T) {
		svc := newService(t)

		if _, err := svc.ReplaceTasks(999, []int64{}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err = %v, ожидается ErrNotFound", err)
		}
	})
}

func TestGetByIDWithVersionService(t *testing.T) {
	svc := newService(t)
	created, err := svc.Create(model.CreateProjectInput{Name: "проект", Priority: 1})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, version, err := svc.GetByIDWithVersion(created.ID)
	if err != nil {
		t.Fatalf("GetByIDWithVersion: %v", err)
	}
	if got.ID != created.ID || version == "" {
		t.Fatalf("проект = %+v, версия = %q", got, version)
	}
	if _, _, err := svc.GetByIDWithVersion(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, ожидается ErrNotFound", err)
	}
}

func TestSaveServiceValidationAndConflict(t *testing.T) {
	t.Run("strict expected_version при задачах", func(t *testing.T) {
		svc, db := newServiceWithDB(t)
		created, err := svc.Create(model.CreateProjectInput{Name: "проект", Priority: 1})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		a := seedTaskWithCounts(t, db, 0, 0, false)

		if _, _, err := svc.Save(created.ID, model.UpdateProjectInput{}, &[]int64{a}, nil); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("без версии err = %v, ожидается ErrInvalidInput", err)
		}
		empty := "   "
		if _, _, err := svc.Save(created.ID, model.UpdateProjectInput{}, &[]int64{a}, &empty); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("пустая версия err = %v, ожидается ErrInvalidInput", err)
		}
		var nilSlice []int64
		_, version, err := svc.GetByIDWithVersion(created.ID)
		if err != nil {
			t.Fatalf("GetByIDWithVersion: %v", err)
		}
		if _, _, err := svc.Save(created.ID, model.UpdateProjectInput{}, &nilSlice, &version); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("nil task_ids err = %v, ожидается ErrInvalidInput", err)
		}
	})

	t.Run("combined успех дедупликация и новая версия", func(t *testing.T) {
		svc, db := newServiceWithDB(t)
		created, err := svc.Create(model.CreateProjectInput{Name: "проект", Priority: 1})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		a := seedTaskWithCounts(t, db, 0, 0, false)
		b := seedTaskWithCounts(t, db, 0, 0, false)
		_, version, err := svc.GetByIDWithVersion(created.ID)
		if err != nil {
			t.Fatalf("GetByIDWithVersion: %v", err)
		}
		updated, next, err := svc.Save(
			created.ID,
			model.UpdateProjectInput{Name: ptr("новое")},
			&[]int64{b, a, b},
			&version,
		)
		if err != nil {
			t.Fatalf("Save: %v", err)
		}
		if updated.Name != "новое" || updated.TaskCount != 2 || next == version || next == "" {
			t.Fatalf("проект = %+v, версия = %q, была %q", updated, next, version)
		}
	})

	t.Run("устаревшая версия и откат задачи", func(t *testing.T) {
		svc, db := newServiceWithDB(t)
		created, err := svc.Create(model.CreateProjectInput{Name: "проект", Description: "d", Priority: 1})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		a := seedTaskWithCounts(t, db, 0, 0, false)
		_, version, err := svc.GetByIDWithVersion(created.ID)
		if err != nil {
			t.Fatalf("GetByIDWithVersion: %v", err)
		}
		if _, _, err := svc.Save(created.ID, model.UpdateProjectInput{Description: ptr("новое")}, &[]int64{a}, &version); err != nil {
			t.Fatalf("первый Save: %v", err)
		}
		if _, _, err := svc.Save(created.ID, model.UpdateProjectInput{Description: ptr("второе")}, &[]int64{}, &version); !errors.Is(err, ErrConflict) || !errors.Is(err, repo.ErrVersionConflict) {
			t.Fatalf("устаревшая версия err = %v, ожидаются ErrConflict и ErrVersionConflict", err)
		}
		_, currentVersion, err := svc.GetByIDWithVersion(created.ID)
		if err != nil {
			t.Fatalf("GetByIDWithVersion: %v", err)
		}
		if _, _, err := svc.Save(created.ID, model.UpdateProjectInput{Description: ptr("третье")}, &[]int64{999}, &currentVersion); !errors.Is(err, ErrInvalidInput) || !errors.Is(err, repo.ErrTaskNotFound) {
			t.Fatalf("неизвестная задача err = %v, ожидаются ErrInvalidInput и ErrTaskNotFound", err)
		}
		got, err := svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.Description != "новое" || got.TaskCount != 1 {
			t.Fatalf("состояние изменилось после ошибки: %+v", got)
		}
	})

	t.Run("пустой запрос", func(t *testing.T) {
		svc := newService(t)
		created, err := svc.Create(model.CreateProjectInput{Name: "проект", Priority: 1})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if _, _, err := svc.Save(created.ID, model.UpdateProjectInput{}, nil, nil); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("err = %v, ожидается ErrInvalidInput", err)
		}
	})
}

func TestLegacyConflictMapping(t *testing.T) {
	svc := &ProjectsService{repo: &errorProjectsRepository{err: fmt.Errorf("repo: %w", repo.ErrConcurrentUpdate)}}

	if _, err := svc.Update(1, model.UpdateProjectInput{Name: ptr("новое")}); !errors.Is(err, ErrConflict) || !errors.Is(err, repo.ErrConcurrentUpdate) {
		t.Fatalf("Update err = %v, ожидаются ErrConflict и ErrConcurrentUpdate", err)
	}
	if _, err := svc.ReplaceTasks(1, []int64{}); !errors.Is(err, ErrConflict) || !errors.Is(err, repo.ErrConcurrentUpdate) {
		t.Fatalf("ReplaceTasks err = %v, ожидаются ErrConflict и ErrConcurrentUpdate", err)
	}
	if err := svc.LinkTask(1, 1); !errors.Is(err, ErrConflict) || !errors.Is(err, repo.ErrConcurrentUpdate) {
		t.Fatalf("LinkTask err = %v, ожидаются ErrConflict и ErrConcurrentUpdate", err)
	}
}
