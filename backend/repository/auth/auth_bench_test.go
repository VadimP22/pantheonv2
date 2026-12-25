package auth

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"backend/internal/benchdb"
	model "backend/model/auth"
)

var (
	benchAuthRepositoryUserPtrSink         *model.User
	benchAuthRepositoryExpiresSink         time.Time
	benchAuthRepositoryCreatedUserSink     model.User
	benchAuthRepositoryErrSink             error
	benchAuthRepositoryDeletedSessionsSink int64
	benchAuthRepositoryCountSink           int64
)

const benchAuthRepositoryPasswordHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

type benchAuthRepositorySeedConfig struct {
	Users           int
	ActiveSessions  int
	ExpiredSessions int
	OrphanSessions  int
	SeedTime        time.Time
}

type benchAuthRepositorySeedData struct {
	UserIDs            []int64
	Nicknames          []string
	ActiveTokenHashes  []string
	ExpiredTokenHashes []string
	OrphanTokenHashes  []string
}

func benchAuthRepositoryBaseNow() time.Time {
	return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
}

func benchAuthRepositoryNew(b *testing.B) (*AuthRepository, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(db), db
}

func benchAuthRepositorySeed(b *testing.B, db *sql.DB, cfg benchAuthRepositorySeedConfig) benchAuthRepositorySeedData {
	b.Helper()

	hasSessions := cfg.ActiveSessions > 0 || cfg.ExpiredSessions > 0 || cfg.OrphanSessions > 0
	if hasSessions && cfg.Users <= 0 {
		b.Fatalf("для сида сессий требуется хотя бы один пользователь: users=%d", cfg.Users)
	}
	if hasSessions && cfg.SeedTime.IsZero() {
		b.Fatalf("для сида сессий требуется SeedTime")
	}

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида auth: %v", err)
	}
	defer tx.Rollback()

	data := benchAuthRepositorySeedData{
		UserIDs:            make([]int64, 0, cfg.Users),
		Nicknames:          make([]string, 0, cfg.Users),
		ActiveTokenHashes:  make([]string, 0, cfg.ActiveSessions),
		ExpiredTokenHashes: make([]string, 0, cfg.ExpiredSessions),
		OrphanTokenHashes:  make([]string, 0, cfg.OrphanSessions),
	}

	userCreatedAt := benchAuthRepositoryBaseNow().Format(time.RFC3339)
	for i := 0; i < cfg.Users; i++ {
		nickname := fmt.Sprintf("user%d", i+1)
		res, err := tx.Exec(
			"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, ?, ?)",
			nickname, benchAuthRepositoryPasswordHash, userCreatedAt,
		)
		if err != nil {
			b.Fatalf("вставить пользователя %d: %v", i+1, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id пользователя %d: %v", i+1, err)
		}
		data.UserIDs = append(data.UserIDs, id)
		data.Nicknames = append(data.Nicknames, nickname)
	}

	seedTime := cfg.SeedTime.UTC()
	activeCreatedAt := seedTime.Format(time.RFC3339)
	activeExpiresAt := seedTime.Add(time.Hour).Format(time.RFC3339)
	expiredCreatedAt := seedTime.Add(-2 * time.Hour).Format(time.RFC3339)
	expiredExpiresAt := seedTime.Add(-time.Hour).Format(time.RFC3339)

	for i := 0; i < cfg.ActiveSessions; i++ {
		tokenHash := fmt.Sprintf("active-token-%d", i+1)
		if _, err := tx.Exec(
			"INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)",
			tokenHash, data.UserIDs[i%len(data.UserIDs)], activeExpiresAt, activeCreatedAt,
		); err != nil {
			b.Fatalf("вставить активную сессию %d: %v", i+1, err)
		}
		data.ActiveTokenHashes = append(data.ActiveTokenHashes, tokenHash)
	}

	for i := 0; i < cfg.ExpiredSessions; i++ {
		tokenHash := fmt.Sprintf("expired-token-%d", i+1)
		if _, err := tx.Exec(
			"INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)",
			tokenHash, data.UserIDs[i%len(data.UserIDs)], expiredExpiresAt, expiredCreatedAt,
		); err != nil {
			b.Fatalf("вставить просроченную сессию %d: %v", i+1, err)
		}
		data.ExpiredTokenHashes = append(data.ExpiredTokenHashes, tokenHash)
	}

	for i := 0; i < cfg.OrphanSessions; i++ {
		tokenHash := fmt.Sprintf("orphan-token-%d", i+1)
		if _, err := tx.Exec(
			"INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)",
			tokenHash, int64(1_000_000+i+1), activeExpiresAt, activeCreatedAt,
		); err != nil {
			b.Fatalf("вставить осиротевшую сессию %d: %v", i+1, err)
		}
		data.OrphanTokenHashes = append(data.OrphanTokenHashes, tokenHash)
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид auth: %v", err)
	}
	return data
}

func BenchmarkAuthRepositoryGetUserBySessionHash(b *testing.B) {
	repo, db := benchAuthRepositoryNew(b)
	setupNow := time.Now().UTC().Truncate(time.Second)
	data := benchAuthRepositorySeed(b, db, benchAuthRepositorySeedConfig{
		Users:          100,
		ActiveSessions: 500,
		SeedTime:       setupNow,
	})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		token := data.ActiveTokenHashes[i%len(data.ActiveTokenHashes)]
		user, expires, err := repo.GetUserBySessionHash(token)
		if err != nil {
			b.Fatalf("GetUserBySessionHash: %v", err)
		}
		benchAuthRepositoryUserPtrSink = user
		benchAuthRepositoryExpiresSink = expires
	}
}

