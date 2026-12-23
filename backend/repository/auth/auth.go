package auth

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	model "backend/model/auth"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const (
	tableUsers    = "users"
	tableSessions = "sessions"

	colUserID         = "id"
	colNickname       = "nickname"
	colPasswordHash   = "password_hash"
	colCreatedAt      = "created_at"
	colTokenHash      = "token_hash"
	colSessionUser    = "user_id"
	colExpiresAt      = "expires_at"
	busyRetryAttempts = 2
	busyRetryDelay    = 50 * time.Millisecond
)

var (
	ErrNicknameTaken = errors.New("auth: nickname already taken")
	ErrUserNotFound  = errors.New("auth: user not found")
)

var userColumns = colUserID + ", " + colNickname + ", " + colPasswordHash + ", " + colCreatedAt

type AuthRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) CountUsers() (int64, error) {
	total, err := retryBusy(func() (int64, error) {
		var total int64
		if err := r.db.QueryRow("SELECT COUNT(*) FROM " + tableUsers).Scan(&total); err != nil {
			return 0, err
		}
		return total, nil
	})
	if err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return total, nil
}

func (r *AuthRepository) CreateUser(nickname, passwordHash string) (model.User, error) {
	now := time.Now().UTC()
	res, err := r.exec(
		"INSERT INTO "+tableUsers+" ("+colNickname+", "+colPasswordHash+", "+colCreatedAt+") VALUES (?, ?, ?)",
		nickname, passwordHash, now.Format(time.RFC3339),
	)
	if err != nil {
		if isUniqueConstraint(err) {
			return model.User{}, fmt.Errorf("insert user: %w: %v", ErrNicknameTaken, err)
		}
		return model.User{}, fmt.Errorf("insert user: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.User{}, fmt.Errorf("insert user: %w", err)
	}
	return model.User{ID: id, Nickname: nickname, PasswordHash: passwordHash, CreatedAt: now}, nil
}

func (r *AuthRepository) GetUserByNickname(nickname string) (*model.User, error) {
	return retryBusy(func() (*model.User, error) {
		row := r.db.QueryRow(
			"SELECT "+userColumns+" FROM "+tableUsers+" WHERE "+colNickname+" = ?", nickname)
		return scanUser(row)
	})
}

func (r *AuthRepository) CreateSession(tokenHash string, userID int64, expiresAt, createdAt time.Time) error {
	res, err := r.exec(
		"INSERT INTO "+tableSessions+" ("+colTokenHash+", "+colSessionUser+", "+colExpiresAt+", "+colCreatedAt+
			") SELECT ?, ?, ?, ? WHERE EXISTS (SELECT 1 FROM "+tableUsers+" WHERE "+tableUsers+"."+colUserID+" = ?)",
		tokenHash, userID, expiresAt.UTC().Format(time.RFC3339), createdAt.UTC().Format(time.RFC3339), userID,
	)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("insert session rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("create session: %w", ErrUserNotFound)
	}
	return nil
}

func (r *AuthRepository) GetUserBySessionHash(tokenHash string) (*model.User, time.Time, error) {
	var u model.User
	var userCreatedAt, expiresAt string
	_, err := retryBusy(func() (struct{}, error) {
		var scanned model.User
		var scannedCreatedAt, scannedExpiresAt string
		row := r.db.QueryRow(
			"SELECT u."+colUserID+", u."+colNickname+", u."+colPasswordHash+", u."+colCreatedAt+
				", s."+colExpiresAt+
				" FROM "+tableSessions+" s JOIN "+tableUsers+" u ON u."+colUserID+" = s."+colSessionUser+
				" WHERE s."+colTokenHash+" = ?", tokenHash)
		if err := row.Scan(
			&scanned.ID, &scanned.Nickname, &scanned.PasswordHash,
			&scannedCreatedAt, &scannedExpiresAt,
		); err != nil {
			return struct{}{}, err
		}
		u = scanned
		userCreatedAt = scannedCreatedAt
		expiresAt = scannedExpiresAt
		return struct{}{}, nil
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, time.Time{}, err
		}
		return nil, time.Time{}, fmt.Errorf("scan session: %w", err)
	}
	u.CreatedAt, err = time.Parse(time.RFC3339, userCreatedAt)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("parse user created_at: %w", err)
	}
	exp, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("parse session expires_at: %w", err)
	}
	return &u, exp, nil
}

