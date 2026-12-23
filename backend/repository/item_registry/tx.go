package item_registry

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
)

var ErrConflict = errors.New("item_registry: conflict")

const (
	readRetryBudget = 1 * time.Second
	baseBackoff     = 10 * time.Millisecond
	maxBackoff      = 50 * time.Millisecond
	jitterMax       = 10 * time.Millisecond
	sqliteBaseMask  = 0xff
)

func retry(run func() error, budget time.Duration) error {
	start := time.Now()
	var lastErr error
	calls := 0
	for {
		if calls > 0 {
			elapsed := time.Since(start)
			if elapsed >= budget {
				return fmt.Errorf("%w: %v", ErrConflict, lastErr)
			}
			delay := nextDelay(calls)
			remaining := budget - elapsed
			if delay > remaining {
				delay = remaining
			}
			if delay > 0 {
				time.Sleep(delay)
			}
			if time.Since(start) >= budget {
				return fmt.Errorf("%w: %v", ErrConflict, lastErr)
			}
		}
		calls++
		err := run()
		if err == nil {
			return nil
		}
		if !isBusyError(err) {
			return err
		}
		lastErr = err
		if time.Since(start) >= budget {
			return fmt.Errorf("%w: %v", ErrConflict, lastErr)
		}
	}
}

func nextDelay(attempt int) time.Duration {
	shift := attempt - 1
	if shift < 0 {
		shift = 0
	}
	if shift > 8 {
		shift = 8
	}
	d := baseBackoff << shift
	if d <= 0 || d > maxBackoff {
		d = maxBackoff
	}
	jitter := time.Duration(time.Now().UnixNano() % int64(jitterMax+1))
	return d + jitter
}

func withConn(db *sql.DB, fn func(*sql.Conn) error) error {
	return retry(func() error {
		return runConnOnce(db, fn)
	}, readRetryBudget)
}

func runConnOnce(db *sql.DB, fn func(*sql.Conn) error) (err error) {
	conn, err := db.Conn(context.Background())
	if err != nil {
		return err
	}
	defer conn.Close()
	return fn(conn)
}

func isBusyError(err error) bool {
	var se *sqlite.Error
	if !errors.As(err, &se) {
		return false
	}
	code := se.Code() & sqliteBaseMask
	return code == 5 || code == 6
}
