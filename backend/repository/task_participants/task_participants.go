package task_participants

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"

	sqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	model "backend/model/task_participants"
)

const (
	colID      = "id"
	colTaskID  = "task_id"
	colUserID  = "user_id"
	colDeleted = "deleted"

	tableTasks        = "tasks"
	tableUsers        = "users"
	tableParticipants = "task_participants"

	busyRetryAttempts  = 8
	busyRetryBaseDelay = 10 * time.Millisecond
)

var (
	ErrTaskNotFound = errors.New("task_participants: task not found")
	ErrUserNotFound = errors.New("task_participants: user not found")
)

type TaskParticipantsRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *TaskParticipantsRepository {
	return &TaskParticipantsRepository{db: db}
}

func isBusyError(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	code := sqliteErr.Code() & 0xff
	return code == sqlite3.SQLITE_BUSY || code == sqlite3.SQLITE_LOCKED
}

func retryBusy[T any](fn func() (T, error)) (T, error) {
	var zero T
	for attempt := 0; attempt < busyRetryAttempts; attempt++ {
		result, err := fn()
		if err == nil || !isBusyError(err) {
			return result, err
		}
		if attempt == busyRetryAttempts-1 {
			return zero, err
		}
		time.Sleep(busyRetryBaseDelay << uint(attempt))
	}
	return zero, errors.New("task_participants: retry exhausted")
}

func (r *TaskParticipantsRepository) runImmediateTx(fn func(ctx context.Context, conn *sql.Conn) error) error {
	ctx := context.Background()
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}

	committed := false
	defer func() {
		if committed {
			return
		}
		if _, err := conn.ExecContext(ctx, "ROLLBACK"); err != nil {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
	}()

	if err := fn(ctx, conn); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return err
	}
	committed = true
	return nil
}

func (r *TaskParticipantsRepository) runImmediateTxWithRetry(fn func(ctx context.Context, conn *sql.Conn) error) error {
	_, err := retryBusy(func() (struct{}, error) {
		return struct{}{}, r.runImmediateTx(fn)
	})
	return err
}

func (r *TaskParticipantsRepository) CountByTask(taskID int64) (int64, error) {
	n, err := retryBusy(func() (int64, error) {
		query := `SELECT (
			SELECT COUNT(*)
			FROM ` + tableParticipants + ` AS tp
			JOIN ` + tableUsers + ` ON ` + tableUsers + `.` + colID + ` = tp.` + colUserID + `
			WHERE tp.` + colTaskID + ` = ` + tableTasks + `.` + colID + `
		)
		FROM ` + tableTasks + `
		WHERE ` + tableTasks + `.` + colID + ` = ? AND ` + tableTasks + `.` + colDeleted + ` = 0`

		var n int64
		err := r.db.QueryRow(query, taskID).Scan(&n)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrTaskNotFound
		}
		if err != nil {
			return 0, err
		}
		return n, nil
	})
	if err != nil {
		return 0, fmt.Errorf("count participants: %w", err)
	}
	return n, nil
}

func (r *TaskParticipantsRepository) IsParticipant(taskID, userID int64) (bool, error) {
	ok, err := retryBusy(func() (bool, error) {
		query := `SELECT EXISTS(
			SELECT 1
			FROM ` + tableParticipants + ` AS tp
			JOIN ` + tableUsers + ` ON ` + tableUsers + `.` + colID + ` = tp.` + colUserID + `
			WHERE tp.` + colTaskID + ` = ` + tableTasks + `.` + colID + ` AND tp.` + colUserID + ` = ?
		)
		FROM ` + tableTasks + `
		WHERE ` + tableTasks + `.` + colID + ` = ? AND ` + tableTasks + `.` + colDeleted + ` = 0`

		var ok bool
		err := r.db.QueryRow(query, userID, taskID).Scan(&ok)
		if errors.Is(err, sql.ErrNoRows) {
			return false, ErrTaskNotFound
		}
		if err != nil {
			return false, err
		}
		return ok, nil
	})
	if err != nil {
		return false, fmt.Errorf("check participant: %w", err)
	}
	return ok, nil
}

func (r *TaskParticipantsRepository) Add(p model.Participant) error {
	err := r.runImmediateTxWithRetry(func(ctx context.Context, conn *sql.Conn) error {
		taskQuery := `SELECT 1 FROM ` + tableTasks + ` WHERE ` + colID + ` = ? AND ` + colDeleted + ` = 0`
		var one int
		err := conn.QueryRowContext(ctx, taskQuery, p.TaskID).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTaskNotFound
		}
		if err != nil {
			return err
		}

		userQuery := `SELECT 1 FROM ` + tableUsers + ` WHERE ` + colID + ` = ?`
		err = conn.QueryRowContext(ctx, userQuery, p.UserID).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		}
		if err != nil {
			return err
		}

		insertQuery := `INSERT INTO ` + tableParticipants + ` (` + colTaskID + `, ` + colUserID + `) VALUES (?, ?)
			ON CONFLICT (` + colTaskID + `, ` + colUserID + `) DO NOTHING`
		if _, err := conn.ExecContext(ctx, insertQuery, p.TaskID, p.UserID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("add participant: %w", err)
	}
	return nil
}

func (r *TaskParticipantsRepository) Remove(taskID, userID int64) error {
	err := r.runImmediateTxWithRetry(func(ctx context.Context, conn *sql.Conn) error {
		taskQuery := `SELECT 1 FROM ` + tableTasks + ` WHERE ` + colID + ` = ? AND ` + colDeleted + ` = 0`
		var one int
		err := conn.QueryRowContext(ctx, taskQuery, taskID).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTaskNotFound
		}
		if err != nil {
			return err
		}

		deleteQuery := `DELETE FROM ` + tableParticipants + ` WHERE ` + colTaskID + ` = ? AND ` + colUserID + ` = ?`
		if _, err := conn.ExecContext(ctx, deleteQuery, taskID, userID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("remove participant: %w", err)
	}
	return nil
}
