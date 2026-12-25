package auth

import (
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"backend/internal/testdb"
	model "backend/model/auth"
	repo "backend/repository/auth"
)

func validTestToken() string {
	raw := make([]byte, sessionTokenBytes)
	for i := range raw {
		raw[i] = byte(i + 1)
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}

func mustHashToken(t *testing.T, token string) string {
	t.Helper()
	hash, ok := hashToken(token)
	if !ok {
		t.Fatalf("hashToken(%q): ожидался валидный токен", token)
	}
	return hash
}

func newEnv(t *testing.T) (*AuthService, *repo.AuthRepository, *sql.DB) {
	t.Helper()
	db := testdb.New(t)
	r := repo.New(db)
	return New(r), r, db
}

func seedUser(t *testing.T, r *repo.AuthRepository, nickname, password string) model.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	u, err := r.CreateUser(nickname, string(hash))
	if err != nil {
		t.Fatalf("создать пользователя: %v", err)
	}
	return u
}

func TestLoginValidation(t *testing.T) {
	svc, _, _ := newEnv(t)

	tests := []struct {
		name string
		in   model.LoginInput
	}{
		{name: "пустой никнейм", in: model.LoginInput{Nickname: "", Password: "secret"}},
		{name: "пустой пароль", in: model.LoginInput{Nickname: "neo", Password: ""}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, _, err := svc.Login(tc.in); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}
}

func TestLoginWrongPassword(t *testing.T) {
	svc, r, _ := newEnv(t)
	seedUser(t, r, "neo", "secret")

	if _, _, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "wrong"}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("ожидалась ErrInvalidCredentials, получено %v", err)
	}
}

func TestLoginUnknownUser(t *testing.T) {
	svc, _, _ := newEnv(t)

	if _, _, _, err := svc.Login(model.LoginInput{Nickname: "ghost", Password: "x"}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("ожидалась ErrInvalidCredentials, получено %v", err)
	}
}

func TestLoginMe(t *testing.T) {
	tests := []struct {
		name     string
		remember bool
		want     time.Duration
	}{
		{name: "без «запомнить»", remember: false, want: 12 * time.Hour},
		{name: "с «запомнить»", remember: true, want: 30 * 24 * time.Hour},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, r, _ := newEnv(t)
			seedUser(t, r, "neo", "secret")

			before := time.Now().UTC()
			user, token, expires, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret", Remember: tc.remember})
			if err != nil {
				t.Fatalf("Login: %v", err)
			}
			if user.Nickname != "neo" {
				t.Fatalf("Nickname = %q, ожидается neo", user.Nickname)
			}
			if len(token) != sessionTokenEncodedLen {
				t.Fatalf("длина токена = %d, ожидается %d", len(token), sessionTokenEncodedLen)
			}
			if _, ok := hashToken(token); !ok {
				t.Fatalf("токен %q не прошёл строгую проверку", token)
			}

			diff := expires.Sub(before)
			if diff < tc.want-time.Minute || diff > tc.want+time.Minute {
				t.Fatalf("TTL = %v, ожидается ≈ %v", diff, tc.want)
			}

			me, err := svc.Me(token)
			if err != nil {
				t.Fatalf("Me: %v", err)
			}
			if me.ID != user.ID {
				t.Fatalf("Me.ID = %d, ожидается %d", me.ID, user.ID)
			}
		})
	}
}

func TestMeUnauthorized(t *testing.T) {
	svc, _, _ := newEnv(t)

	if _, err := svc.Me(""); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me(\"\"): ожидалась ErrUnauthorized, получено %v", err)
	}
	if _, err := svc.Me("bogus-token"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me(bogus): ожидалась ErrUnauthorized, получено %v", err)
	}
}

func malformedTokens() map[string]string {
	valid := validTestToken()
	return map[string]string{
		"пустой":              "",
		"короткий":            "short",
		"длина 42":            valid[:42],
		"длина 44":            valid + "A",
		"недопустимый символ": strings.Repeat("!", 43),
		"паддинг":             valid[:42] + "=",
		"чрезмерно длинный":   strings.Repeat("A", 5000),
	}
}

