package task_participants

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"backend/internal/testdb"
	model "backend/model/task_participants"
)

func newRepo(t *testing.T) (*TaskParticipantsRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db), db
}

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

func seedTaskWithDeleted(t *testing.T, db *sql.DB, deleted int) int64 {
	t.Helper()

	res, err := db.Exec(
		"INSERT INTO tasks (name, icon_item_name, deleted) VALUES ('задача', 'minecraft:stone', ?)",
		deleted,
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

func countRows(t *testing.T, db *sql.DB, taskID int64) int64 {
	t.Helper()

	var n int64
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM task_participants WHERE task_id = ? AND deleted = 0", taskID,
	).Scan(&n); err != nil {
		t.Fatalf("посчитать строки участия: %v", err)
	}
	return n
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

func TestTaskNotFound(t *testing.T) {
	r, db := newRepo(t)
	userID := seedUser(t, db, "первый")

	t.Run("Add", func(t *testing.T) {
		if err := r.Add(model.Participant{TaskID: 999, UserID: userID}); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("ожидалась ErrTaskNotFound, получено %v", err)
		}
		if n := countRows(t, db, 999); n != 0 {
			t.Fatalf("строк участия = %d, ожидается 0", n)
		}
	})

	t.Run("CountByTask", func(t *testing.T) {
		if _, err := r.CountByTask(999); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("ожидалась ErrTaskNotFound, получено %v", err)
		}
	})

	t.Run("IsParticipant", func(t *testing.T) {
		if _, err := r.IsParticipant(999, userID); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("ожидалась ErrTaskNotFound, получено %v", err)
		}
	})

	t.Run("Remove", func(t *testing.T) {
		if err := r.Remove(999, userID); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("ожидалась ErrTaskNotFound, получено %v", err)
		}
	})
}

func TestSoftDeletedTask(t *testing.T) {
	r, db := newRepo(t)
	userID := seedUser(t, db, "первый")
	taskID := seedTaskWithDeleted(t, db, 1)

	t.Run("Add", func(t *testing.T) {
		if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("ожидалась ErrTaskNotFound, получено %v", err)
		}
		if n := countRows(t, db, taskID); n != 0 {
			t.Fatalf("строк участия = %d, ожидается 0", n)
		}
	})

	t.Run("CountByTask", func(t *testing.T) {
		if _, err := r.CountByTask(taskID); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("ожидалась ErrTaskNotFound, получено %v", err)
		}
	})

	t.Run("IsParticipant", func(t *testing.T) {
		if _, err := r.IsParticipant(taskID, userID); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("ожидалась ErrTaskNotFound, получено %v", err)
		}
	})

	t.Run("Remove", func(t *testing.T) {
		if err := r.Remove(taskID, userID); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("ожидалась ErrTaskNotFound, получено %v", err)
		}
	})

	t.Run("с существующей строкой", func(t *testing.T) {
		deletedTask := seedTaskWithDeleted(t, db, 1)
		if _, err := db.Exec(
			"INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", deletedTask, userID,
		); err != nil {
			t.Fatalf("вставить строку участия: %v", err)
		}

		if _, err := r.CountByTask(deletedTask); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("CountByTask: ожидалась ErrTaskNotFound, получено %v", err)
		}
		if _, err := r.IsParticipant(deletedTask, userID); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("IsParticipant: ожидалась ErrTaskNotFound, получено %v", err)
		}
		if err := r.Remove(deletedTask, userID); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("Remove: ожидалась ErrTaskNotFound, получено %v", err)
		}
		if err := r.Add(model.Participant{TaskID: deletedTask, UserID: userID}); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("Add: ожидалась ErrTaskNotFound, получено %v", err)
		}
		if n := countRows(t, db, deletedTask); n != 1 {
			t.Fatalf("строк участия = %d, ожидается 1", n)
		}
	})
}

func TestMissingUser(t *testing.T) {
	for _, fk := range []string{"FK выключен", "FK включён"} {
		t.Run(fk, func(t *testing.T) {
			r, db := newRepo(t)
			if fk == "FK включён" {
				if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
					t.Fatalf("включить foreign_keys: %v", err)
				}
			}
			taskID := seedTask(t, db)

			err := r.Add(model.Participant{TaskID: taskID, UserID: 999})
			if !errors.Is(err, ErrUserNotFound) {
				t.Fatalf("ожидалась ErrUserNotFound, получено %v", err)
			}
			if n := countRows(t, db, taskID); n != 0 {
				t.Fatalf("строк участия = %d, ожидается 0", n)
			}
		})
	}
}

