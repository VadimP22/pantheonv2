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

	retryBaseBackoff = 10 * time.Millisecond
	retryMaxBackoff  = 50 * time.Millisecond
	retryJitterMax   = 10 * time.Millisecond
)

var (
	ErrTaskNotFound = errors.New("task_participants: task not found")
	ErrUserNotFound = errors.New("task_participants: user not found")
	ErrConflict     = errors.New("task_participants: conflict")
	errTxState      = errors.New("task_participants: transaction state uncertain")

	readRetryBudget  = 1 * time.Second
	writeRetryBudget = 3 * time.Second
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

func nextDelay(attempt int) time.Duration {
	shift := attempt - 1
	if shift < 0 {
		shift = 0
	}
	if shift > 8 {
		shift = 8
	}
	d := retryBaseBackoff << uint(shift)
	if d <= 0 || d > retryMaxBackoff {
		d = retryMaxBackoff
	}
	jitter := time.Duration(time.Now().UnixNano() % int64(retryJitterMax+1))
	return d + jitter
}

func retryBusy(ctx context.Context, budget time.Duration, run func(context.Context) error) error {
	deadline := time.Now().Add(budget)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var lastErr error
	for attempt := 0; ; attempt++ {
		err := run(ctx)
		if err == nil {
			return nil
		}
		if errors.Is(err, errTxState) || !isBusyError(err) {
			return err
		}
		lastErr = err
		remaining := time.Until(deadline)
		if remaining <= 0 || ctx.Err() != nil {
			return fmt.Errorf("%w: %v", ErrConflict, lastErr)
		}
		delay := nextDelay(attempt + 1)
		if delay > remaining {
			delay = remaining
		}
		if delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return fmt.Errorf("%w: %v", ErrConflict, lastErr)
			case <-timer.C:
			}
		}
		if ctx.Err() != nil || !time.Now().Before(deadline) {
			return fmt.Errorf("%w: %v", ErrConflict, lastErr)
		}
	}
}

func rollback(conn *sql.Conn) error {
	_, err := conn.ExecContext(context.Background(), "ROLLBACK")
	return err
}

func discardConn(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
}

func (r *TaskParticipantsRepository) runImmediateTx(ctx context.Context, fn func(ctx context.Context, conn *sql.Conn) error) (err error) {
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}

	txActive := true
	defer func() {
		if r := recover(); r != nil {
			if txActive {
				if rbErr := rollback(conn); rbErr != nil {
					discardConn(conn)
				}
				txActive = false
			}
			panic(r)
		}
		if !txActive {
			return
		}
		if err != nil {
			if rbErr := rollback(conn); rbErr != nil {
				discardConn(conn)
				err = fmt.Errorf("%w: rollback failed after %v: %v", errTxState, err, rbErr)
			}
			txActive = false
			return
		}
		if _, cErr := conn.ExecContext(ctx, "COMMIT"); cErr != nil {
			if rbErr := rollback(conn); rbErr != nil {
				discardConn(conn)
				err = fmt.Errorf("%w: commit failed after %v: %v", errTxState, cErr, rbErr)
				txActive = false
				return
			}
			txActive = false
			err = cErr
			return
		}
		txActive = false
	}()

	err = fn(ctx, conn)
	return err
}

func (r *TaskParticipantsRepository) runImmediateTxWithRetry(ctx context.Context, fn func(ctx context.Context, conn *sql.Conn) error) error {
	return retryBusy(ctx, writeRetryBudget, func(ctx context.Context) error {
		return r.runImmediateTx(ctx, fn)
	})
}

func (r *TaskParticipantsRepository) CountByTask(taskID int64) (int64, error) {
	var n int64
	err := retryBusy(context.Background(), readRetryBudget, func(ctx context.Context) error {
		query := `SELECT (
			SELECT COUNT(*)
			FROM ` + tableParticipants + ` AS tp
			JOIN ` + tableUsers + ` ON ` + tableUsers + `.` + colID + ` = tp.` + colUserID + `
			WHERE tp.` + colTaskID + ` = ` + tableTasks + `.` + colID + ` AND tp.` + colDeleted + ` = 0
		)
		FROM ` + tableTasks + `
		WHERE ` + tableTasks + `.` + colID + ` = ? AND ` + tableTasks + `.` + colDeleted + ` = 0`

		err := r.db.QueryRowContext(ctx, query, taskID).Scan(&n)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTaskNotFound
		}
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("count participants: %w", err)
	}
	return n, nil
}

func (r *TaskParticipantsRepository) IsParticipant(taskID, userID int64) (bool, error) {
	var ok bool
	err := retryBusy(context.Background(), readRetryBudget, func(ctx context.Context) error {
		query := `SELECT EXISTS(
			SELECT 1
			FROM ` + tableParticipants + ` AS tp
			JOIN ` + tableUsers + ` ON ` + tableUsers + `.` + colID + ` = tp.` + colUserID + `
			WHERE tp.` + colTaskID + ` = ` + tableTasks + `.` + colID + ` AND tp.` + colUserID + ` = ? AND tp.` + colDeleted + ` = 0
		)
		FROM ` + tableTasks + `
		WHERE ` + tableTasks + `.` + colID + ` = ? AND ` + tableTasks + `.` + colDeleted + ` = 0`

		err := r.db.QueryRowContext(ctx, query, userID, taskID).Scan(&ok)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTaskNotFound
		}
		return err
	})
	if err != nil {
		return false, fmt.Errorf("check participant: %w", err)
	}
	return ok, nil
}

func (r *TaskParticipantsRepository) Add(p model.Participant) error {
	err := r.runImmediateTxWithRetry(context.Background(), func(ctx context.Context, conn *sql.Conn) error {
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
			ON CONFLICT (` + colTaskID + `, ` + colUserID + `) WHERE ` + colDeleted + ` = 0 DO NOTHING`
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
	err := r.runImmediateTxWithRetry(context.Background(), func(ctx context.Context, conn *sql.Conn) error {
		taskQuery := `SELECT 1 FROM ` + tableTasks + ` WHERE ` + colID + ` = ? AND ` + colDeleted + ` = 0`
		var one int
		err := conn.QueryRowContext(ctx, taskQuery, taskID).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTaskNotFound
		}
		if err != nil {
			return err
		}

		deleteQuery := `UPDATE ` + tableParticipants + ` SET ` + colDeleted + ` = 1 WHERE ` + colTaskID + ` = ? AND ` + colUserID + ` = ? AND ` + colDeleted + ` = 0`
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
