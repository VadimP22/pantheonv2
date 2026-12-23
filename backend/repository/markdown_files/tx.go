package markdown_files

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
)

var ErrConflict = errors.New("markdown_files: conflict")

const (
	maxWriteAttempts     = 5
	maxReadAttempts      = 5
	fileRemoveAttempts   = 20
	fileRemoveRetryDelay = 5 * time.Millisecond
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

func withWriteTx[T any](db *sql.DB, beginWrap, commitWrap, fnWrap string, fn func(*sql.Tx) (T, error)) (T, error) {
	var zero T
	var lastErr error
	for attempt := 0; attempt < maxWriteAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(backoff(attempt))
		}
		tx, err := db.Begin()
		if err != nil {
			if isUniqueError(err) {
				return zero, fmt.Errorf("%w: %v", ErrConflict, err)
			}
			if isBusyError(err) {
				lastErr = err
				continue
			}
			return zero, fmt.Errorf("%s: %w", beginWrap, err)
		}
		committed := false
		var result T
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					_ = tx.Rollback()
					panic(rec)
				}
			}()
			value, err := fn(tx)
			if err != nil {
				_ = tx.Rollback()
				if fnWrap != "" {
					err = fmt.Errorf("%s: %w", fnWrap, err)
				}
				lastErr = err
				return
			}
			if err := tx.Commit(); err != nil {
				_ = tx.Rollback()
				lastErr = fmt.Errorf("%s: %w", commitWrap, err)
				return
			}
			committed = true
			result = value
		}()
		if committed {
			return result, nil
		}
		if isUniqueError(lastErr) {
			return zero, fmt.Errorf("%w: %v", ErrConflict, lastErr)
		}
		if isBusyError(lastErr) {
			continue
		}
		return zero, lastErr
	}
	return zero, fmt.Errorf("%w: %v", ErrConflict, lastErr)
}
