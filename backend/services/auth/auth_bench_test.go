package auth

import (
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"backend/internal/benchdb"
	model "backend/model/auth"
	repo "backend/repository/auth"
)

var (
	benchAuthServiceUserSink    model.User
	benchAuthServiceTokenSink   string
	benchAuthServiceExpiresSink time.Time
	benchAuthServiceErrSink     error
)

type benchAuthServiceSeedSession struct {
	Token     string
	ExpiresAt time.Time
	CreatedAt time.Time
}

type benchAuthServiceSeedConfig struct {
	Nickname     string
	PasswordHash string
	Sessions     []benchAuthServiceSeedSession
}

func benchAuthServiceBaseNow() time.Time {
	return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
}

func benchAuthServiceToken(index int) string {
	raw := make([]byte, sessionTokenBytes)
	binary.BigEndian.PutUint64(raw[len(raw)-8:], uint64(index+1))
	return base64.RawURLEncoding.EncodeToString(raw)
}

func benchAuthServicePasswordHash(b *testing.B, password string) string {
	b.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		b.Fatalf("bcrypt: %v", err)
	}
	return string(hash)
}

func benchAuthServiceNew(b *testing.B) (*AuthService, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(repo.New(db)), db
}

func benchAuthServiceSeed(b *testing.B, db *sql.DB, cfg benchAuthServiceSeedConfig) model.User {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида пользователя: %v", err)
	}
	defer tx.Rollback()

	createdAt := benchAuthServiceBaseNow()
	res, err := tx.Exec(
		"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, ?, ?)",
		cfg.Nickname, cfg.PasswordHash, createdAt.Format(time.RFC3339),
	)
	if err != nil {
		b.Fatalf("вставить пользователя: %v", err)
	}
	userID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id пользователя: %v", err)
	}

	for i, session := range cfg.Sessions {
		tokenHash, ok := hashToken(session.Token)
		if !ok {
			b.Fatalf("некорректный токен сессии %d", i+1)
		}
		if _, err := tx.Exec(
			"INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)",
			tokenHash, userID,
			session.ExpiresAt.UTC().Format(time.RFC3339),
			session.CreatedAt.UTC().Format(time.RFC3339),
		); err != nil {
			b.Fatalf("вставить сессию %d: %v", i+1, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид пользователя: %v", err)
	}
	return model.User{
		ID:           userID,
		Nickname:     cfg.Nickname,
		PasswordHash: cfg.PasswordHash,
		CreatedAt:    createdAt,
	}
}

func BenchmarkAuthServiceLogin(b *testing.B) {
	b.Run("неизвестный пользователь", func(b *testing.B) {
		svc, _ := benchAuthServiceNew(b)
		in := model.LoginInput{Nickname: "ghost", Password: "secret"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _, _, err := svc.Login(in)
			if !errors.Is(err, ErrInvalidCredentials) {
				b.Fatalf("Login: err = %v, ожидается ErrInvalidCredentials", err)
			}
			benchAuthServiceErrSink = err
		}
	})

	b.Run("валидный пользователь", func(b *testing.B) {
		svc, db := benchAuthServiceNew(b)
		hash := benchAuthServicePasswordHash(b, "s3cret")
		benchAuthServiceSeed(b, db, benchAuthServiceSeedConfig{
			Nickname:     "admin",
			PasswordHash: hash,
		})
		in := model.LoginInput{Nickname: "admin", Password: "s3cret"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			user, token, expires, err := svc.Login(in)
			if err != nil {
				b.Fatalf("Login: %v", err)
			}
			benchAuthServiceUserSink = user
			benchAuthServiceTokenSink = token
			benchAuthServiceExpiresSink = expires
		}
	})
}

func BenchmarkAuthServiceMe(b *testing.B) {
	b.Run("валидная сессия", func(b *testing.B) {
		svc, db := benchAuthServiceNew(b)
		setupNow := time.Now().UTC().Truncate(time.Second)
		token := benchAuthServiceToken(0)
		benchAuthServiceSeed(b, db, benchAuthServiceSeedConfig{
			Nickname:     "admin",
			PasswordHash: "x",
			Sessions: []benchAuthServiceSeedSession{{
				Token:     token,
				ExpiresAt: setupNow.Add(time.Hour),
				CreatedAt: setupNow,
			}},
		})

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			user, err := svc.Me(token)
			if err != nil {
				b.Fatalf("Me: %v", err)
			}
			benchAuthServiceUserSink = user
		}
	})

	b.Run("просроченная сессия", func(b *testing.B) {
		svc, db := benchAuthServiceNew(b)
		setupNow := time.Now().UTC().Truncate(time.Second)
		tokens := make([]string, b.N)
		sessions := make([]benchAuthServiceSeedSession, b.N)
		for i := 0; i < b.N; i++ {
			token := benchAuthServiceToken(i + 1)
			tokens[i] = token
			sessions[i] = benchAuthServiceSeedSession{
				Token:     token,
				ExpiresAt: setupNow.Add(-time.Hour),
				CreatedAt: setupNow.Add(-2 * time.Hour),
			}
		}
		benchAuthServiceSeed(b, db, benchAuthServiceSeedConfig{
			Nickname:     "admin",
			PasswordHash: "x",
			Sessions:     sessions,
		})

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := svc.Me(tokens[i])
			if !errors.Is(err, ErrUnauthorized) {
				b.Fatalf("Me: err = %v, ожидается ErrUnauthorized", err)
			}
			benchAuthServiceErrSink = err
		}
	})

	b.Run("отсутствующий токен", func(b *testing.B) {
		svc, _ := benchAuthServiceNew(b)
		token := benchAuthServiceToken(b.N + 1)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := svc.Me(token)
			if !errors.Is(err, ErrUnauthorized) {
				b.Fatalf("Me: err = %v, ожидается ErrUnauthorized", err)
			}
			benchAuthServiceErrSink = err
		}
	})
}

func BenchmarkAuthServiceLogout(b *testing.B) {
	svc, db := benchAuthServiceNew(b)
	setupNow := time.Now().UTC().Truncate(time.Second)
	tokens := make([]string, b.N)
	sessions := make([]benchAuthServiceSeedSession, b.N)
	for i := 0; i < b.N; i++ {
		token := benchAuthServiceToken(i + 1)
		tokens[i] = token
		sessions[i] = benchAuthServiceSeedSession{
			Token:     token,
			ExpiresAt: setupNow.Add(12 * time.Hour),
			CreatedAt: setupNow,
		}
	}
	benchAuthServiceSeed(b, db, benchAuthServiceSeedConfig{
		Nickname:     "admin",
		PasswordHash: "x",
		Sessions:     sessions,
	})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := svc.Logout(tokens[i])
		if err != nil {
			b.Fatalf("Logout: %v", err)
		}
		benchAuthServiceErrSink = err
	}
}
