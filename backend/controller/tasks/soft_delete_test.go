package tasks

import (
	"net/http"
	"testing"

	"backend/dto"
	authmodel "backend/model/auth"
)

func TestSoftDeleteTaskController(t *testing.T) {
	mux, db := newTestMux(t)
	user := authmodel.User{ID: 1}
	projectRes, err := db.Exec("INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES ('Проект', '', '', 1, '')")
	if err != nil {
		t.Fatalf("создать проект: %v", err)
	}
	projectID, err := projectRes.LastInsertId()
	if err != nil {
		t.Fatalf("id проекта: %v", err)
	}
	activeID := insertTaskRow(t, db, "Активная")
	deletedID := insertTaskRow(t, db, "Удалённая")
	if _, err := db.Exec("UPDATE tasks SET deleted = 1 WHERE id = ?", deletedID); err != nil {
		t.Fatalf("мягко удалить задачу: %v", err)
	}
	if _, err := db.Exec("INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)", projectID, activeID); err != nil {
		t.Fatalf("связать активную задачу: %v", err)
	}
	if _, err := db.Exec("INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)", projectID, deletedID); err != nil {
		t.Fatalf("связать удалённую задачу: %v", err)
	}

	listRec := doAs(t, mux, user, http.MethodGet, "/api/tasks?project_id="+itoa(projectID), "")
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /api/tasks = %d: %s", listRec.Code, listRec.Body.String())
	}
	page := decode[dto.TaskPageDTO](t, listRec)
	if len(page.Items) != 1 || page.Items[0].ID != activeID || page.Total != 1 || page.TotalAll != 1 {
		t.Fatalf("page = %+v, ожидается только активная задача", page)
	}

	if rec := do(t, mux, http.MethodDelete, "/api/tasks/"+itoa(activeID), ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE активной задачи = %d", rec.Code)
	}
	if rec := do(t, mux, http.MethodGet, "/api/tasks/"+itoa(activeID), ""); rec.Code != http.StatusNotFound {
		t.Fatalf("GET удалённой задачи = %d, ожидается 404", rec.Code)
	}
	if rec := do(t, mux, http.MethodDelete, "/api/tasks/"+itoa(activeID), ""); rec.Code != http.StatusNotFound {
		t.Fatalf("повторный DELETE = %d, ожидается 404", rec.Code)
	}

	insertItem(t, db, "minecraft:stick", "Палка")
	stockRes, err := db.Exec("INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at, deleted) VALUES ('Склад', 'overworld', 'minecraft:chest', 0, 0, 0, '', 1)")
	if err != nil {
		t.Fatalf("создать удалённый склад: %v", err)
	}
	stockID, err := stockRes.LastInsertId()
	if err != nil {
		t.Fatalf("id склада: %v", err)
	}
	taskRes, err := db.Exec("INSERT INTO tasks (name, icon_item_name, item_id, stockpile_id) VALUES ('Задача', 'minecraft:stick', 'minecraft:stick', ?)", stockID)
	if err != nil {
		t.Fatalf("создать задачу: %v", err)
	}
	taskID, err := taskRes.LastInsertId()
	if err != nil {
		t.Fatalf("id задачи: %v", err)
	}
	depositRec := doAs(t, mux, user, http.MethodPost, "/api/tasks/"+itoa(taskID)+"/deposit", `{"count":1}`)
	if depositRec.Code != http.StatusNotFound {
		t.Fatalf("Deposit в удалённый склад = %d, ожидается 404", depositRec.Code)
	}
}