func TestMeRejectsMalformedTokenWithoutRepository(t *testing.T) {
	for name, token := range malformedTokens() {
		t.Run(name, func(t *testing.T) {
			fake := &fakeAuthRepository{
				getSessionUser:    &model.User{ID: 1, Nickname: "neo"},
				getSessionExpires: time.Now().UTC().Add(time.Hour),
			}
			svc := &AuthService{repo: fake}

			if _, err := svc.Me(token); !errors.Is(err, ErrUnauthorized) {
				t.Fatalf("Me(%q): err = %v, ожидается ErrUnauthorized", token, err)
			}
			if fake.getSessionCalls != 0 || fake.deleteOrphanCalls != 0 || fake.deleteExpiredCalls != 0 {
				t.Fatalf("репозиторий вызван: get=%d orphan=%d expired=%d",
					fake.getSessionCalls, fake.deleteOrphanCalls, fake.deleteExpiredCalls)
			}
		})
	}
}

func TestLogoutMalformedTokenIsNoop(t *testing.T) {
	for name, token := range malformedTokens() {
		t.Run(name, func(t *testing.T) {
			fake := &fakeAuthRepository{deleteSessionErr: errors.New("boom")}
			svc := &AuthService{repo: fake}

			if err := svc.Logout(token); err != nil {
				t.Fatalf("Logout(%q): err = %v, ожидается nil", token, err)
			}
			if fake.deleteSessionCalls != 0 {
				t.Fatalf("DeleteSession вызван %d раз, ожидается 0", fake.deleteSessionCalls)
			}
		})
	}
}

func TestHashTokenStrict(t *testing.T) {
	token := validTestToken()
	raw, ok := decodeSessionToken(token)
	if !ok {
		t.Fatalf("валидный тестовый токен отклонён: %q", token)
	}
	sum := sha256.Sum256(raw)
	want := hex.EncodeToString(sum[:])

	got, ok := hashToken(token)
	if !ok || got != want {
		t.Fatalf("hashToken(valid) = (%q, %v), ожидается (%q, true)", got, ok, want)
	}

	for name, malformed := range malformedTokens() {
		t.Run(name, func(t *testing.T) {
			if got, ok := hashToken(malformed); ok || got != "" {
				t.Fatalf("hashToken(%q) = (%q, %v), ожидается (\"\", false)", malformed, got, ok)
			}
		})
	}
}

func TestMeExpiredDeletesSession(t *testing.T) {
	svc, r, db := newEnv(t)
	seedUser(t, r, "neo", "secret")

	_, token, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	past := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	if _, err := db.Exec("UPDATE sessions SET expires_at = ? WHERE token_hash = ?", past, mustHashToken(t, token)); err != nil {
		t.Fatalf("просрочить сессию: %v", err)
	}

	if _, err := svc.Me(token); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me просроченной сессии: ожидалась ErrUnauthorized, получено %v", err)
	}

	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&n); err != nil {
		t.Fatalf("посчитать сессии: %v", err)
	}
	if n != 0 {
		t.Fatalf("сессий после ленивого удаления = %d, ожидается 0", n)
	}
}

func TestLogout(t *testing.T) {
	svc, r, _ := newEnv(t)
	seedUser(t, r, "neo", "secret")

	_, token, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	if err := svc.Logout(token); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if _, err := svc.Me(token); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me после Logout: ожидалась ErrUnauthorized, получено %v", err)
	}

	if err := svc.Logout(""); err != nil {
		t.Fatalf("Logout пустого токена вернул ошибку: %v", err)
	}
	if err := svc.Logout(token); err != nil {
		t.Fatalf("повторный Logout вернул ошибку: %v", err)
	}
}

func countSessions(t *testing.T, db *sql.DB) int {
	t.Helper()

	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&n); err != nil {
		t.Fatalf("посчитать сессии: %v", err)
	}
	return n
}

type fakeAuthRepository struct {
	user                       *model.User
	getUserErr                 error
	createSessionErr           error
	createSessionCalls         int
	getSessionCalls            int
	getSessionUser             *model.User
	getSessionExpires          time.Time
	getSessionErr              error
	deleteSessionErr           error
	deleteSessionCalls         int
	deleteExpiredErr           error
	deleteOrphanErr            error
	deleteExpiredCalls         int
	deleteOrphanCalls          int
	deleteExpiredSessionsCalls int
	deleteExpiredSessionsErr   error
	deleteExpiredSessionsNow   time.Time
}

func (f *fakeAuthRepository) GetUserByNickname(string) (*model.User, error) {
	if f.getUserErr != nil {
		return nil, f.getUserErr
	}
	if f.user == nil {
		return nil, sql.ErrNoRows
	}
	return f.user, nil
}

