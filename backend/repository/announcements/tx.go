package announcements

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
)

var ErrConflict = errors.New("announcements: conflict")

const (
	maxTxAttempts        = 5
	maxReadAttempts      = 5
	baseBackoff          = 10 * time.Millisecond
	maxBackoff           = 100 * time.Millisecond
	sqliteBaseMask       = 0xff
	sqliteBusyCode       = 5
	sqliteLockedCode     = 6
	sqliteUniqueCode     = 2067
	sqlitePrimaryKeyCode = 1555
)

func backoff(attempt int) time.Duration {
	d := baseBackoff << (attempt - 1)
	if d <= 0 || d > maxBackoff {
		return maxBackoff
	}
	return d
}

func isBusyError(err error) bool {
	var se *sqlite.Error
	if !errors.As(err, &se) {
		return false
	}
	code := se.Code() & sqliteBaseMask
	return code == sqliteBusyCode || code == sqliteLockedCode
}

func isUniqueError(err error) bool {
	var se *sqlite.Error
	if !errors.As(err, &se) {
		return false
	}
	code := se.Code()
	return code == sqliteUniqueCode || code == sqlitePrimaryKeyCode
}

func withReadRetry[T any](fn func() (T, error)) (T, error) {
	var zero T
	var lastErr error
	for attempt := 0; attempt < maxReadAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(backoff(attempt))
		}
		value, err := fn()
		if err == nil {
			return value, nil
		}
		if isUniqueError(err) {
			return zero, fmt.Errorf("%w: %v", ErrConflict, err)
		}
		if !isBusyError(err) {
			return zero, err
		}
		lastErr = err
	}
	return zero, fmt.Errorf("%w: %v", ErrConflict, lastErr)
}

func (r *AnnouncementRepository) runTxOnce(fn func(*sql.Tx) error) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin announcements transaction: %w", err)
	}
	committed := false
	defer func() {
		if rec := recover(); rec != nil {
			_ = tx.Rollback()
			panic(rec)
		}
		if !committed {
			_ = tx.Rollback()
		}
	}()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit announcements transaction: %w", err)
	}
	committed = true
	return nil
}

func (r *AnnouncementRepository) WithTx(fn func(*sql.Tx) error) error {
	var lastErr error
	for attempt := 0; attempt < maxTxAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(backoff(attempt))
		}
		err := r.runTxOnce(fn)
		if err == nil {
			return nil
		}
		if isUniqueError(err) {
			return fmt.Errorf("%w: %v", ErrConflict, err)
		}
		if isBusyError(err) {
			lastErr = err
			continue
		}
		return err
	}
	return fmt.Errorf("%w: %v", ErrConflict, lastErr)
}

func deleteMarkdownRowIfUnreferencedTx(tx *sql.Tx, markdownFileID int64) (string, bool, error) {
	var referenced bool
	if err := tx.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM announcements WHERE "+colMarkdownFileID+" = ? AND "+colDeleted+" = 0)", markdownFileID,
	).Scan(&referenced); err != nil {
		return "", false, fmt.Errorf("check announcement references for markdown file %d: %w", markdownFileID, err)
	}
	if referenced {
		return "", false, nil
	}
	var fileHash string
	err := tx.QueryRow(
		"SELECT "+colFileHash+" FROM markdown_files WHERE "+colID+" = ? AND "+colDeleted+" = 0", markdownFileID,
	).Scan(&fileHash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("get markdown file %d hash: %w", markdownFileID, err)
	}
	res, err := tx.Exec(
		"UPDATE markdown_files SET "+colDeleted+" = 1 WHERE "+colID+" = ? AND "+colDeleted+" = 0 AND NOT EXISTS (SELECT 1 FROM announcements WHERE "+colMarkdownFileID+" = ? AND "+colDeleted+" = 0)",
		markdownFileID, markdownFileID,
	)
	if err != nil {
		return "", false, fmt.Errorf("delete markdown file %d: %w", markdownFileID, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return "", false, fmt.Errorf("delete markdown file %d rows affected: %w", markdownFileID, err)
	}
	if n == 0 {
		return "", false, nil
	}
	return fileHash, true, nil
}