func BenchmarkAuthRepositoryGetUserByNickname(b *testing.B) {
	repo, db := benchAuthRepositoryNew(b)
	data := benchAuthRepositorySeed(b, db, benchAuthRepositorySeedConfig{Users: 100})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		nickname := data.Nicknames[i%len(data.Nicknames)]
		user, err := repo.GetUserByNickname(nickname)
		if err != nil {
			b.Fatalf("GetUserByNickname: %v", err)
		}
		benchAuthRepositoryUserPtrSink = user
	}
}

func BenchmarkAuthRepositoryCreateUser(b *testing.B) {
	repo, db := benchAuthRepositoryNew(b)
	benchAuthRepositorySeed(b, db, benchAuthRepositorySeedConfig{Users: 100})
	nicknames := make([]string, b.N)
	for i := 0; i < b.N; i++ {
		nicknames[i] = fmt.Sprintf("new-user-%d", i+1)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		created, err := repo.CreateUser(nicknames[i], benchAuthRepositoryPasswordHash)
		if err != nil {
			b.Fatalf("CreateUser: %v", err)
		}
		benchAuthRepositoryCreatedUserSink = created
	}
}

func BenchmarkAuthRepositoryCreateSession(b *testing.B) {
	repo, db := benchAuthRepositoryNew(b)
	setupNow := time.Now().UTC().Truncate(time.Second)
	methodNow := benchAuthRepositoryBaseNow()
	expiresAt := methodNow.Add(12 * time.Hour)
	data := benchAuthRepositorySeed(b, db, benchAuthRepositorySeedConfig{
		Users:          100,
		ActiveSessions: 200,
		SeedTime:       setupNow,
	})
	tokenHashes := make([]string, b.N)
	for i := 0; i < b.N; i++ {
		tokenHashes[i] = fmt.Sprintf("new-session-%d", i+1)
	}
	userID := data.UserIDs[0]

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := repo.CreateSession(tokenHashes[i], userID, expiresAt, methodNow)
		if err != nil {
			b.Fatalf("CreateSession: %v", err)
		}
		benchAuthRepositoryErrSink = err
	}
}

func BenchmarkAuthRepositoryDeleteSession(b *testing.B) {
	repo, db := benchAuthRepositoryNew(b)
	setupNow := time.Now().UTC().Truncate(time.Second)
	data := benchAuthRepositorySeed(b, db, benchAuthRepositorySeedConfig{
		Users:          1,
		ActiveSessions: b.N,
		SeedTime:       setupNow,
	})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := repo.DeleteSession(data.ActiveTokenHashes[i])
		if err != nil {
			b.Fatalf("DeleteSession: %v", err)
		}
		benchAuthRepositoryErrSink = err
	}
}

func BenchmarkAuthRepositoryDeleteExpiredSession(b *testing.B) {
	repo, db := benchAuthRepositoryNew(b)
	now := benchAuthRepositoryBaseNow()
	data := benchAuthRepositorySeed(b, db, benchAuthRepositorySeedConfig{
		Users:           1,
		ExpiredSessions: b.N,
		SeedTime:        now,
	})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := repo.DeleteExpiredSession(data.ExpiredTokenHashes[i], now)
		if err != nil {
			b.Fatalf("DeleteExpiredSession: %v", err)
		}
		benchAuthRepositoryErrSink = err
	}
}

func BenchmarkAuthRepositoryDeleteExpiredSessions(b *testing.B) {
	repo, db := benchAuthRepositoryNew(b)
	now := benchAuthRepositoryBaseNow()
	benchAuthRepositorySeed(b, db, benchAuthRepositorySeedConfig{
		Users:           1,
		ActiveSessions:  400,
		ExpiredSessions: 100,
		SeedTime:        now,
	})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		deleted, err := repo.DeleteExpiredSessions(now)
		if err != nil {
			b.Fatalf("DeleteExpiredSessions: %v", err)
		}
		benchAuthRepositoryDeletedSessionsSink = deleted
	}
}

func BenchmarkAuthRepositoryDeleteOrphanSession(b *testing.B) {
	b.Run("осиротевшая сессия", func(b *testing.B) {
		repo, db := benchAuthRepositoryNew(b)
		setupNow := time.Now().UTC().Truncate(time.Second)
		data := benchAuthRepositorySeed(b, db, benchAuthRepositorySeedConfig{
			Users:          1,
			OrphanSessions: b.N,
			SeedTime:       setupNow,
		})

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := repo.DeleteOrphanSession(data.OrphanTokenHashes[i])
			if err != nil {
				b.Fatalf("DeleteOrphanSession: %v", err)
			}
			benchAuthRepositoryErrSink = err
		}
	})

	b.Run("сессия существующего пользователя", func(b *testing.B) {
		repo, db := benchAuthRepositoryNew(b)
		setupNow := time.Now().UTC().Truncate(time.Second)
		data := benchAuthRepositorySeed(b, db, benchAuthRepositorySeedConfig{
			Users:          1,
			ActiveSessions: 1,
			SeedTime:       setupNow,
		})
		tokenHash := data.ActiveTokenHashes[0]

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := repo.DeleteOrphanSession(tokenHash)
			if err != nil {
				b.Fatalf("DeleteOrphanSession: %v", err)
			}
			benchAuthRepositoryErrSink = err
		}
	})
}

func BenchmarkAuthRepositoryCountUsers(b *testing.B) {
	repo, db := benchAuthRepositoryNew(b)
	benchAuthRepositorySeed(b, db, benchAuthRepositorySeedConfig{Users: 100})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n, err := repo.CountUsers()
		if err != nil {
			b.Fatalf("CountUsers: %v", err)
		}
		benchAuthRepositoryCountSink = n
	}
}
