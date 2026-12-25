package task_participants

import (
	"net/http"
	"testing"

	"backend/dto"
	authmodel "backend/model/auth"
)

func TestSoftDeleteTaskParticipantsController(t *testing.T) {
	mux, db := newTestMux(t)
	taskID := insertTask(t, db, "Задача")
	insertUser(t, db, 7)
	user := authmodel.User{ID: 7}

	if rec := doAs(t, mux, user, http.MethodPost, "/api/tasks/"+itoa(taskID)+"/participants", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("POST join = %d", rec.Code)
	}
	countRec := do(t, mux, http.MethodGet, "/api/tasks/"+itoa(taskID)+"/participants/count", "")
	if countRec.Code != http.StatusOK {
		t.Fatalf("GET count = %d", countRec.Code)
	}
	if got := decode[dto.ParticipantCountDTO](t, countRec); got.Count != 1 {
		t.Fatalf("Count = %d, ожидается 1", got.Count)
	}
	if rec := doAs(t, mux, user, http.MethodDelete, "/api/tasks/"+itoa(taskID)+"/participants", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE leave = %d", rec.Code)
	}
	countRec = do(t, mux, http.MethodGet, "/api/tasks/"+itoa(taskID)+"/participants/count", "")
	if got := decode[dto.ParticipantCountDTO](t, countRec); got.Count != 0 {
		t.Fatalf("Count после leave = %d, ожидается 0", got.Count)
	}
	if rec := doAs(t, mux, user, http.MethodPost, "/api/tasks/"+itoa(taskID)+"/participants", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("повторный POST join = %d", rec.Code)
	}
	meRec := doAs(t, mux, user, http.MethodGet, "/api/tasks/"+itoa(taskID)+"/participants/me", "")
	if got := decode[dto.ParticipantStatusDTO](t, meRec); !got.IsParticipant {
		t.Fatal("IsParticipant после повторного join = false")
	}

	var total, deleted int
	if err := db.QueryRow("SELECT COUNT(*), COALESCE(SUM(deleted), 0) FROM task_participants WHERE task_id = ?", taskID).Scan(&total, &deleted); err != nil {
		t.Fatalf("посчитать участие: %v", err)
	}
	if total != 2 || deleted != 1 {
		t.Fatalf("total=%d deleted=%d, ожидается 2/1", total, deleted)
	}

	markTaskDeleted(t, db, taskID)
	if rec := do(t, mux, http.MethodGet, "/api/tasks/"+itoa(taskID)+"/participants/count", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("count удалённой задачи = %d, ожидается 404", rec.Code)
	}
	if rec := doAs(t, mux, user, http.MethodGet, "/api/tasks/"+itoa(taskID)+"/participants/me", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("me удалённой задачи = %d, ожидается 404", rec.Code)
	}
	if rec := doAs(t, mux, user, http.MethodPost, "/api/tasks/"+itoa(taskID)+"/participants", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("join удалённой задачи = %d, ожидается 404", rec.Code)
	}
	if rec := doAs(t, mux, user, http.MethodDelete, "/api/tasks/"+itoa(taskID)+"/participants", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("leave удалённой задачи = %d, ожидается 404", rec.Code)
	}
}
