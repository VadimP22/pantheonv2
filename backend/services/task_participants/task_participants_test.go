package task_participants

import (
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"

	repo "backend/repository/task_participants"
	repotasks "backend/repository/tasks"
	svctasks "backend/services/tasks"
)

const testSchema = `
CREATE TABLE IF NOT EXISTS tasks (
	id                INTEGER PRIMARY KEY AUTOINCREMENT,
	name              TEXT NOT NULL DEFAULT '',
	description       TEXT NOT NULL DEFAULT '',
	icon_item_name    TEXT NOT NULL DEFAULT '',
	is_checkbox       INTEGER NOT NULL DEFAULT 0,
	done              INTEGER NOT NULL DEFAULT 0,
	item_id           TEXT NOT NULL DEFAULT '',
	item_count        INTEGER NOT NULL DEFAULT 0,
	target_item_count INTEGER NOT NULL DEFAULT 0,
	stockpile_id      INTEGER,
	deleted           INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS project_tasks (
	project_id INTEGER NOT NULL,
	task_id    INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS task_participants (
	id      INTEGER PRIMARY KEY AUTOINCREMENT,
	task_id INTEGER NOT NULL,
	user_id INTEGER NOT NULL,
	UNIQUE (task_id, user_id)
);`

// newTestService создаёт сервис участников поверх in-memory БД с миграционными таблицами
// и одной вставленной задачей (id = 1).
func newTestService(t *testing.T) *TaskParticipantsService {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(testSchema); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO tasks (name, icon_item_name) VALUES ('t', 'stone')"); err != nil {
		t.Fatal(err)
	}
	tasksSvc := svctasks.New(repotasks.New(db), nil, nil, nil)
	return New(repo.New(db), tasksSvc)
}

func TestServiceUnknownTask(t *testing.T) {
	svc := newTestService(t)

	if _, err := svc.Count(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Count: want ErrNotFound, got %v", err)
	}
	if _, err := svc.IsParticipant(999, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("IsParticipant: want ErrNotFound, got %v", err)
	}
	if err := svc.Join(999, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Join: want ErrNotFound, got %v", err)
	}
	if err := svc.Leave(999, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Leave: want ErrNotFound, got %v", err)
	}
}

func TestServiceJoinInvalidUser(t *testing.T) {
	svc := newTestService(t)

	if err := svc.Join(1, 0); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Join invalid user: want ErrInvalidInput, got %v", err)
	}
}

func TestServiceHappyPath(t *testing.T) {
	svc := newTestService(t)

	if err := svc.Join(1, 7); err != nil {
		t.Fatal(err)
	}
	ok, err := svc.IsParticipant(1, 7)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("IsParticipant want true after Join")
	}
	n, err := svc.Count(1)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("Count want 1, got %d", n)
	}

	if err := svc.Leave(1, 7); err != nil {
		t.Fatal(err)
	}
	ok, err = svc.IsParticipant(1, 7)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("IsParticipant want false after Leave")
	}
	n, err = svc.Count(1)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("Count want 0, got %d", n)
	}
}
