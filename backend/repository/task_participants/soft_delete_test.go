package task_participants

import (
	"testing"

	model "backend/model/task_participants"
)

func TestSoftDeleteTaskParticipantsRepository(t *testing.T) {
	r, db := newRepo(t)
	taskID := seedTask(t, db)
	userID := seedUser(t, db, "neo")

	if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := r.Remove(taskID, userID); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if n, err := r.CountByTask(taskID); err != nil || n != 0 {
		t.Fatalf("CountByTask после Remove = %d (err=%v), ожидается 0", n, err)
	}
	if ok, err := r.IsParticipant(taskID, userID); err != nil || ok {
		t.Fatalf("IsParticipant после Remove = %v (err=%v), ожидается false", ok, err)
	}
	if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
		t.Fatalf("повторный Add: %v", err)
	}
	if n, err := r.CountByTask(taskID); err != nil || n != 1 {
		t.Fatalf("CountByTask после повторного Add = %d (err=%v), ожидается 1", n, err)
	}
	if ok, err := r.IsParticipant(taskID, userID); err != nil || !ok {
		t.Fatalf("IsParticipant после повторного Add = %v (err=%v), ожидается true", ok, err)
	}
	if err := r.Remove(taskID, userID); err != nil {
		t.Fatalf("второй Remove: %v", err)
	}

	var total, deleted int
	if err := db.QueryRow("SELECT COUNT(*), COALESCE(SUM(deleted), 0) FROM task_participants WHERE task_id = ?", taskID).Scan(&total, &deleted); err != nil {
		t.Fatalf("посчитать строки участия: %v", err)
	}
	if total != 2 || deleted != 2 {
		t.Fatalf("total=%d deleted=%d, ожидается 2/2", total, deleted)
	}
}
