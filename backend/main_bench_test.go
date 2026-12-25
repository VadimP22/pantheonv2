package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"backend/internal/benchdb"
	"backend/lib"
)

var (
	benchMainHandlerSink  http.Handler
	benchMainRecorderSink *httptest.ResponseRecorder
)

func benchMainSeedFixture(b *testing.B, db *sql.DB) *http.Cookie {
	b.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte("s3cret"), bcrypt.DefaultCost)
	if err != nil {
		b.Fatalf("захэшировать пароль: %v", err)
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		b.Fatalf("сгенерировать токен сессии: %v", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256(raw)
	tokenHash := hex.EncodeToString(sum[:])

	now := time.Now().UTC()
	expiresAt := now.Add(12 * time.Hour)
	if !expiresAt.After(now) {
		b.Fatalf("срок действия сессии = %v, ожидается в будущем", expiresAt)
	}
	createdAt := now.Format(time.RFC3339)
	expires := expiresAt.Format(time.RFC3339)

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида фикстуры: %v", err)
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, ?, ?)",
		"admin", string(hash), createdAt,
	)
	if err != nil {
		b.Fatalf("вставить пользователя: %v", err)
	}
	userID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id пользователя: %v", err)
	}

	if _, err := tx.Exec(
		"INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)",
		tokenHash, userID, expires, createdAt,
	); err != nil {
		b.Fatalf("вставить сессию: %v", err)
	}

	for i := 0; i < 200; i++ {
		if _, err := tx.Exec(
			`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, stockpile_id, deleted)
			 VALUES (?, ?, ?, 0, 0, ?, ?, ?, NULL, 0)`,
			fmt.Sprintf("Задача %d", i+1),
			fmt.Sprintf("Описание задачи %d", i+1),
			"minecraft:stone",
			"minecraft:oak_log",
			int64(i%10),
			int64(100),
		); err != nil {
			b.Fatalf("вставить задачу %d: %v", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид фикстуры: %v", err)
	}

	return &http.Cookie{
		Name:  lib.SessionCookieName,
		Value: token,
	}
}

func BenchmarkMainBuildHandler(b *testing.B) {
	db := benchdb.New(b)
	dataDir := b.TempDir()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h := buildHandler(db, dataDir)
		if h == nil {
			b.Fatal("buildHandler вернул nil")
		}
		benchMainHandlerSink = h
	}
}

func BenchmarkMainHandlerDispatch(b *testing.B) {
	db := benchdb.New(b)
	h := buildHandler(db, b.TempDir())
	if h == nil {
		b.Fatal("buildHandler вернул nil")
	}
	cookie := benchMainSeedFixture(b, db)
	if cookie == nil {
		b.Fatal("benchMainSeedFixture вернул nil-cookie")
	}

	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		cookie     *http.Cookie
		wantStatus int
	}{
		{
			name:       "публичный маршрут",
			method:     http.MethodPost,
			target:     "/api/auth/login",
			body:       "{}",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "защищённый маршрут без сессии",
			method:     http.MethodGet,
			target:     "/api/stockpiles",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "авторизованный маршрут",
			method:     http.MethodGet,
			target:     "/api/users/count",
			cookie:     cookie,
			wantStatus: http.StatusOK,
		},
		{
			name:       "представительный эндпоинт",
			method:     http.MethodGet,
			target:     "/api/tasks?page=1&page_size=20",
			cookie:     cookie,
			wantStatus: http.StatusOK,
		},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				var body io.Reader
				if tc.body != "" {
					body = strings.NewReader(tc.body)
				}
				req := httptest.NewRequest(tc.method, tc.target, body)
				if tc.cookie != nil {
					req.AddCookie(tc.cookie)
				}
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Code != tc.wantStatus {
					b.Fatalf("статус = %d, ожидается %d", rec.Code, tc.wantStatus)
				}
				benchMainRecorderSink = rec
			}
		})
	}
}
