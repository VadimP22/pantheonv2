package auth

import (
	"database/sql"
	"fmt"
	"time"

	model "backend/model/auth"
)

const (
	colUserID       = "id"
	colNickname     = "nickname"
	colPasswordHash = "password_hash"
	colCreatedAt    = "created_at"
	colTokenHash    = "token_hash"
	colSessionUser  = "user_id"
	colExpiresAt    = "expires_at"
)

var userColumns = colUserID + ", " + colNickname + ", " + colPasswordHash + ", " + colCreatedAt

// AuthRepository — репозиторий аутентификации (пользователи и сессии).
type AuthRepository struct {
	db *sql.DB
}

// New создаёт репозиторий аутентификации.
func New(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

// CountUsers возвращает число пользователей.
func (r *AuthRepository) CountUsers() (int64, error) {
	var total int64
	if err := r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&total); err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return total, nil
}

// CreateUser вставляет пользователя и возвращает созданную модель.
func (r *AuthRepository) CreateUser(nickname, passwordHash string) (model.User, error) {
	now := time.Now().UTC()
	res, err := r.db.Exec(
		"INSERT INTO users ("+colNickname+", "+colPasswordHash+", "+colCreatedAt+") VALUES (?, ?, ?)",
		nickname, passwordHash, now.Format(time.RFC3339),
	)
	if err != nil {
		return model.User{}, fmt.Errorf("insert user: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.User{}, fmt.Errorf("insert user: %w", err)
	}
	return model.User{ID: id, Nickname: nickname, PasswordHash: passwordHash, CreatedAt: now}, nil
}

// GetUserByNickname возвращает пользователя по никнейму (точное совпадение).
func (r *AuthRepository) GetUserByNickname(nickname string) (*model.User, error) {
	row := r.db.QueryRow(
		"SELECT "+userColumns+" FROM users WHERE "+colNickname+" = ?", nickname)
	return scanUser(row)
}

// CreateSession вставляет строку сессии.
func (r *AuthRepository) CreateSession(tokenHash string, userID int64, expiresAt, createdAt time.Time) error {
	_, err := r.db.Exec(
		"INSERT INTO sessions ("+colTokenHash+", "+colSessionUser+", "+colExpiresAt+", "+colCreatedAt+
			") VALUES (?, ?, ?, ?)",
		tokenHash, userID, expiresAt.UTC().Format(time.RFC3339), createdAt.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

// GetUserBySessionHash возвращает пользователя и время истечения сессии по хешу токена.
func (r *AuthRepository) GetUserBySessionHash(tokenHash string) (*model.User, time.Time, error) {
	row := r.db.QueryRow(
		"SELECT u."+colUserID+", u."+colNickname+", u."+colPasswordHash+", u."+colCreatedAt+
			", s."+colExpiresAt+
			" FROM sessions s JOIN users u ON u."+colUserID+" = s."+colSessionUser+
			" WHERE s."+colTokenHash+" = ?", tokenHash)
	var u model.User
	var userCreatedAt, expiresAt string
	if err := row.Scan(&u.ID, &u.Nickname, &u.PasswordHash, &userCreatedAt, &expiresAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, time.Time{}, err
		}
		return nil, time.Time{}, fmt.Errorf("scan session: %w", err)
	}
	u.CreatedAt, _ = time.Parse(time.RFC3339, userCreatedAt)
	exp, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("parse session expires_at: %w", err)
	}
	return &u, exp, nil
}

// DeleteSession удаляет строку сессии по хешу токена.
func (r *AuthRepository) DeleteSession(tokenHash string) error {
	if _, err := r.db.Exec("DELETE FROM sessions WHERE "+colTokenHash+" = ?", tokenHash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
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
	u.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return &u, nil
}
