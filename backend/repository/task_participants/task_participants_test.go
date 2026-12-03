package task_participants

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"

	model "backend/model/task_participants"
)

const createTable = `CREATE TABLE IF NOT EXISTS task_participants (
	id      INTEGER PRIMARY KEY AUTOINCREMENT,
	task_id INTEGER NOT NULL,
	user_id INTEGER NOT NULL,
	UNIQUE (task_id, user_id)
)`

// newTestRepo создаёт изолированный репозиторий с одной таблицей в базе данных в памяти.
func newTestRepo(t *testing.T) *TaskParticipantsRepository {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(createTable); err != nil {
		t.Fatal(err)
	}
	return New(db)
}

func TestAddIdempotent(t *testing.T) {
	r := newTestRepo(t)
	if err := r.Add(model.Participant{TaskID: 1, UserID: 1}); err != nil {
		t.Fatal(err)
	}
	if err := r.Add(model.Participant{TaskID: 1, UserID: 1}); err != nil {
		t.Fatal(err)
	}
	n, err := r.CountByTask(1)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("CountByTask want 1, got %d", n)
	}
}

func TestIsParticipant(t *testing.T) {
	r := newTestRepo(t)

	ok, err := r.IsParticipant(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("IsParticipant should be false before Add")
	}

	if err := r.Add(model.Participant{TaskID: 1, UserID: 1}); err != nil {
		t.Fatal(err)
	}

	ok, err = r.IsParticipant(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("IsParticipant should be true after Add")
	}

	ok, err = r.IsParticipant(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("IsParticipant should be false for another user")
	}
}

func TestRemoveIdempotent(t *testing.T) {
	r := newTestRepo(t)

	if err := r.Remove(1, 1); err != nil {
		t.Fatal(err)
	}
	n, err := r.CountByTask(1)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("CountByTask want 0, got %d", n)
	}

	if err := r.Add(model.Participant{TaskID: 1, UserID: 1}); err != nil {
		t.Fatal(err)
	}
	if err := r.Remove(1, 1); err != nil {
		t.Fatal(err)
	}
	if err := r.Remove(1, 1); err != nil {
		t.Fatal(err)
	}
	n, err = r.CountByTask(1)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("CountByTask want 0 after removes, got %d", n)
	}
}