func TestOrphanParticipants(t *testing.T) {
	r, db := newRepo(t)

	taskID := seedTask(t, db)
	existingUser := seedUser(t, db, "существующий")

	if _, err := db.Exec(
		"INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", taskID, 999,
	); err != nil {
		t.Fatalf("вставить осиротевшую строку: %v", err)
	}

	n, err := r.CountByTask(taskID)
	if err != nil {
		t.Fatalf("CountByTask: %v", err)
	}
	if n != 0 {
		t.Fatalf("CountByTask = %d, ожидается 0", n)
	}

	ok, err := r.IsParticipant(taskID, 999)
	if err != nil {
		t.Fatalf("IsParticipant отсутствующего пользователя: %v", err)
	}
	if ok {
		t.Fatal("IsParticipant вернул true для осиротевшей строки")
	}

	if _, err := db.Exec(
		"INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", taskID, existingUser,
	); err != nil {
		t.Fatalf("вставить строку существующего пользователя: %v", err)
	}

	n, err = r.CountByTask(taskID)
	if err != nil {
		t.Fatalf("CountByTask со смешанными строками: %v", err)
	}
	if n != 1 {
		t.Fatalf("CountByTask = %d, ожидается 1", n)
	}

	ok, err = r.IsParticipant(taskID, existingUser)
	if err != nil {
		t.Fatalf("IsParticipant существующего пользователя: %v", err)
	}
	if !ok {
		t.Fatal("IsParticipant вернул false для существующего пользователя")
	}

	if err := r.Remove(taskID, 999); err != nil {
		t.Fatalf("Remove осиротевшей строки: %v", err)
	}
	if n := countRows(t, db, taskID); n != 1 {
		t.Fatalf("строк участия = %d, ожидается 1", n)
	}
	ok, err = r.IsParticipant(taskID, 999)
	if err != nil {
		t.Fatalf("IsParticipant после Remove: %v", err)
	}
	if ok {
		t.Fatal("IsParticipant вернул true после удаления осиротевшей строки")
	}
}

func TestOrphanOnDeletedTask(t *testing.T) {
	r, db := newRepo(t)
	taskID := seedTaskWithDeleted(t, db, 1)

	if _, err := db.Exec(
		"INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", taskID, 999,
	); err != nil {
		t.Fatalf("вставить осиротевшую строку: %v", err)
	}

	if _, err := r.CountByTask(taskID); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("CountByTask: ожидалась ErrTaskNotFound, получено %v", err)
	}
	if _, err := r.IsParticipant(taskID, 999); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("IsParticipant: ожидалась ErrTaskNotFound, получено %v", err)
	}
	if err := r.Remove(taskID, 999); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("Remove: ожидалась ErrTaskNotFound, получено %v", err)
	}
}

func TestForeignKeys(t *testing.T) {
	t.Run("FK выключен (как в проде)", func(t *testing.T) {
		r, db := newRepo(t)
		taskID := seedTask(t, db)
		userID := seedUser(t, db, "первый")

		if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
			t.Fatalf("Add с реальными родителями: %v", err)
		}
		if err := r.Add(model.Participant{TaskID: 999, UserID: userID}); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("Add с несуществующей задачей: ожидалась ErrTaskNotFound, получено %v", err)
		}
		if err := r.Add(model.Participant{TaskID: taskID, UserID: 999}); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("Add с несуществующим пользователем: ожидалась ErrUserNotFound, получено %v", err)
		}
	})

	t.Run("FK включён", func(t *testing.T) {
		r, db := newRepo(t)
		if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
			t.Fatalf("включить foreign_keys: %v", err)
		}

		if err := r.Add(model.Participant{TaskID: 1000, UserID: 1000}); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("ожидалась ErrTaskNotFound, получено %v", err)
		}

		taskID := seedTask(t, db)
		userID := seedUser(t, db, "первый")

		if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
			t.Fatalf("Add с реальными родителями: %v", err)
		}
	})
}

