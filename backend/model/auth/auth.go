package auth

import "time"

// User — учётная запись пользователя.
type User struct {
	ID           int64
	Nickname     string
	PasswordHash string
	CreatedAt    time.Time
}

// Session — серверная сессия пользователя.
type Session struct {
	TokenHash string
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
}

// LoginInput — входные данные входа.
type LoginInput struct {
	Nickname string
	Password string
	Remember bool
}
