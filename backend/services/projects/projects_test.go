package projects

import (
	"database/sql"
	"errors"
	"testing"

	"backend/internal/testdb"
	model "backend/model/projects"
	repo "backend/repository/projects"
)

func ptr[T any](v T) *T { return &v }

func newService(t *testing.T) *ProjectsService {
	t.Helper()
	return New(repo.New(testdb.New(t)))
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

func TestCreateWhitespaceNameAccepted(t *testing.T) {
	svc := newService(t)

	if _, err := svc.Create(model.CreateProjectInput{Name: "   ", Priority: 1}); err != nil {
		t.Fatalf("Create с пробельным именем вернул ошибку: %v", err)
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
	if err := svc.LinkTask(p1.ID, taskID); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("повторный LinkTask: ожидалась ErrInvalidInput, получено %v", err)
	}
	if err := svc.LinkTask(p2.ID, taskID); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("LinkTask в другой проект: ожидалась ErrInvalidInput, получено %v", err)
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
