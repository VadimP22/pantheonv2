package projects

import (
	"net/http"
	"testing"

	"backend/dto"
)

func TestProjectsDeleteSoftDeletesProject(t *testing.T) {
	mux, db := newTestMux(t)
	projectID := insertProject(t, db, "Проект")
	taskID := insertTask(t, db, "Задача", false)
	linkTaskToProject(t, db, projectID, taskID)

	rec := do(t, mux, http.MethodDelete, "/api/projects/"+itoa(projectID), "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("статус удаления = %d, ожидается %d", rec.Code, http.StatusNoContent)
	}
	if rec := do(t, mux, http.MethodGet, "/api/projects/"+itoa(projectID), ""); rec.Code != http.StatusNotFound {
		t.Fatalf("GET удалённого проекта = %d, ожидается 404", rec.Code)
	}
	if rec := do(t, mux, http.MethodDelete, "/api/projects/"+itoa(projectID), ""); rec.Code != http.StatusNotFound {
		t.Fatalf("повторный DELETE = %d, ожидается 404", rec.Code)
	}
	if rec := do(t, mux, http.MethodDelete, "/api/projects/999", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("DELETE отсутствующего = %d, ожидается 404", rec.Code)
	}
	if rec := do(t, mux, http.MethodDelete, "/api/projects/abc", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("DELETE невалидного id = %d, ожидается 400", rec.Code)
	}

	listRec := do(t, mux, http.MethodGet, "/api/projects", "")
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET списка = %d", listRec.Code)
	}
	page := decode[dto.ProjectPageDTO](t, listRec)
	if page.Total != 0 || len(page.Items) != 0 {
		t.Fatalf("список содержит удалённый проект: %+v", page)
	}

	var projectDeleted, taskDeleted, linkActive, linkDeleted int
	if err := db.QueryRow("SELECT deleted FROM projects WHERE id = ?", projectID).Scan(&projectDeleted); err != nil {
		t.Fatalf("прочитать проект: %v", err)
	}
	if err := db.QueryRow("SELECT deleted FROM tasks WHERE id = ?", taskID).Scan(&taskDeleted); err != nil {
		t.Fatalf("прочитать задачу: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE project_id = ? AND deleted = 0", projectID).Scan(&linkActive); err != nil {
		t.Fatalf("посчитать активные связи: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE project_id = ? AND deleted = 1", projectID).Scan(&linkDeleted); err != nil {
		t.Fatalf("посчитать удалённые связи: %v", err)
	}
	if projectDeleted != 1 || taskDeleted != 0 || linkActive != 0 || linkDeleted != 1 {
		t.Fatalf("projectDeleted=%d taskDeleted=%d linkActive=%d linkDeleted=%d", projectDeleted, taskDeleted, linkActive, linkDeleted)
	}

	second := insertProject(t, db, "Новый проект")
	version := getProjectVersion(t, mux, second)
	body := jsonBody(t, map[string]any{"task_ids": []int64{taskID}, "expected_version": version})
	updateRec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(second)+"/tasks", body)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("привязка задачи к новому проекту = %d: %s", updateRec.Code, updateRec.Body.String())
	}
	got := decode[dto.ProjectDTO](t, updateRec)
	if got.TaskCount != 1 {
		t.Fatalf("TaskCount = %d, ожидается 1", got.TaskCount)
	}
}
