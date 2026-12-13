package auth

import "time"

type User struct {
	ID           int64
	Nickname     string
	PasswordHash string
	CreatedAt    time.Time
}

type Session struct {
	TokenHash string
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
}

type LoginInput struct {
	Nickname string
	Password string
	Remember bool
}
