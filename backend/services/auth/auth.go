package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"

	model "backend/model/auth"
	repo "backend/repository/auth"
)

const (
	sessionTTL         = 12 * time.Hour
	sessionTTLRemember = 30 * 24 * time.Hour
	sessionTokenBytes  = 32
	dummyPasswordHash  = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"
)

var comparePassword = bcrypt.CompareHashAndPassword

var (
	ErrInvalidCredentials = errors.New("auth: invalid credentials")
	ErrUnauthorized       = errors.New("auth: unauthorized")
	ErrInvalidInput       = errors.New("auth: invalid input")
)

type authRepository interface {
	GetUserByNickname(nickname string) (*model.User, error)
	CreateSession(tokenHash string, userID int64, expiresAt, createdAt time.Time) error
	GetUserBySessionHash(tokenHash string) (*model.User, time.Time, error)
	DeleteSession(tokenHash string) error
	DeleteExpiredSession(tokenHash string, now time.Time) error
	DeleteOrphanSession(tokenHash string) error
	DeleteExpiredSessions(now time.Time) (int64, error)
}

type AuthService struct {
	repo authRepository
}

func New(r *repo.AuthRepository) *AuthService {
	return &AuthService{repo: r}
}

func (s *AuthService) Login(in model.LoginInput) (model.User, string, time.Time, error) {
	if in.Nickname == "" || in.Password == "" {
		return model.User{}, "", time.Time{}, fmt.Errorf("%w: nickname and password are required", ErrInvalidInput)
	}

	user, err := s.repo.GetUserByNickname(in.Nickname)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			_ = comparePassword([]byte(dummyPasswordHash), []byte(in.Password))
			return model.User{}, "", time.Time{}, ErrInvalidCredentials
		}
		return model.User{}, "", time.Time{}, fmt.Errorf("get user by nickname: %w", err)
	}

	if err := comparePassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		return model.User{}, "", time.Time{}, ErrInvalidCredentials
	}

	now := time.Now().UTC()
	if _, err := s.repo.DeleteExpiredSessions(now); err != nil {
		log.Printf("auth: cleanup expired sessions: %v", err)
	}

	token, err := generateToken()
	if err != nil {
		return model.User{}, "", time.Time{}, fmt.Errorf("generate session token: %w", err)
	}

	ttl := sessionTTL
	if in.Remember {
		ttl = sessionTTLRemember
	}
	expiresAt := now.Add(ttl)
	if err := s.repo.CreateSession(hashToken(token), user.ID, expiresAt, now); err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return model.User{}, "", time.Time{}, ErrInvalidCredentials
		}
		return model.User{}, "", time.Time{}, fmt.Errorf("create session: %w", err)
	}

	return *user, token, expiresAt, nil
}

func (s *AuthService) Me(token string) (model.User, error) {
	if token == "" {
		return model.User{}, ErrUnauthorized
	}
	hash := hashToken(token)
	user, expiresAt, err := s.repo.GetUserBySessionHash(hash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			_ = s.repo.DeleteOrphanSession(hash)
			return model.User{}, ErrUnauthorized
		}
		return model.User{}, fmt.Errorf("get session: %w", err)
	}
	now := time.Now().UTC()
	if !now.Before(expiresAt) {
		if err := s.repo.DeleteExpiredSession(hash, now); err != nil {
			return model.User{}, fmt.Errorf("delete expired session: %w", err)
		}
		return model.User{}, ErrUnauthorized
	}
	return *user, nil
}

func (s *AuthService) Logout(token string) error {
	if token == "" {
		return nil
	}
	if err := s.repo.DeleteSession(hashToken(token)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func generateToken() (string, error) {
	buf := make([]byte, sessionTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(token string) string {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		sum := sha256.Sum256([]byte(token))
		return hex.EncodeToString(sum[:])
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
