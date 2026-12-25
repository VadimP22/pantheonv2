package task_participants

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"backend/internal/testdb"
	model "backend/model/task_participants"
	participantsrepo "backend/repository/task_participants"
)

func newEnv(t *testing.T) (*TaskParticipantsService, *sql.DB) {
	t.Helper()
	db := testdb.New(t)
	return New(participantsrepo.New(db), nil), db
}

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

func seedUser(t *testing.T, db *sql.DB, id int64) int64 {
	t.Helper()
	if _, err := db.Exec(
		"INSERT INTO users (id, nickname, password_hash, created_at) VALUES (?, ?, 'x', ?)",
		id, fmt.Sprintf("user-%d", id), time.Now().UTC().Format(time.RFC3339),
	); err != nil {
		t.Fatalf("засеять пользователя %d: %v", id, err)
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

func TestMissingUser(t *testing.T) {
	svc, db := newEnv(t)
	id := seedTask(t, db, 0)

	if err := svc.Join(id, 999); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
	}

	n, err := svc.Count(id)
	if err != nil || n != 0 {
		t.Fatalf("Count = %d (err=%v), ожидается 0", n, err)
	}

	ok, err := svc.IsParticipant(id, 999)
	if err != nil {
		t.Fatalf("IsParticipant: %v", err)
	}
	if ok {
		t.Fatal("IsParticipant = true для отсутствующего пользователя")
	}

	if rows := countRows(t, db, id); rows != 0 {
		t.Fatalf("строк участия = %d, ожидается 0", rows)
	}
}

func TestOrphanParticipant(t *testing.T) {
	svc, db := newEnv(t)
	id := seedTask(t, db, 0)

	if _, err := db.Exec(
		"INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", id, 999,
	); err != nil {
		t.Fatalf("вставить осиротевшую строку: %v", err)
	}

	ok, err := svc.IsParticipant(id, 999)
	if err != nil {
		t.Fatalf("IsParticipant: %v", err)
	}
	if ok {
		t.Fatal("IsParticipant = true для осиротевшей строки")
	}

	n, err := svc.Count(id)
	if err != nil || n != 0 {
		t.Fatalf("Count = %d (err=%v), ожидается 0", n, err)
	}

	if err := svc.Leave(id, 999); err != nil {
		t.Fatalf("Leave осиротевшей строки: %v", err)
	}
	if rows := countRows(t, db, id); rows != 0 {
		t.Fatalf("строк участия = %d, ожидается 0", rows)
	}

	if err := svc.Leave(id, 999); err != nil {
		t.Fatalf("повторный Leave: %v", err)
	}
}

func TestHappyPath(t *testing.T) {
	svc, db := newEnv(t)
	id := seedTask(t, db, 0)
	userID := seedUser(t, db, 7)

	if err := svc.Join(id, userID); err != nil {
		t.Fatalf("Join: %v", err)
	}

	ok, err := svc.IsParticipant(id, userID)
	if err != nil {
		t.Fatalf("IsParticipant: %v", err)
	}
	if !ok {
		t.Fatal("IsParticipant = false после Join, ожидается true")
	}

	if n, err := svc.Count(id); err != nil || n != 1 {
		t.Fatalf("Count = %d (err=%v), ожидается 1", n, err)
	}

	if err := svc.Leave(id, userID); err != nil {
		t.Fatalf("Leave: %v", err)
	}

	ok, err = svc.IsParticipant(id, userID)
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
	userID := seedUser(t, db, 7)

	if err := svc.Join(id, userID); err != nil {
		t.Fatalf("первый Join: %v", err)
	}
	if err := svc.Join(id, userID); err != nil {
		t.Fatalf("повторный Join: %v", err)
	}
	if n, err := svc.Count(id); err != nil || n != 1 {
		t.Fatalf("Count после двух Join = %d (err=%v), ожидается 1", n, err)
	}

	if err := svc.Leave(id, userID); err != nil {
		t.Fatalf("первый Leave: %v", err)
	}
	if err := svc.Leave(id, userID); err != nil {
		t.Fatalf("повторный Leave: %v", err)
	}
	if n, err := svc.Count(id); err != nil || n != 0 {
		t.Fatalf("Count после двух Leave = %d (err=%v), ожидается 0", n, err)
	}
}

func TestConcurrentJoinWithSoftDelete(t *testing.T) {
	svc, db := newEnv(t)
	userID := seedUser(t, db, 7)

	for i := 0; i < 10; i++ {
		taskID := seedTask(t, db, 0)

		joinCh := make(chan error, 1)
		deleteCh := make(chan error, 1)

		go func() {
			joinCh <- svc.Join(taskID, userID)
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

		joinErr := <-joinCh
		deleteErr := <-deleteCh

		if joinErr != nil && !errors.Is(joinErr, ErrNotFound) {
			t.Fatalf("итерация %d: Join вернул %v", i, joinErr)
		}
		if deleteErr != nil {
			t.Fatalf("итерация %d: транзакция удаления: %v", i, deleteErr)
		}
		if rows := countRows(t, db, taskID); rows != 0 {
			t.Fatalf("итерация %d: строк участия у удалённой задачи = %d", i, rows)
		}
		if _, err := svc.Count(taskID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("итерация %d: Count: ожидалась ErrNotFound, получено %v", i, err)
		}
		if _, err := svc.IsParticipant(taskID, userID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("итерация %d: IsParticipant: ожидалась ErrNotFound, получено %v", i, err)
		}
		if err := svc.Leave(taskID, userID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("итерация %d: Leave: ожидалась ErrNotFound, получено %v", i, err)
		}
	}
}

func TestRepositoryErrorsPassThrough(t *testing.T) {
	svc, db := newEnv(t)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}

	tests := []struct {
		name string
		call func(t *testing.T) error
	}{
		{
			name: "количество участников",
			call: func(t *testing.T) error {
				n, err := svc.Count(1)
				if n != 0 {
					t.Fatalf("Count = %d, ожидается 0", n)
				}
				return err
			},
		},
		{
			name: "проверка участия",
			call: func(t *testing.T) error {
				ok, err := svc.IsParticipant(1, 1)
				if ok {
					t.Fatal("IsParticipant = true, ожидается false")
				}
				return err
			},
		},
		{
			name: "добавление участника",
			call: func(t *testing.T) error {
				return svc.Join(1, 1)
			},
		},
		{
			name: "удаление участника",
			call: func(t *testing.T) error {
				return svc.Leave(1, 1)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call(t)
			if err == nil {
				t.Fatal("ожидалась ошибка репозитория")
			}
			if errors.Is(err, ErrNotFound) || errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrConflict) {
				t.Fatalf("err = %v, не ожидалась sentinel-ошибка сервиса", err)
			}
		})
	}
}

