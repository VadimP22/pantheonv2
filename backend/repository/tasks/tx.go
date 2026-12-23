package tasks

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
)

var ErrConflict = errors.New("tasks: conflict")

var errTxState = errors.New("tasks: transaction state uncertain")

const (
	maxAttempts    = 5
	baseBackoff    = 10 * time.Millisecond
	maxBackoff     = 100 * time.Millisecond
	sqliteBaseMask = 0xff
)

func withConn(db *sql.DB, fn func(*sql.Conn) error) error {
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(backoff(attempt))
		}
		err := runConnOnce(db, fn)
		if err == nil {
			return nil
		}
		if isBusyError(err) {
			lastErr = err
			continue
		}
		return err
	}
	return fmt.Errorf("%w: %v", ErrConflict, lastErr)
}

func runConnOnce(db *sql.DB, fn func(*sql.Conn) error) error {
	conn, err := db.Conn(context.Background())
	if err != nil {
		return err
	}
	defer conn.Close()
	return fn(conn)
}

func withReadTx(db *sql.DB, fn func(*sql.Conn) error) error {
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(backoff(attempt))
		}
		err := runReadTx(db, fn)
		if err == nil {
			return nil
		}
		if isBusyError(err) {
			lastErr = err
			continue
		}
		return err
	}
	return fmt.Errorf("%w: %v", ErrConflict, lastErr)
}

func runReadTx(db *sql.DB, fn func(*sql.Conn) error) (err error) {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "BEGIN"); err != nil {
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
		if rbErr := rollback(ctx, conn); rbErr != nil {
			discardConn(conn)
			if err == nil {
				err = fmt.Errorf("rollback read transaction: %w", rbErr)
			}
		}
		txActive = false
	}()

	err = fn(conn)
	return err
}

func withTx(db *sql.DB, fn func(*sql.Conn) error) error {
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(backoff(attempt))
		}
		err := runTx(db, fn)
		if err == nil {
			return nil
		}
		if errors.Is(err, errTxState) {
			return err
		}
		if isBusyError(err) {
			lastErr = err
			continue
		}
		if isUniqueError(err) {
			return fmt.Errorf("%w: %v", ErrConflict, err)
		}
		return err
	}
	return fmt.Errorf("%w: %v", ErrConflict, lastErr)
}

func runTx(db *sql.DB, fn func(*sql.Conn) error) (err error) {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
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
