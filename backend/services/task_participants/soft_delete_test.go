package task_participants

import (
	"errors"
	"testing"
)

func TestSoftDeleteTaskParticipantsService(t *testing.T) {
	svc, db := newEnv(t)
	taskID := seedTask(t, db, 0)
	userID := seedUser(t, db, 7)

	if err := svc.Join(taskID, userID); err != nil {
		t.Fatalf("Join: %v", err)
	}
	if err := svc.Leave(taskID, userID); err != nil {
		t.Fatalf("Leave: %v", err)
	}
	if n, err := svc.Count(taskID); err != nil || n != 0 {
		t.Fatalf("Count после Leave = %d (err=%v), ожидается 0", n, err)
	}
	if ok, err := svc.IsParticipant(taskID, userID); err != nil || ok {
		t.Fatalf("IsParticipant после Leave = %v (err=%v), ожидается false", ok, err)
	}
	if err := svc.Join(taskID, userID); err != nil {
		t.Fatalf("повторный Join: %v", err)
	}
	if n, err := svc.Count(taskID); err != nil || n != 1 {
		t.Fatalf("Count после повторного Join = %d (err=%v), ожидается 1", n, err)
	}
	if ok, err := svc.IsParticipant(taskID, userID); err != nil || !ok {
		t.Fatalf("IsParticipant после повторного Join = %v (err=%v), ожидается true", ok, err)
	}

	var total, deleted int
	if err := db.QueryRow("SELECT COUNT(*), COALESCE(SUM(deleted), 0) FROM task_participants WHERE task_id = ?", taskID).Scan(&total, &deleted); err != nil {
		t.Fatalf("посчитать строки участия: %v", err)
	}
	if total != 2 || deleted != 1 {
		t.Fatalf("total=%d deleted=%d, ожидается 2/1", total, deleted)
	}

	if _, err := db.Exec("UPDATE tasks SET deleted = 1 WHERE id = ?", taskID); err != nil {
		t.Fatalf("мягко удалить задачу: %v", err)
	}
	if _, err := svc.Count(taskID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Count удалённой задачи: %v, ожидается ErrNotFound", err)
	}
	if _, err := svc.IsParticipant(taskID, userID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("IsParticipant удалённой задачи: %v, ожидается ErrNotFound", err)
	}
	if err := svc.Join(taskID, userID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Join в удалённую задачу: %v, ожидается ErrNotFound", err)
	}
	if err := svc.Leave(taskID, userID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Leave из удалённой задачи: %v, ожидается ErrNotFound", err)
	}
}