func (f *fakeAuthRepository) CreateSession(string, int64, time.Time, time.Time) error {
	f.createSessionCalls++
	return f.createSessionErr
}

func (f *fakeAuthRepository) GetUserBySessionHash(string) (*model.User, time.Time, error) {
	f.getSessionCalls++
	if f.getSessionErr != nil {
		return nil, time.Time{}, f.getSessionErr
	}
	return f.getSessionUser, f.getSessionExpires, nil
}

func (f *fakeAuthRepository) DeleteSession(string) error {
	f.deleteSessionCalls++
	return f.deleteSessionErr
}

func (f *fakeAuthRepository) DeleteExpiredSession(string, time.Time) error {
	f.deleteExpiredCalls++
	return f.deleteExpiredErr
}

func (f *fakeAuthRepository) DeleteOrphanSession(string) error {
	f.deleteOrphanCalls++
	return f.deleteOrphanErr
}

func (f *fakeAuthRepository) DeleteExpiredSessions(now time.Time) (int64, error) {
	f.deleteExpiredSessionsCalls++
	f.deleteExpiredSessionsNow = now
	return 0, f.deleteExpiredSessionsErr
}

func stubComparePassword(t *testing.T, fn func([]byte, []byte) error) {
	t.Helper()
	prev := comparePassword
	comparePassword = fn
	t.Cleanup(func() {
		comparePassword = prev
	})
}

func TestLoginVanishedUserMapsToInvalidCredentials(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	fake := &fakeAuthRepository{
		user:             &model.User{ID: 1, Nickname: "neo", PasswordHash: string(hash)},
		createSessionErr: fmt.Errorf("create session: %w", repo.ErrUserNotFound),
	}
	svc := &AuthService{repo: fake}

	user, token, expires, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login: err = %v, ожидается ErrInvalidCredentials", err)
	}
	if user.ID != 0 || token != "" || !expires.IsZero() {
		t.Fatalf("Login вернул user=%+v token=%q expires=%v", user, token, expires)
	}
	if fake.createSessionCalls != 1 {
		t.Fatalf("CreateSession вызван %d раз, ожидается 1", fake.createSessionCalls)
	}
}

func TestLoginCreateSessionOtherError(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	fake := &fakeAuthRepository{
		user:             &model.User{ID: 1, Nickname: "neo", PasswordHash: string(hash)},
		createSessionErr: errors.New("boom"),
	}
	svc := &AuthService{repo: fake}

	_, _, _, err = svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if err == nil || errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login: err = %v, ожидается внутренняя ошибка", err)
	}
}

func TestMeValidKeepsSession(t *testing.T) {
	svc, r, db := newEnv(t)
	seedUser(t, r, "neo", "secret")
	_, token, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	before := countSessions(t, db)
	me, err := svc.Me(token)
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	if me.Nickname != "neo" {
		t.Fatalf("Nickname = %q, ожидается neo", me.Nickname)
	}
	if after := countSessions(t, db); after != before {
		t.Fatalf("сессий после Me = %d, ожидается %d", after, before)
	}
}

func TestMeValidReadOnly(t *testing.T) {
	now := time.Now().UTC()
	fake := &fakeAuthRepository{
		getSessionUser:    &model.User{ID: 1, Nickname: "neo"},
		getSessionExpires: now.Add(time.Hour),
	}
	svc := &AuthService{repo: fake}

	user, err := svc.Me(validTestToken())
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	if user.Nickname != "neo" {
		t.Fatalf("Nickname = %q, ожидается neo", user.Nickname)
	}
	if fake.getSessionCalls != 1 {
		t.Fatalf("GetUserBySessionHash вызван %d раз, ожидается 1", fake.getSessionCalls)
	}
	if fake.deleteExpiredCalls != 0 || fake.deleteOrphanCalls != 0 {
		t.Fatalf("cleanup вызван: expired=%d orphan=%d", fake.deleteExpiredCalls, fake.deleteOrphanCalls)
	}
}

func TestMeExpiredIdempotent(t *testing.T) {
	svc, r, db := newEnv(t)
	seedUser(t, r, "neo", "secret")
	_, token, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	past := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	if _, err := db.Exec("UPDATE sessions SET expires_at = ? WHERE token_hash = ?", past, mustHashToken(t, token)); err != nil {
		t.Fatalf("просрочить сессию: %v", err)
	}

	for i := 0; i < 2; i++ {
		if _, err := svc.Me(token); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("Me #%d: err = %v, ожидается ErrUnauthorized", i+1, err)
		}
	}
	if n := countSessions(t, db); n != 0 {
		t.Fatalf("сессий = %d, ожидается 0", n)
	}
}

