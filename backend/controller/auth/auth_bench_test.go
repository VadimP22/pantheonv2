package auth

import (
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"backend/internal/benchdb"
	"backend/lib"
	model "backend/model/auth"
	repo "backend/repository/auth"
	svc "backend/services/auth"
)

var benchAuthControllerResponseSink *httptest.ResponseRecorder

type benchAuthControllerSeedSession struct {
	Token     string
	ExpiresAt time.Time
	CreatedAt time.Time
}

type benchAuthControllerSeedConfig struct {
	Nickname     string
	PasswordHash string
	Sessions     []benchAuthControllerSeedSession
}

func benchAuthControllerNow() time.Time {
	return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
}

func benchAuthControllerTokenHash(token string) string {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		sum := sha256.Sum256([]byte(token))
		return hex.EncodeToString(sum[:])
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func benchAuthControllerTokens(count int) []string {
	tokens := make([]string, count)
	for i := 0; i < count; i++ {
		tokens[i] = base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("bench-token-%d", i+1)))
	}
	return tokens
}

func benchAuthControllerPasswordHash(b *testing.B, password string) string {
	b.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		b.Fatalf("bcrypt: %v", err)
	}
	return string(hash)
}

func benchAuthControllerNewEnv(b *testing.B) (*http.ServeMux, *AuthController, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	r := repo.New(db)
	ctrl := New(svc.New(r))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, ctrl, db
}

func benchAuthControllerSeed(b *testing.B, db *sql.DB, cfg benchAuthControllerSeedConfig) model.User {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида auth-контроллера: %v", err)
	}
	defer tx.Rollback()

	createdAt := benchAuthControllerNow()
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
		if _, err := tx.Exec(
			"INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)",
			benchAuthControllerTokenHash(session.Token), userID,
			session.ExpiresAt.UTC().Format(time.RFC3339),
			session.CreatedAt.UTC().Format(time.RFC3339),
		); err != nil {
			b.Fatalf("вставить сессию %d: %v", i+1, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид auth-контроллера: %v", err)
	}
	return model.User{
		ID:           userID,
		Nickname:     cfg.Nickname,
		PasswordHash: cfg.PasswordHash,
		CreatedAt:    createdAt,
	}
}

func BenchmarkAuthControllerLogin(b *testing.B) {
	b.Run("успешный вход", func(b *testing.B) {
		mux, _, db := benchAuthControllerNewEnv(b)
		hash := benchAuthControllerPasswordHash(b, "s3cret")
		benchAuthControllerSeed(b, db, benchAuthControllerSeedConfig{
			Nickname:     "admin",
			PasswordHash: hash,
		})
		body := `{"nickname":"admin","password":"s3cret"}`

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
			}
			benchAuthControllerResponseSink = rec
		}
	})

	b.Run("битый json", func(b *testing.B) {
		mux, _, _ := benchAuthControllerNewEnv(b)
		body := `{`

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
			benchAuthControllerResponseSink = rec
		}
	})

	b.Run("пустые учётные данные", func(b *testing.B) {
		mux, _, _ := benchAuthControllerNewEnv(b)
		body := `{"nickname":"","password":""}`

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
			benchAuthControllerResponseSink = rec
		}
	})

	b.Run("неверный пароль", func(b *testing.B) {
		mux, ctrl, db := benchAuthControllerNewEnv(b)
		hash := benchAuthControllerPasswordHash(b, "s3cret")
		benchAuthControllerSeed(b, db, benchAuthControllerSeedConfig{
			Nickname:     "admin",
			PasswordHash: hash,
		})
		ctrl.limiter = newLoginLimiter(1_000_000, 1_000_000, loginWindow, func() time.Time {
			return benchAuthControllerNow()
		})
		body := `{"nickname":"admin","password":"wrong"}`

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
			}
			benchAuthControllerResponseSink = rec
		}
	})
}

func BenchmarkAuthControllerLogout(b *testing.B) {
	b.Run("с cookie", func(b *testing.B) {
		mux, _, db := benchAuthControllerNewEnv(b)
		setupNow := time.Now().UTC().Truncate(time.Second)
		tokens := benchAuthControllerTokens(b.N)
		sessions := make([]benchAuthControllerSeedSession, b.N)
		cookies := make([]*http.Cookie, b.N)
		for i := 0; i < b.N; i++ {
			sessions[i] = benchAuthControllerSeedSession{
				Token:     tokens[i],
				ExpiresAt: setupNow.Add(12 * time.Hour),
				CreatedAt: setupNow,
			}
			cookies[i] = &http.Cookie{Name: lib.SessionCookieName, Value: tokens[i]}
		}
		benchAuthControllerSeed(b, db, benchAuthControllerSeedConfig{
			Nickname:     "admin",
			PasswordHash: "x",
			Sessions:     sessions,
		})

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
			req.AddCookie(cookies[i])
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusNoContent {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
			}
			benchAuthControllerResponseSink = rec
		}
	})

	b.Run("без cookie", func(b *testing.B) {
		mux, _, _ := benchAuthControllerNewEnv(b)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusNoContent {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
			}
			benchAuthControllerResponseSink = rec
		}
	})
}

func BenchmarkAuthControllerMe(b *testing.B) {
	b.Run("валидная сессия", func(b *testing.B) {
		mux, _, db := benchAuthControllerNewEnv(b)
		setupNow := time.Now().UTC().Truncate(time.Second)
		token := benchAuthControllerTokens(1)[0]
		cookie := &http.Cookie{Name: lib.SessionCookieName, Value: token}
		benchAuthControllerSeed(b, db, benchAuthControllerSeedConfig{
			Nickname:     "admin",
			PasswordHash: "x",
			Sessions: []benchAuthControllerSeedSession{{
				Token:     token,
				ExpiresAt: setupNow.Add(time.Hour),
				CreatedAt: setupNow,
			}},
		})

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
			req.AddCookie(cookie)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
			}
			benchAuthControllerResponseSink = rec
		}
	})

	b.Run("без cookie", func(b *testing.B) {
		mux, _, _ := benchAuthControllerNewEnv(b)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
			}
			benchAuthControllerResponseSink = rec
		}
	})

	b.Run("неизвестная cookie", func(b *testing.B) {
		mux, _, _ := benchAuthControllerNewEnv(b)
		cookie := &http.Cookie{Name: lib.SessionCookieName, Value: "unknown-bench-token"}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
			req.AddCookie(cookie)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
			}
			benchAuthControllerResponseSink = rec
		}
	})

	b.Run("просроченная cookie", func(b *testing.B) {
		mux, _, db := benchAuthControllerNewEnv(b)
		setupNow := time.Now().UTC().Truncate(time.Second)
		tokens := benchAuthControllerTokens(b.N)
		sessions := make([]benchAuthControllerSeedSession, b.N)
		cookies := make([]*http.Cookie, b.N)
		for i := 0; i < b.N; i++ {
			sessions[i] = benchAuthControllerSeedSession{
				Token:     tokens[i],
				ExpiresAt: setupNow.Add(-time.Hour),
				CreatedAt: setupNow.Add(-2 * time.Hour),
			}
			cookies[i] = &http.Cookie{Name: lib.SessionCookieName, Value: tokens[i]}
		}
		benchAuthControllerSeed(b, db, benchAuthControllerSeedConfig{
			Nickname:     "admin",
			PasswordHash: "x",
			Sessions:     sessions,
		})

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
			req.AddCookie(cookies[i])
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
			}
			benchAuthControllerResponseSink = rec
		}
	})
}
