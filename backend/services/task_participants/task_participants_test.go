package task_participants

import (
	"database/sql"
	"errors"
	"testing"

	"backend/internal/testdb"
	participantsrepo "backend/repository/task_participants"
	tasksrepo "backend/repository/tasks"
	svctasks "backend/services/tasks"
)

// newEnv собирает сервис участников поверх тестовой БД и сервиса задач.
func newEnv(t *testing.T) (*TaskParticipantsService, *sql.DB) {
	t.Helper()
	db := testdb.New(t)
	tasksSvc := svctasks.New(tasksrepo.New(db), nil, nil, nil)
	return New(participantsrepo.New(db), tasksSvc), db
}

// seedTask вставляет задачу и возвращает её id; deleted управляет мягким удалением.
func seedTask(t *testing.T, db *sql.DB, deleted int) int64 {
	t.Helper()
	res, err := db.Exec(
		"INSERT INTO tasks (name, icon_item_name, deleted) VALUES ('t', 'minecraft:stick', ?)",
		deleted,
	)
	if err != nil {
		t.Fatalf("засеять задачу: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id задачи: %v", err)
	}
	return id
}

// taskCalls перечисляет методы сервиса, которые проверяют существование задачи.
func taskCalls() []struct {
	name string
	call func(svc *TaskParticipantsService, taskID int64) error
} {
	return []struct {
		name string
		call func(svc *TaskParticipantsService, taskID int64) error
	}{
		{name: "Count", call: func(s *TaskParticipantsService, id int64) error { _, err := s.Count(id); return err }},
		{name: "IsParticipant", call: func(s *TaskParticipantsService, id int64) error { _, err := s.IsParticipant(id, 1); return err }},
		{name: "Join", call: func(s *TaskParticipantsService, id int64) error { return s.Join(id, 1) }},
		{name: "Leave", call: func(s *TaskParticipantsService, id int64) error { return s.Leave(id, 1) }},
	}
}

func TestUnknownTask(t *testing.T) {
	svc, _ := newEnv(t)

	for _, tc := range taskCalls() {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(svc, 999); !errors.Is(err, ErrNotFound) {
				t.Fatalf("ожидалась ErrNotFound, получено %v", err)
			}
		})
	}
}

func TestSoftDeletedTask(t *testing.T) {
	svc, db := newEnv(t)
	id := seedTask(t, db, 1)

	for _, tc := range taskCalls() {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(svc, id); !errors.Is(err, ErrNotFound) {
				t.Fatalf("ожидалась ErrNotFound, получено %v", err)
			}
		})
	}
}

func TestInvalidUser(t *testing.T) {
	svc, db := newEnv(t)
	id := seedTask(t, db, 0)

	tests := []struct {
		name string
		call func() error
	}{
		{name: "Join: 0", call: func() error { return svc.Join(id, 0) }},
		{name: "Join: -1", call: func() error { return svc.Join(id, -1) }},
		{name: "Leave: 0", call: func() error { return svc.Leave(id, 0) }},
		{name: "Leave: -1", call: func() error { return svc.Leave(id, -1) }},
		{name: "IsParticipant: 0", call: func() error { _, err := svc.IsParticipant(id, 0); return err }},
		{name: "IsParticipant: -1", call: func() error { _, err := svc.IsParticipant(id, -1); return err }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}
}

func TestHappyPath(t *testing.T) {
	svc, db := newEnv(t)
	id := seedTask(t, db, 0)

	if err := svc.Join(id, 7); err != nil {
		t.Fatalf("Join: %v", err)
	}

	ok, err := svc.IsParticipant(id, 7)
	if err != nil {
		t.Fatalf("IsParticipant: %v", err)
	}
	if !ok {
		t.Fatal("IsParticipant = false после Join, ожидается true")
	}

	if n, err := svc.Count(id); err != nil || n != 1 {
		t.Fatalf("Count = %d (err=%v), ожидается 1", n, err)
	}

	if err := svc.Leave(id, 7); err != nil {
		t.Fatalf("Leave: %v", err)
	}

	ok, err = svc.IsParticipant(id, 7)
	if err != nil {
		t.Fatalf("IsParticipant: %v", err)
	}
	if ok {
		t.Fatal("IsParticipant = true после Leave, ожидается false")
	}

	if n, err := svc.Count(id); err != nil || n != 0 {
		t.Fatalf("Count = %d (err=%v), ожидается 0", n, err)
	}
}

func TestIdempotent(t *testing.T) {
	svc, db := newEnv(t)
	id := seedTask(t, db, 0)

	if err := svc.Join(id, 7); err != nil {
		t.Fatalf("первый Join: %v", err)
	}
	if err := svc.Join(id, 7); err != nil {
		t.Fatalf("повторный Join: %v", err)
	}
	if n, err := svc.Count(id); err != nil || n != 1 {
		t.Fatalf("Count после двух Join = %d (err=%v), ожидается 1", n, err)
	}

	if err := svc.Leave(id, 7); err != nil {
		t.Fatalf("первый Leave: %v", err)
	}
	if err := svc.Leave(id, 7); err != nil {
		t.Fatalf("повторный Leave: %v", err)
	}
	if n, err := svc.Count(id); err != nil || n != 0 {
		t.Fatalf("Count после двух Leave = %d (err=%v), ожидается 0", n, err)
	}
}