func TestMeOrphanSessionCleaned(t *testing.T) {
	svc, r, db := newEnv(t)
	user := seedUser(t, r, "neo", "secret")
	_, token, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if _, err := db.Exec("DELETE FROM users WHERE id = ?", user.ID); err != nil {
		t.Fatalf("удалить пользователя: %v", err)
	}
	if n := countSessions(t, db); n != 1 {
		t.Fatalf("сессий до Me = %d, ожидается 1", n)
	}

	if _, err := svc.Me(token); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me осиротевшей сессии: err = %v, ожидается ErrUnauthorized", err)
	}
	if n := countSessions(t, db); n != 0 {
		t.Fatalf("сессий после Me = %d, ожидается 0", n)
	}
	if _, err := svc.Me(token); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("повторный Me: err = %v, ожидается ErrUnauthorized", err)
	}
}

func TestMeUnknownTokenDoesNotWrite(t *testing.T) {
	svc, r, db := newEnv(t)
	seedUser(t, r, "neo", "secret")
	_, token, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if _, err := db.Exec("PRAGMA query_only = ON"); err != nil {
		t.Fatalf("включить query_only: %v", err)
	}
	if _, err := svc.Me(validTestToken()); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me неизвестного токена: err = %v, ожидается ErrUnauthorized", err)
	}
	if _, err := db.Exec("PRAGMA query_only = OFF"); err != nil {
		t.Fatalf("выключить query_only: %v", err)
	}
	if n := countSessions(t, db); n != 1 {
		t.Fatalf("сессий = %d, ожидается 1", n)
	}
	if _, err := svc.Me(token); err != nil {
		t.Fatalf("Me валидной сессии: %v", err)
	}
}

func TestMeExpiredConcurrentWithLogout(t *testing.T) {
	svc, r, db := newEnv(t)
	seedUser(t, r, "neo", "secret")
	_, token, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	past := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	if _, err := db.Exec("UPDATE sessions SET expires_at = ? WHERE token_hash = ?", past, mustHashToken(t, token)); err != nil {
		t.Fatalf("просрочить сессию: %v", err)
	}

	const workers = 8
	errCh := make(chan error, workers*2)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := svc.Me(token); !errors.Is(err, ErrUnauthorized) {
				errCh <- fmt.Errorf("Me: %w", err)
			}
		}()
		go func() {
			defer wg.Done()
			if err := svc.Logout(token); err != nil {
				errCh <- fmt.Errorf("Logout: %w", err)
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
	if n := countSessions(t, db); n != 0 {
		t.Fatalf("сессий = %d, ожидается 0", n)
	}
	if _, err := svc.Me(token); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me после конкурентной очистки: err = %v, ожидается ErrUnauthorized", err)
	}
}

func TestMeUnknownTokenCleanupFailureStillUnauthorized(t *testing.T) {
	fake := &fakeAuthRepository{
		getSessionErr:   sql.ErrNoRows,
		deleteOrphanErr: errors.New("boom"),
	}
	svc := &AuthService{repo: fake}

	if _, err := svc.Me(validTestToken()); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me: err = %v, ожидается ErrUnauthorized", err)
	}
	if fake.getSessionCalls != 1 {
		t.Fatalf("GetUserBySessionHash вызван %d раз, ожидается 1", fake.getSessionCalls)
	}
	if fake.deleteOrphanCalls != 1 {
		t.Fatalf("DeleteOrphanSession вызван %d раз, ожидается 1", fake.deleteOrphanCalls)
	}
}

func TestMeExpiredCleanupErrorStillReturned(t *testing.T) {
	fake := &fakeAuthRepository{
		getSessionUser:    &model.User{ID: 1, Nickname: "neo"},
		getSessionExpires: time.Now().UTC().Add(-time.Hour),
		deleteExpiredErr:  errors.New("boom"),
	}
	svc := &AuthService{repo: fake}

	_, err := svc.Me(validTestToken())
	if err == nil || errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me: err = %v, ожидается ошибка очистки", err)
	}
	if fake.getSessionCalls != 1 {
		t.Fatalf("GetUserBySessionHash вызван %d раз, ожидается 1", fake.getSessionCalls)
	}
	if fake.deleteExpiredCalls != 1 {
		t.Fatalf("DeleteExpiredSession вызван %d раз, ожидается 1", fake.deleteExpiredCalls)
	}
}

