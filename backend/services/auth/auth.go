package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	model "backend/model/auth"
	repo "backend/repository/auth"
)

const (
	// sessionTTL — время жизни обычной сессии.
	sessionTTL = 12 * time.Hour
	// sessionTTLRemember — время жизни сессии при «Запомнить меня».
	sessionTTLRemember = 30 * 24 * time.Hour
	// sessionTokenBytes — длина случайного токена сессии в байтах.
	sessionTokenBytes = 32
)

var (
	// ErrInvalidCredentials — неверный никнейм или пароль.
	ErrInvalidCredentials = errors.New("auth: invalid credentials")
	// ErrUnauthorized — отсутствующая/невалидная/просроченная сессия.
	ErrUnauthorized = errors.New("auth: unauthorized")
	// ErrInvalidInput — некорректные входные данные.
	ErrInvalidInput = errors.New("auth: invalid input")
)

// AuthService — сервис аутентификации.
type AuthService struct {
	repo *repo.AuthRepository
}

// New создаёт сервис аутентификации.
func New(r *repo.AuthRepository) *AuthService {
	return &AuthService{repo: r}
}

// Login проверяет учётные данные, создаёт сессию и возвращает пользователя,
// сырой токен и время истечения сессии.
func (s *AuthService) Login(in model.LoginInput) (model.User, string, time.Time, error) {
	if in.Nickname == "" || in.Password == "" {
		return model.User{}, "", time.Time{}, fmt.Errorf("%w: nickname and password are required", ErrInvalidInput)
	}

	user, err := s.repo.GetUserByNickname(in.Nickname)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, "", time.Time{}, ErrInvalidCredentials
		}
		return model.User{}, "", time.Time{}, fmt.Errorf("get user by nickname: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		return model.User{}, "", time.Time{}, ErrInvalidCredentials
	}

	token, err := generateToken()
	if err != nil {
		return model.User{}, "", time.Time{}, fmt.Errorf("generate session token: %w", err)
	}

	now := time.Now().UTC()
	ttl := sessionTTL
	if in.Remember {
		ttl = sessionTTLRemember
	}
	expiresAt := now.Add(ttl)
	if err := s.repo.CreateSession(hashToken(token), user.ID, expiresAt, now); err != nil {
		return model.User{}, "", time.Time{}, fmt.Errorf("create session: %w", err)
	}

	return *user, token, expiresAt, nil
}

// Me возвращает пользователя по сырому токену сессии.
func (s *AuthService) Me(token string) (model.User, error) {
	if token == "" {
		return model.User{}, ErrUnauthorized
	}
	hash := hashToken(token)
	user, expiresAt, err := s.repo.GetUserBySessionHash(hash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, ErrUnauthorized
		}
		return model.User{}, fmt.Errorf("get session: %w", err)
	}
	if !time.Now().UTC().Before(expiresAt) {
		// Просроченную сессию удаляем лениво.
		if err := s.repo.DeleteSession(hash); err != nil {
			return model.User{}, fmt.Errorf("delete expired session: %w", err)
		}
		return model.User{}, ErrUnauthorized
	}
	return *user, nil
}

// Logout удаляет сессию по сырому токену (идемпотентно).
func (s *AuthService) Logout(token string) error {
	if token == "" {
		return nil
	}
	if err := s.repo.DeleteSession(hashToken(token)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// generateToken возвращает случайный токен сессии в base64url без padding.
func generateToken() (string, error) {
	buf := make([]byte, sessionTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// hashToken возвращает hex(SHA-256(сырых байт токена)).
func hashToken(token string) string {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		// Токен не в нашем формате: хешируем строку как есть — совпадения в БД не будет.
		sum := sha256.Sum256([]byte(token))
		return hex.EncodeToString(sum[:])
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
