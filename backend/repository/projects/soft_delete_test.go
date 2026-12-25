package projects

import (
	"database/sql"
	"errors"
	"testing"
)

func TestSoftDeleteProjectRepository(t *testing.T) {
	r, db := newRepo(t)
	projectID := createProject(t, r, "Проект")
	taskID := seedTask(t, db, 0, 0, false)
	if err := r.LinkTask(projectID, taskID); err != nil {
		t.Fatalf("LinkTask: %v", err)
	}

	deleted, err := r.Delete(projectID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !deleted {
		t.Fatal("Delete вернул false")
	}
	if _, err := r.GetByID(projectID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetByID удалённого проекта: %v, ожидается sql.ErrNoRows", err)
	}
	items, err := r.ListPaged(10, 0, "")
	if err != nil {
		t.Fatalf("ListPaged: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("ListPaged вернул удалённые проекты: %+v", items)
	}
	if n, err := r.Count(""); err != nil || n != 0 {
		t.Fatalf("Count = %d (err=%v), ожидается 0", n, err)
	}
	page, total, err := r.ListPagedWithTotal(10, 0, "")
	if err != nil || len(page) != 0 || total != 0 {
		t.Fatalf("ListPagedWithTotal = %+v total=%d (err=%v), ожидается пусто", page, total, err)
	}
	if found, err := r.Search("Проект"); err != nil || len(found) != 0 {
		t.Fatalf("Search = %+v (err=%v), ожидается пусто", found, err)
	}
	if deleted, err := r.Delete(projectID); err != nil || deleted {
		t.Fatalf("повторный Delete: deleted=%v err=%v", deleted, err)
	}

	var projectDeleted, taskDeleted, linkCount, activeLinks int
	if err := db.QueryRow("SELECT deleted FROM projects WHERE id = ?", projectID).Scan(&projectDeleted); err != nil {
		t.Fatalf("прочитать проект: %v", err)
	}
	if err := db.QueryRow("SELECT deleted FROM tasks WHERE id = ?", taskID).Scan(&taskDeleted); err != nil {
		t.Fatalf("прочитать задачу: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*), COALESCE(SUM(CASE WHEN deleted = 0 THEN 1 ELSE 0 END), 0) FROM project_tasks WHERE project_id = ?", projectID).Scan(&linkCount, &activeLinks); err != nil {
		t.Fatalf("посчитать связи: %v", err)
	}
	if projectDeleted != 1 || taskDeleted != 0 || linkCount != 1 || activeLinks != 0 {
		t.Fatalf("projectDeleted=%d taskDeleted=%d linkCount=%d activeLinks=%d", projectDeleted, taskDeleted, linkCount, activeLinks)
	}

	second := createProject(t, r, "Второй")
	if err := r.LinkTask(second, taskID); err != nil {
		t.Fatalf("LinkTask после удаления старого проекта: %v", err)
	}
	if !isTaskLinkedToProject(t, db, second, taskID) {
		t.Fatal("задача не привязана к новому проекту")
	}
}

func TestSoftDeleteProjectAggregatesIgnoreInactive(t *testing.T) {
	r, db := newRepo(t)
	projectID := createProject(t, r, "Проект")
	activeTask := seedTask(t, db, 10, 100, false)
	deletedTask := seedTask(t, db, 50, 100, true)
	if err := r.LinkTask(projectID, activeTask); err != nil {
		t.Fatalf("LinkTask: %v", err)
	}
	if _, err := db.Exec("INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)", projectID, deletedTask); err != nil {
		t.Fatalf("вставить связь с удалённой задачей: %v", err)
	}

	got, err := r.GetByID(projectID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.TaskCount != 1 || got.ProgressPercent != 10 {
		t.Fatalf("агрегаты = %d/%d, ожидается 1/10", got.TaskCount, got.ProgressPercent)
	}

	if err := r.ReplaceTasks(projectID, []int64{activeTask}); err != nil {
		t.Fatalf("ReplaceTasks: %v", err)
	}
	var total, active int
	if err := db.QueryRow("SELECT COUNT(*), COALESCE(SUM(CASE WHEN deleted = 0 THEN 1 ELSE 0 END), 0) FROM project_tasks WHERE project_id = ?", projectID).Scan(&total, &active); err != nil {
		t.Fatalf("посчитать связи: %v", err)
	}
	if active != 1 {
		t.Fatalf("активных связей = %d, ожидается 1", active)
	}
	if total < 2 {
		t.Fatalf("историческая удалённая связь не сохранена: total=%d", total)
	}
}