func TestDummyPasswordHashCost(t *testing.T) {
	cost, err := bcrypt.Cost([]byte(dummyPasswordHash))
	if err != nil {
		t.Fatalf("bcrypt.Cost: %v", err)
	}
	if cost != bcrypt.DefaultCost {
		t.Fatalf("стоимость dummy-хеша = %d, ожидается %d", cost, bcrypt.DefaultCost)
	}
}

func TestLoginUnknownUserRunsDummyComparison(t *testing.T) {
	var gotHash, gotPassword []byte
	calls := 0
	stubComparePassword(t, func(hash, password []byte) error {
		calls++
		gotHash = append([]byte(nil), hash...)
		gotPassword = append([]byte(nil), password...)
		return nil
	})

	fake := &fakeAuthRepository{getUserErr: sql.ErrNoRows}
	svc := &AuthService{repo: fake}

	if _, _, _, err := svc.Login(model.LoginInput{Nickname: "ghost", Password: "x"}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login: err = %v, ожидается ErrInvalidCredentials", err)
	}
	if calls != 1 {
		t.Fatalf("comparePassword вызван %d раз, ожидается 1", calls)
	}
	if string(gotHash) != dummyPasswordHash {
		t.Fatalf("передан хеш %q, ожидается dummy-хеш", string(gotHash))
	}
	if string(gotPassword) != "x" {
		t.Fatalf("передан пароль %q, ожидается x", string(gotPassword))
	}
}

func TestLoginSkipsDummyOnLookupError(t *testing.T) {
	calls := 0
	stubComparePassword(t, func([]byte, []byte) error {
		calls++
		return nil
	})

	fake := &fakeAuthRepository{getUserErr: errors.New("boom")}
	svc := &AuthService{repo: fake}

	_, _, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "x"})
	if err == nil {
		t.Fatal("Login: ожидалась ошибка")
	}
	if errors.Is(err, ErrInvalidCredentials) || errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Login: err = %v, ожидается внутренняя ошибка", err)
	}
	if calls != 0 {
		t.Fatalf("comparePassword вызван %d раз, ожидается 0", calls)
	}
}

func TestLoginSkipsDummyOnInvalidInput(t *testing.T) {
	calls := 0
	stubComparePassword(t, func([]byte, []byte) error {
		calls++
		return nil
	})

	svc := &AuthService{repo: &fakeAuthRepository{}}
	if _, _, _, err := svc.Login(model.LoginInput{Nickname: "", Password: "x"}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Login: err = %v, ожидается ErrInvalidInput", err)
	}
	if calls != 0 {
		t.Fatalf("comparePassword вызван %d раз, ожидается 0", calls)
	}
}

func TestLoginCleansExpiredSessions(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	fake := &fakeAuthRepository{
		user: &model.User{ID: 1, Nickname: "neo", PasswordHash: string(hash)},
	}
	svc := &AuthService{repo: fake}

	user, token, expires, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if user.ID != 1 || token == "" || expires.IsZero() {
		t.Fatalf("Login вернул user=%+v token=%q expires=%v", user, token, expires)
	}
	if fake.deleteExpiredSessionsCalls != 1 {
		t.Fatalf("DeleteExpiredSessions вызван %d раз, ожидается 1", fake.deleteExpiredSessionsCalls)
	}
	if fake.deleteExpiredSessionsNow.IsZero() {
		t.Fatal("DeleteExpiredSessions вызван с нулевым временем")
	}
	if fake.deleteExpiredSessionsNow.Location() != time.UTC {
		t.Fatalf("время очистки в зоне %v, ожидается UTC", fake.deleteExpiredSessionsNow.Location())
	}
	if fake.createSessionCalls != 1 {
		t.Fatalf("CreateSession вызван %d раз, ожидается 1", fake.createSessionCalls)
	}
}

func TestLoginCleanupExpiredSessionsFailureDoesNotFailLogin(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	fake := &fakeAuthRepository{
		user:                     &model.User{ID: 1, Nickname: "neo", PasswordHash: string(hash)},
		deleteExpiredSessionsErr: errors.New("boom"),
	}
	svc := &AuthService{repo: fake}

	user, token, expires, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if user.ID != 1 || token == "" || expires.IsZero() {
		t.Fatalf("Login вернул user=%+v token=%q expires=%v", user, token, expires)
	}
	if fake.deleteExpiredSessionsCalls != 1 {
		t.Fatalf("DeleteExpiredSessions вызван %d раз, ожидается 1", fake.deleteExpiredSessionsCalls)
	}
}

