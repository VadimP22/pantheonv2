package tasks

import (
	"database/sql"
	"errors"
	"testing"

	model "backend/model/tasks"
)

func TestSoftDeleteTaskRepository(t *testing.T) {
	r, db := newRepo(t)
	taskID := seedTask(t, db, "Задача", false, 0)
	projectID := seedProject(t, db, "Проект")
	linkTaskToProject(t, db, projectID, taskID)
	userID := seedUser(t, db, "neo")
	addParticipant(t, db, taskID, userID)
	const old = "2000-01-01T00:00:00Z"
	if _, err := db.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, projectID); err != nil {
		t.Fatalf("обновить updated_at: %v", err)
	}

	ok, err := r.Delete(taskID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !ok {
		t.Fatal("Delete вернул false")
	}
	if _, err := r.GetByID(taskID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetByID удалённой задачи: %v, ожидается sql.ErrNoRows", err)
	}
	if deleted, err := r.Delete(taskID); err != nil || deleted {
		t.Fatalf("повторный Delete: deleted=%v err=%v", deleted, err)
	}

	var taskDeleted, activeLinks, deletedLinks, activeParticipants, deletedParticipants int
	var updatedAt string
	if err := db.QueryRow("SELECT deleted FROM tasks WHERE id = ?", taskID).Scan(&taskDeleted); err != nil {
		t.Fatalf("прочитать задачу: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ? AND deleted = 0", taskID).Scan(&activeLinks); err != nil {
		t.Fatalf("посчитать активные связи: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ? AND deleted = 1", taskID).Scan(&deletedLinks); err != nil {
		t.Fatalf("посчитать удалённые связи: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM task_participants WHERE task_id = ? AND deleted = 0", taskID).Scan(&activeParticipants); err != nil {
		t.Fatalf("посчитать активных участников: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM task_participants WHERE task_id = ? AND deleted = 1", taskID).Scan(&deletedParticipants); err != nil {
		t.Fatalf("посчитать удалённых участников: %v", err)
	}
	if err := db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", projectID).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at: %v", err)
	}
	if taskDeleted != 1 || activeLinks != 0 || deletedLinks != 1 || activeParticipants != 0 || deletedParticipants != 1 || updatedAt == old {
		t.Fatalf("taskDeleted=%d activeLinks=%d deletedLinks=%d activeParticipants=%d deletedParticipants=%d updatedAt=%q", taskDeleted, activeLinks, deletedLinks, activeParticipants, deletedParticipants, updatedAt)
	}

	page, err := r.ListPage(10, 0, userID, true, &projectID, nil)
	if err != nil {
		t.Fatalf("ListPage: %v", err)
	}
	if len(page.Items) != 0 || page.Total != 0 || page.TotalAll != 0 || page.TotalMine != 0 {
		t.Fatalf("удалённая задача в выдаче: %+v", page)
	}
}

func TestSoftDeleteTaskFiltersAndRelink(t *testing.T) {
	r, db := newRepo(t)
	projectID := seedProject(t, db, "Проект")
	activeTask := seedTask(t, db, "Активная", false, 0)
	noMineTask := seedTask(t, db, "Без участия", false, 0)
	deletedParticipantTask := seedTask(t, db, "Удалённый участник", false, 0)
	userID := seedUser(t, db, "user")
	addParticipant(t, db, activeTask, userID)
	if _, err := db.Exec("INSERT INTO task_participants (task_id, user_id, deleted) VALUES (?, ?, 1)", deletedParticipantTask, userID); err != nil {
		t.Fatalf("вставить удалённое участие: %v", err)
	}
	linkTaskToProject(t, db, projectID, activeTask)
	if _, err := db.Exec("INSERT INTO project_tasks (project_id, task_id, deleted) VALUES (?, ?, 1)", projectID, noMineTask); err != nil {
		t.Fatalf("вставить удалённую связь: %v", err)
	}
	linkTaskToProject(t, db, projectID, deletedParticipantTask)

	page, err := r.ListPage(10, 0, userID, true, &projectID, nil)
	if err != nil {
		t.Fatalf("ListPage mine+project: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != activeTask || page.Total != 1 || page.TotalMine != 1 || page.TotalAll != 3 {
		t.Fatalf("page = %+v, ожидается только активная задача с активным участием", page)
	}

	res, err := db.Exec("INSERT INTO tasks (name, icon_item_name, is_checkbox) VALUES ('Checkbox', 'minecraft:stick', 1)")
	if err != nil {
		t.Fatalf("создать checkbox-задачу: %v", err)
	}
	checkboxID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id checkbox-задачи: %v", err)
	}
	if _, err := r.UpdateAtomic(checkboxID, model.UpdateTaskInput{ProjectID: ptr(projectID)}); err != nil {
		t.Fatalf("привязка задачи: %v", err)
	}
	var active int
	if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ? AND deleted = 0", checkboxID).Scan(&active); err != nil {
		t.Fatalf("посчитать активные связи: %v", err)
	}
	if active != 1 {
		t.Fatalf("активных связей после привязки = %d, ожидается 1", active)
	}
	if _, err := r.UpdateAtomic(checkboxID, model.UpdateTaskInput{ProjectID: ptr(int64(0))}); err != nil {
		t.Fatalf("отвязка задачи: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ? AND deleted = 0", checkboxID).Scan(&active); err != nil {
		t.Fatalf("посчитать активные связи после отвязки: %v", err)
	}
	if active != 0 {
		t.Fatalf("активных связей после отвязки = %d, ожидается 0", active)
	}
	if _, err := r.UpdateAtomic(checkboxID, model.UpdateTaskInput{ProjectID: ptr(projectID)}); err != nil {
		t.Fatalf("повторная привязка: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ? AND project_id = ? AND deleted = 0", checkboxID, projectID).Scan(&active); err != nil {
		t.Fatalf("посчитать активные связи после привязки: %v", err)
	}
	if active != 1 {
		t.Fatalf("активных связей после привязки = %d, ожидается 1", active)
	}
	if _, err := db.Exec("UPDATE projects SET deleted = 1 WHERE id = ?", projectID); err != nil {
		t.Fatalf("удалить проект: %v", err)
	}
	if _, err := r.UpdateAtomic(checkboxID, model.UpdateTaskInput{ProjectID: ptr(projectID)}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("привязка к удалённому проекту: %v, ожидается ErrInvalidInput", err)
	}
}
