package stockpiles

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
)

var ErrConflict = errors.New("stockpiles: conflict")

var errTxState = errors.New("stockpiles: transaction state uncertain")

const (
	readRetryBudget  = 1 * time.Second
	writeRetryBudget = 3 * time.Second
	baseBackoff      = 10 * time.Millisecond
	maxBackoff       = 50 * time.Millisecond
	jitterMax        = 10 * time.Millisecond
	sqliteBaseMask   = 0xff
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

func withTx(db *sql.DB, fn func(*sql.Conn) error) error {
	err := retry(func() error {
		return runTx(db, "BEGIN IMMEDIATE", fn)
	}, writeRetryBudget)
	if err == nil {
		return nil
	}
	if errors.Is(err, errTxState) {
		return err
	}
	if isUniqueError(err) {
		return fmt.Errorf("%w: %v", ErrConflict, err)
	}
	return err
}

func withReadTx(db *sql.DB, fn func(*sql.Conn) error) error {
	return retry(func() error {
		return runTx(db, "BEGIN", fn)
	}, readRetryBudget)
}

func runTx(db *sql.DB, beginStmt string, fn func(*sql.Conn) error) (err error) {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, beginStmt); err != nil {
		return err
	}

	txActive := true
	defer func() {
		if r := recover(); r != nil {
			if txActive {
				if rbErr := rollback(ctx, conn); rbErr != nil {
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
			if rbErr := rollback(ctx, conn); rbErr != nil {
				discardConn(conn)
				err = fmt.Errorf("%w: rollback failed after %v: %v", errTxState, err, rbErr)
			}
			txActive = false
			return
		}
		if _, cErr := conn.ExecContext(ctx, "COMMIT"); cErr != nil {
			if rbErr := rollback(ctx, conn); rbErr != nil {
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

	err = fn(conn)
	return err
}

func rollback(ctx context.Context, conn *sql.Conn) error {
	_, err := conn.ExecContext(ctx, "ROLLBACK")
	return err
}

func discardConn(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
}

func isBusyError(err error) bool {
	var se *sqlite.Error
	if !errors.As(err, &se) {
		return false
	}
	code := se.Code() & sqliteBaseMask
	return code == 5 || code == 6
}

func isUniqueError(err error) bool {
	var se *sqlite.Error
	if !errors.As(err, &se) {
		return false
	}
	code := se.Code()
	return code == 2067 || code == 1555
}