func TestLoginSkipsCleanupOnInvalidCredentials(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}

	t.Run("неверный пароль", func(t *testing.T) {
		fake := &fakeAuthRepository{
			user: &model.User{ID: 1, Nickname: "neo", PasswordHash: string(hash)},
		}
		svc := &AuthService{repo: fake}
		if _, _, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "wrong"}); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("Login: err = %v, ожидается ErrInvalidCredentials", err)
		}
		if fake.deleteExpiredSessionsCalls != 0 {
			t.Fatalf("DeleteExpiredSessions вызван %d раз, ожидается 0", fake.deleteExpiredSessionsCalls)
		}
	})

	t.Run("неизвестный пользователь", func(t *testing.T) {
		fake := &fakeAuthRepository{getUserErr: sql.ErrNoRows}
		svc := &AuthService{repo: fake}
		if _, _, _, err := svc.Login(model.LoginInput{Nickname: "ghost", Password: "x"}); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("Login: err = %v, ожидается ErrInvalidCredentials", err)
		}
		if fake.deleteExpiredSessionsCalls != 0 {
			t.Fatalf("DeleteExpiredSessions вызван %d раз, ожидается 0", fake.deleteExpiredSessionsCalls)
		}
	})

	t.Run("невалидный ввод", func(t *testing.T) {
		fake := &fakeAuthRepository{}
		svc := &AuthService{repo: fake}
		if _, _, _, err := svc.Login(model.LoginInput{Nickname: "neo", Password: ""}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("Login: err = %v, ожидается ErrInvalidInput", err)
		}
		if fake.deleteExpiredSessionsCalls != 0 {
			t.Fatalf("DeleteExpiredSessions вызван %d раз, ожидается 0", fake.deleteExpiredSessionsCalls)
		}
	})
}

func TestLoginRepositoryError(t *testing.T) {
	repoErr := errors.New("boom")
	fake := &fakeAuthRepository{getUserErr: repoErr}
	svc := &AuthService{repo: fake}

	user, token, expires, err := svc.Login(model.LoginInput{Nickname: "neo", Password: "secret"})
	if !errors.Is(err, repoErr) {
		t.Fatalf("Login: err = %v, ожидается ошибка репозитория", err)
	}
	if errors.Is(err, ErrInvalidCredentials) || errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Login: err = %v, не ожидалась sentinel-ошибка сервиса", err)
	}
	if user != (model.User{}) || token != "" || !expires.IsZero() {
		t.Fatalf("Login вернул user=%+v token=%q expires=%v", user, token, expires)
	}
	if fake.createSessionCalls != 0 {
		t.Fatalf("CreateSession вызван %d раз, ожидается 0", fake.createSessionCalls)
	}
}

func TestMeRepositoryError(t *testing.T) {
	repoErr := errors.New("boom")
	fake := &fakeAuthRepository{getSessionErr: repoErr}
	svc := &AuthService{repo: fake}

	user, err := svc.Me(validTestToken())
	if !errors.Is(err, repoErr) {
		t.Fatalf("Me: err = %v, ожидается ошибка репозитория", err)
	}
	if errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me: err = %v, не ожидалась ErrUnauthorized", err)
	}
	if user != (model.User{}) {
		t.Fatalf("Me вернул user=%+v, ожидается нулевой пользователь", user)
	}
	if fake.getSessionCalls != 1 {
		t.Fatalf("GetUserBySessionHash вызван %d раз, ожидается 1", fake.getSessionCalls)
	}
	if fake.deleteOrphanCalls != 0 || fake.deleteExpiredCalls != 0 {
		t.Fatalf("очистка вызвана при ошибке репозитория: orphan=%d expired=%d", fake.deleteOrphanCalls, fake.deleteExpiredCalls)
	}
}

func TestLogoutRepositoryError(t *testing.T) {
	repoErr := errors.New("boom")
	fake := &fakeAuthRepository{deleteSessionErr: repoErr}
	svc := &AuthService{repo: fake}

	err := svc.Logout(validTestToken())
	if !errors.Is(err, repoErr) {
		t.Fatalf("Logout: err = %v, ожидается ошибка репозитория", err)
	}
	if fake.deleteSessionCalls != 1 {
		t.Fatalf("DeleteSession вызван %d раз, ожидается 1", fake.deleteSessionCalls)
	}
}
