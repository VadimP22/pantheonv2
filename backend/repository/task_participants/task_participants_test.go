package task_participants

import (
	"database/sql"
	"testing"
	"time"

	"backend/internal/testdb"
	model "backend/model/task_participants"
)

// newRepo открывает тестовую БД и возвращает репозиторий участников задач.
func newRepo(t *testing.T) (*TaskParticipantsRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db), db
}

// seedTask вставляет задачу сырым SQL и возвращает её id.
func seedTask(t *testing.T, db *sql.DB) int64 {
	t.Helper()

	res, err := db.Exec(
		"INSERT INTO tasks (name, icon_item_name) VALUES ('задача', 'minecraft:stone')",
	)
	if err != nil {
		t.Fatalf("вставить задачу: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id задачи: %v", err)
	}
	return id
}

// seedUser вставляет пользователя сырым SQL и возвращает его id.
func seedUser(t *testing.T, db *sql.DB, nickname string) int64 {
	t.Helper()

	res, err := db.Exec(
		"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, 'x', ?)",
		nickname, time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		t.Fatalf("вставить пользователя %q: %v", nickname, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id пользователя %q: %v", nickname, err)
	}
	return id
}

func TestAddIdempotent(t *testing.T) {
	r, db := newRepo(t)

	taskID := seedTask(t, db)
	userID := seedUser(t, db, "первый")
	otherID := seedUser(t, db, "второй")

	if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
		t.Fatalf("первый Add: %v", err)
	}
	if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
		t.Fatalf("повторный Add: %v", err)
	}

	n, err := r.CountByTask(taskID)
	if err != nil {
		t.Fatalf("CountByTask: %v", err)
	}
	if n != 1 {
		t.Fatalf("CountByTask = %d, ожидается 1", n)
	}

	if err := r.Add(model.Participant{TaskID: taskID, UserID: otherID}); err != nil {
		t.Fatalf("Add второго пользователя: %v", err)
	}

	n, err = r.CountByTask(taskID)
	if err != nil {
		t.Fatalf("CountByTask: %v", err)
	}
	if n != 2 {
		t.Fatalf("CountByTask = %d, ожидается 2", n)
	}
}

func TestRemoveIdempotent(t *testing.T) {
	r, db := newRepo(t)

	taskID := seedTask(t, db)
	userID := seedUser(t, db, "первый")

	if err := r.Remove(taskID, userID); err != nil {
		t.Fatalf("Remove отсутствующей пары: %v", err)
	}

	if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := r.Remove(taskID, userID); err != nil {
		t.Fatalf("первый Remove: %v", err)
	}
	if err := r.Remove(taskID, userID); err != nil {
		t.Fatalf("повторный Remove: %v", err)
	}

	n, err := r.CountByTask(taskID)
	if err != nil {
		t.Fatalf("CountByTask: %v", err)
	}
	if n != 0 {
		t.Fatalf("CountByTask = %d, ожидается 0", n)
	}
}

func TestCountByTask(t *testing.T) {
	r, db := newRepo(t)

	first := seedTask(t, db)
	second := seedTask(t, db)
	userID := seedUser(t, db, "первый")

	n, err := r.CountByTask(first)
	if err != nil {
		t.Fatalf("CountByTask: %v", err)
	}
	if n != 0 {
		t.Fatalf("CountByTask = %d, ожидается 0", n)
	}

	if err := r.Add(model.Participant{TaskID: first, UserID: userID}); err != nil {
		t.Fatalf("Add: %v", err)
	}

	n, err = r.CountByTask(first)
	if err != nil {
		t.Fatalf("CountByTask первой задачи: %v", err)
	}
	if n != 1 {
		t.Fatalf("CountByTask первой задачи = %d, ожидается 1", n)
	}

	n, err = r.CountByTask(second)
	if err != nil {
		t.Fatalf("CountByTask второй задачи: %v", err)
	}
	if n != 0 {
		t.Fatalf("CountByTask второй задачи = %d, ожидается 0", n)
	}
}

func TestIsParticipant(t *testing.T) {
	r, db := newRepo(t)

	taskID := seedTask(t, db)
	otherTask := seedTask(t, db)
	userID := seedUser(t, db, "первый")
	otherUser := seedUser(t, db, "второй")

	ok, err := r.IsParticipant(taskID, userID)
	if err != nil {
		t.Fatalf("IsParticipant до Add: %v", err)
	}
	if ok {
		t.Fatal("IsParticipant вернул true до Add")
	}

	if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
		t.Fatalf("Add: %v", err)
	}

	ok, err = r.IsParticipant(taskID, userID)
	if err != nil {
		t.Fatalf("IsParticipant после Add: %v", err)
	}
	if !ok {
		t.Fatal("IsParticipant вернул false после Add")
	}

	ok, err = r.IsParticipant(taskID, otherUser)
	if err != nil {
		t.Fatalf("IsParticipant другого пользователя: %v", err)
	}
	if ok {
		t.Fatal("IsParticipant вернул true для другого пользователя")
	}

	ok, err = r.IsParticipant(otherTask, userID)
	if err != nil {
		t.Fatalf("IsParticipant другой задачи: %v", err)
	}
	if ok {
		t.Fatal("IsParticipant вернул true для другой задачи")
	}
}

func TestForeignKeys(t *testing.T) {
	r, db := newRepo(t)

	t.Run("FK выключен (как в проде)", func(t *testing.T) {
		if err := r.Add(model.Participant{TaskID: 999, UserID: 999}); err != nil {
			t.Fatalf("Add без родительских строк: %v", err)
		}
	})

	t.Run("FK включён", func(t *testing.T) {
		if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
			t.Fatalf("включить foreign_keys: %v", err)
		}

		if err := r.Add(model.Participant{TaskID: 1000, UserID: 1000}); err == nil {
			t.Fatal("Add с несуществующей задачей не вернул ошибку при включённом FK")
		}

		taskID := seedTask(t, db)
		userID := seedUser(t, db, "первый")

		if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
			t.Fatalf("Add с реальными родителями: %v", err)
		}
	})
}