func (r *AuthRepository) DeleteSession(tokenHash string) error {
	if _, err := r.exec("DELETE FROM "+tableSessions+" WHERE "+colTokenHash+" = ?", tokenHash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (r *AuthRepository) DeleteExpiredSession(tokenHash string, now time.Time) error {
	if _, err := r.exec(
		"DELETE FROM "+tableSessions+" WHERE "+colTokenHash+" = ? AND unixepoch("+colExpiresAt+") <= ?",
		tokenHash, now.Unix(),
	); err != nil {
		return fmt.Errorf("delete expired session: %w", err)
	}
	return nil
}

func (r *AuthRepository) DeleteExpiredSessions(now time.Time) (int64, error) {
	res, err := r.exec(
		"DELETE FROM "+tableSessions+" WHERE unixepoch("+colExpiresAt+") <= ?",
		now.Unix(),
	)
	if err != nil {
		return 0, fmt.Errorf("delete expired sessions: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("delete expired sessions rows affected: %w", err)
	}
	return n, nil
}

func (r *AuthRepository) DeleteOrphanSession(tokenHash string) error {
	orphan, err := retryBusy(func() (bool, error) {
		var exists bool
		if err := r.db.QueryRow(
			"SELECT EXISTS (SELECT 1 FROM "+tableSessions+" WHERE "+colTokenHash+" = ? AND NOT EXISTS (SELECT 1 FROM "+tableUsers+" WHERE "+tableUsers+"."+colUserID+" = "+tableSessions+"."+colSessionUser+"))",
			tokenHash,
		).Scan(&exists); err != nil {
			return false, err
		}
		return exists, nil
	})
	if err != nil {
		return fmt.Errorf("check orphan session: %w", err)
	}
	if !orphan {
		return nil
	}
	if _, err := r.exec(
		"DELETE FROM "+tableSessions+" WHERE "+colTokenHash+" = ? AND NOT EXISTS (SELECT 1 FROM "+tableUsers+" WHERE "+tableUsers+"."+colUserID+" = "+tableSessions+"."+colSessionUser+")",
		tokenHash,
	); err != nil {
		return fmt.Errorf("delete orphan session: %w", err)
	}
	return nil
}

func (r *AuthRepository) exec(query string, args ...any) (sql.Result, error) {
	return retryBusy(func() (sql.Result, error) {
		return r.db.Exec(query, args...)
	})
}

func retryBusy[T any](fn func() (T, error)) (T, error) {
	var zero T
	for attempt := 0; attempt < busyRetryAttempts; attempt++ {
		result, err := fn()
		if err == nil || !isBusyOrLocked(err) {
			return result, err
		}
		if attempt == busyRetryAttempts-1 {
			return zero, err
		}
		time.Sleep(busyRetryDelay)
	}
	return zero, errors.New("auth: retry exhausted")
}

func isBusyOrLocked(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	primary := sqliteErr.Code() & 0xff
	return primary == sqlite3.SQLITE_BUSY || primary == sqlite3.SQLITE_LOCKED
}

func isUniqueConstraint(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}

func scanUser(row interface{ Scan(...interface{}) error }) (*model.User, error) {
	var u model.User
	var createdAt string
	if err := row.Scan(&u.ID, &u.Nickname, &u.PasswordHash, &createdAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, fmt.Errorf("scan user: %w", err)
	}
	parsed, err := time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse user created_at: %w", err)
	}
	u.CreatedAt = parsed
	return &u, nil
}
