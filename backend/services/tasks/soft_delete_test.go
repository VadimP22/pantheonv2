package tasks

import (
	"errors"
	"testing"

	projmodel "backend/model/projects"
	model "backend/model/tasks"
)

func TestSoftDeleteTaskService(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)
	task, err := e.svc.Create(model.CreateTaskInput{
		Name:        "Задача",
		ItemID:      "minecraft:stick",
		StockpileID: ptr(sp),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	project, err := e.projects.Create(projmodel.CreateProjectInput{Name: "Проект", Priority: 1})
	if err != nil {
		t.Fatalf("Create project: %v", err)
	}
	if err := e.projects.LinkTask(project.ID, task.ID); err != nil {
		t.Fatalf("LinkTask: %v", err)
	}
	if _, err := e.db.Exec("INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", task.ID, int64(7)); err != nil {
		t.Fatalf("вставить участие: %v", err)
	}

	if err := e.svc.Delete(task.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := e.svc.GetByID(task.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetByID удалённой задачи: %v, ожидается ErrNotFound", err)
	}
	if err := e.svc.Delete(task.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("повторный Delete: %v, ожидается ErrNotFound", err)
	}
	page, err := e.svc.ListPage(10, 0, 7, false, nil, nil)
	if err != nil {
		t.Fatalf("ListPage: %v", err)
	}
	if len(page.Items) != 0 || page.TotalAll != 0 {
		t.Fatalf("удалённая задача в списке: %+v", page)
	}
	if found, err := e.svc.Search("Задача"); err != nil || len(found) != 0 {
		t.Fatalf("Search = %+v (err=%v), ожидается пусто", found, err)
	}

	var projectLinks, participants int
	if err := e.db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ? AND deleted = 1", task.ID).Scan(&projectLinks); err != nil {
		t.Fatalf("посчитать связи: %v", err)
	}
	if err := e.db.QueryRow("SELECT COUNT(*) FROM task_participants WHERE task_id = ? AND deleted = 1", task.ID).Scan(&participants); err != nil {
		t.Fatalf("посчитать участие: %v", err)
	}
	if projectLinks != 1 || participants != 1 {
		t.Fatalf("projectLinks=%d participants=%d, ожидается 1/1", projectLinks, participants)
	}
}

func TestSoftDeleteTaskDepositRecreatesResource(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)
	taskID := insertTaskRaw(t, e.db, 0, "minecraft:stick", ptr(sp), 0)
	if _, err := e.db.Exec("INSERT INTO stockpile_resources (stockpile_id, item_id, item_count, deleted) VALUES (?, 'minecraft:stick', 5, 1)", sp); err != nil {
		t.Fatalf("вставить удалённый ресурс: %v", err)
	}

	got, err := e.svc.Deposit(taskID, 2)
	if err != nil {
		t.Fatalf("Deposit: %v", err)
	}
	if got.ItemCount != 2 {
		t.Fatalf("ItemCount = %d, ожидается 2", got.ItemCount)
	}
	var total, active int
	var count int64
	if err := e.db.QueryRow("SELECT COUNT(*), COALESCE(SUM(CASE WHEN deleted = 0 THEN 1 ELSE 0 END), 0) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = 'minecraft:stick'", sp).Scan(&total, &active); err != nil {
		t.Fatalf("посчитать ресурсы: %v", err)
	}
	if err := e.db.QueryRow("SELECT item_count FROM stockpile_resources WHERE stockpile_id = ? AND item_id = 'minecraft:stick' AND deleted = 0", sp).Scan(&count); err != nil {
		t.Fatalf("прочитать активный ресурс: %v", err)
	}
	if total != 2 || active != 1 || count != 2 {
		t.Fatalf("total=%d active=%d count=%d, ожидается 2/1/2", total, active, count)
	}

	if _, err := e.db.Exec("UPDATE stockpiles SET deleted = 1 WHERE id = ?", sp); err != nil {
		t.Fatalf("мягко удалить склад: %v", err)
	}
	if _, err := e.svc.Deposit(taskID, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Deposit в удалённый склад: %v, ожидается ErrNotFound", err)
	}
	if _, err := e.svc.Update(taskID, model.UpdateTaskInput{StockpileID: ptr(sp)}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Update с удалённым складом: %v, ожидается ErrInvalidInput", err)
	}
}