func TestErrorPrecedence(t *testing.T) {
	r, db := newRepo(t)

	t.Run("живая задача и отсутствующий пользователь", func(t *testing.T) {
		taskID := seedTask(t, db)
		if err := r.Add(model.Participant{TaskID: taskID, UserID: 999}); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("ожидалась ErrUserNotFound, получено %v", err)
		}
	})

	t.Run("удалённая задача и отсутствующий пользователь", func(t *testing.T) {
		taskID := seedTaskWithDeleted(t, db, 1)
		if err := r.Add(model.Participant{TaskID: taskID, UserID: 999}); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("ожидалась ErrTaskNotFound, получено %v", err)
		}
	})
}

func TestConcurrentAddWithSoftDelete(t *testing.T) {
	r, db := newRepo(t)
	userID := seedUser(t, db, "первый")

	for i := 0; i < 10; i++ {
		taskID := seedTask(t, db)

		addCh := make(chan error, 1)
		deleteCh := make(chan error, 1)

		go func() {
			addCh <- r.Add(model.Participant{TaskID: taskID, UserID: userID})
		}()
		go func() {
			tx, err := db.Begin()
			if err != nil {
				deleteCh <- err
				return
			}
			if _, err := tx.Exec(
				"UPDATE tasks SET deleted = 1 WHERE id = ? AND deleted = 0", taskID,
			); err != nil {
				_ = tx.Rollback()
				deleteCh <- err
				return
			}
			if _, err := tx.Exec(
				"UPDATE task_participants SET deleted = 1 WHERE task_id = ? AND deleted = 0", taskID,
			); err != nil {
				_ = tx.Rollback()
				deleteCh <- err
				return
			}
			deleteCh <- tx.Commit()
		}()

		addErr := <-addCh
		deleteErr := <-deleteCh

		if addErr != nil && !errors.Is(addErr, ErrTaskNotFound) {
			t.Fatalf("итерация %d: Add вернул %v", i, addErr)
		}
		if deleteErr != nil {
			t.Fatalf("итерация %d: транзакция удаления: %v", i, deleteErr)
		}
		if n := countRows(t, db, taskID); n != 0 {
			t.Fatalf("итерация %d: строк участия у удалённой задачи = %d", i, n)
		}
		if _, err := r.CountByTask(taskID); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("итерация %d: CountByTask: ожидалась ErrTaskNotFound, получено %v", i, err)
		}
		if _, err := r.IsParticipant(taskID, userID); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("итерация %d: IsParticipant: ожидалась ErrTaskNotFound, получено %v", i, err)
		}
		if err := r.Remove(taskID, userID); !errors.Is(err, ErrTaskNotFound) {
			t.Fatalf("итерация %d: Remove: ожидалась ErrTaskNotFound, получено %v", i, err)
		}
	}
}

func TestConcurrentRemoveWithSoftDelete(t *testing.T) {
	r, db := newRepo(t)
	userID := seedUser(t, db, "первый")

	for i := 0; i < 10; i++ {
		taskID := seedTask(t, db)
		if err := r.Add(model.Participant{TaskID: taskID, UserID: userID}); err != nil {
			t.Fatalf("итерация %d: подготовить Add: %v", i, err)
		}

		removeCh := make(chan error, 1)
		deleteCh := make(chan error, 1)

		go func() {
			removeCh <- r.Remove(taskID, userID)
		}()
		go func() {
			tx, err := db.Begin()
			if err != nil {
				deleteCh <- err
				return
			}
			if _, err := tx.Exec(
				"UPDATE tasks SET deleted = 1 WHERE id = ? AND deleted = 0", taskID,
			); err != nil {
				_ = tx.Rollback()
				deleteCh <- err
				return
			}
			if _, err := tx.Exec(
				"UPDATE task_participants SET deleted = 1 WHERE task_id = ? AND deleted = 0", taskID,
			); err != nil {
				_ = tx.Rollback()
				deleteCh <- err
				return
			}
			deleteCh <- tx.Commit()
		}()

		removeErr := <-removeCh
		deleteErr := <-deleteCh

		if removeErr != nil && !errors.Is(removeErr, ErrTaskNotFound) {
			t.Fatalf("итерация %d: Remove вернул %v", i, removeErr)
		}
		if deleteErr != nil {
			t.Fatalf("итерация %d: транзакция удаления: %v", i, deleteErr)
		}
		if n := countRows(t, db, taskID); n != 0 {
			t.Fatalf("итерация %d: строк участия у удалённой задачи = %d", i, n)
		}
	}
}