type fakeParticipantsRepository struct {
	n   int64
	ok  bool
	err error
}

func (f *fakeParticipantsRepository) CountByTask(int64) (int64, error) {
	return f.n, f.err
}

func (f *fakeParticipantsRepository) IsParticipant(int64, int64) (bool, error) {
	return f.ok, f.err
}

func (f *fakeParticipantsRepository) Add(model.Participant) error {
	return f.err
}

func (f *fakeParticipantsRepository) Remove(int64, int64) error {
	return f.err
}

func TestConflictMapping(t *testing.T) {
	calls := []struct {
		name string
		call func(*TaskParticipantsService) error
	}{
		{"Count", func(s *TaskParticipantsService) error { _, err := s.Count(1); return err }},
		{"IsParticipant", func(s *TaskParticipantsService) error { _, err := s.IsParticipant(1, 1); return err }},
		{"Join", func(s *TaskParticipantsService) error { return s.Join(1, 1) }},
		{"Leave", func(s *TaskParticipantsService) error { return s.Leave(1, 1) }},
	}

	for _, tc := range calls {
		t.Run(tc.name+": конфликт", func(t *testing.T) {
			svc := &TaskParticipantsService{repo: &fakeParticipantsRepository{
				err: fmt.Errorf("repo: %w", participantsrepo.ErrConflict),
			}}
			err := tc.call(svc)
			if !errors.Is(err, ErrConflict) || !errors.Is(err, participantsrepo.ErrConflict) {
				t.Fatalf("err = %v, ожидаются ErrConflict и ErrConflict репозитория", err)
			}
		})

		t.Run(tc.name+": внутренняя ошибка", func(t *testing.T) {
			boom := errors.New("boom")
			svc := &TaskParticipantsService{repo: &fakeParticipantsRepository{err: boom}}
			err := tc.call(svc)
			if !errors.Is(err, boom) {
				t.Fatalf("err = %v, ожидается исходная ошибка", err)
			}
			if errors.Is(err, ErrConflict) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrInvalidInput) {
				t.Fatalf("err = %v, не ожидалась sentinel-ошибка сервиса", err)
			}
		})
	}
}

func TestMapUserError(t *testing.T) {
	const userID int64 = 42

	t.Run("пользователь не найден", func(t *testing.T) {
		err := mapUserError(userID, fmt.Errorf("add participant: %w", participantsrepo.ErrUserNotFound))
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("mapUserError: err = %v, ожидается ErrInvalidInput", err)
		}
		if errors.Is(err, ErrNotFound) {
			t.Fatalf("mapUserError: err = %v, не ожидалась ErrNotFound", err)
		}
		if !strings.Contains(err.Error(), "unknown user 42") {
			t.Fatalf("mapUserError: err = %q, ожидается unknown user 42", err)
		}
	})

	t.Run("прочая ошибка", func(t *testing.T) {
		original := errors.New("boom")
		err := mapUserError(userID, original)
		if err != original {
			t.Fatalf("mapUserError: err = %v, ожидается исходная ошибка", err)
		}
		if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrNotFound) {
			t.Fatalf("mapUserError: err = %v, не ожидалась sentinel-ошибка сервиса", err)
		}
	})
}
