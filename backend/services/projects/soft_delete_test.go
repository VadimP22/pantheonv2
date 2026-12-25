package projects

import (
	"errors"
	"testing"

	model "backend/model/projects"
)

func TestSoftDeleteProjectService(t *testing.T) {
	svc, db := newServiceWithDB(t)
	created, err := svc.Create(model.CreateProjectInput{Name: "Проект", Priority: 1})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	taskID := seedTaskWithCounts(t, db, 0, 0, false)
	if err := svc.LinkTask(created.ID, taskID); err != nil {
		t.Fatalf("LinkTask: %v", err)
	}

	if err := svc.Delete(created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.GetByID(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetByID удалённого проекта: %v, ожидается ErrNotFound", err)
	}
	items, err := svc.ListPaged(10, 0, "")
	if err != nil || len(items) != 0 {
		t.Fatalf("ListPaged = %+v (err=%v), ожидается пусто", items, err)
	}
	if n, err := svc.Count(""); err != nil || n != 0 {
		t.Fatalf("Count = %d (err=%v), ожидается 0", n, err)
	}
	if found, err := svc.Search("Проект"); err != nil || len(found) != 0 {
		t.Fatalf("Search = %+v (err=%v), ожидается пусто", found, err)
	}
	if err := svc.Delete(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("повторный Delete: %v, ожидается ErrNotFound", err)
	}
	if err := svc.LinkTask(created.ID, taskID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("LinkTask к удалённому проекту: %v, ожидается ErrNotFound", err)
	}
}
