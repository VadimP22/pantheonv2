package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"golang.org/x/crypto/bcrypt"

	"backend/internal/testdb"
	"backend/lib"
	"backend/lib/adminseed"
	"backend/lib/langseed"
	repoauth "backend/repository/auth"
)

const guardMessage = "Не авторизован"

type apiRoute struct {
	method    string
	path      string
	protected bool
	body      string
}

func apiRoutes() []apiRoute {
	return []apiRoute{
		{http.MethodGet, "/api/stockpiles", true, ""},
		{http.MethodPost, "/api/stockpiles", true, "{}"},
		{http.MethodGet, "/api/stockpiles/1", true, ""},
		{http.MethodPut, "/api/stockpiles/1", true, "{}"},
		{http.MethodDelete, "/api/stockpiles/1", true, ""},
		{http.MethodGet, "/api/stockpiles/1/resources", true, ""},
		{http.MethodPost, "/api/stockpiles/1/resources/deposit", true, "{}"},
		{http.MethodPost, "/api/stockpiles/1/resources/withdraw", true, "{}"},
		{http.MethodGet, "/api/projects", true, ""},
		{http.MethodPost, "/api/projects", true, "{}"},
		{http.MethodGet, "/api/projects/1", true, ""},
		{http.MethodPut, "/api/projects/1", true, "{}"},
		{http.MethodDelete, "/api/projects/1", true, ""},
		{http.MethodPut, "/api/projects/1/tasks", true, "{}"},
		{http.MethodPost, "/api/itemcompletions", true, "{}"},
		{http.MethodGet, "/api/loc/ru/minecraft:stick", true, ""},
		{http.MethodGet, "/api/tasks", true, ""},
		{http.MethodPost, "/api/tasks", true, "{}"},
		{http.MethodGet, "/api/tasks/1", true, ""},
		{http.MethodPut, "/api/tasks/1", true, "{}"},
		{http.MethodDelete, "/api/tasks/1", true, ""},
		{http.MethodPost, "/api/tasks/1/deposit", true, "{}"},
		{http.MethodGet, "/api/tasks/1/participants/count", true, ""},
		{http.MethodGet, "/api/tasks/1/participants/me", true, ""},
		{http.MethodPost, "/api/tasks/1/participants", true, ""},
		{http.MethodDelete, "/api/tasks/1/participants", true, ""},
		{http.MethodGet, "/api/users/count", true, ""},
		{http.MethodPost, "/api/markdownfiles", true, "{}"},
		{http.MethodGet, "/api/markdownfiles/1", true, ""},
		{http.MethodPut, "/api/markdownfiles/1", true, "{}"},
		{http.MethodGet, "/api/announcements", true, ""},
		{http.MethodPost, "/api/announcements", true, "{}"},
		{http.MethodGet, "/api/announcements/1", true, ""},
		{http.MethodPut, "/api/announcements/1", true, "{}"},
		{http.MethodDelete, "/api/announcements/1", true, ""},
		{http.MethodPost, "/api/globalsearch", true, "{}"},

		{http.MethodPost, "/api/auth/login", false, "{}"},
		{http.MethodPost, "/api/auth/logout", false, ""},
		{http.MethodGet, "/api/auth/me", false, ""},
	}
}

func newFixture(t *testing.T) (http.Handler, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return buildHandler(db, t.TempDir()), db
}

func doReq(t *testing.T, h http.Handler, method, target, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func guardUnauthorized(rec *httptest.ResponseRecorder) bool {
	if rec.Code != http.StatusUnauthorized {
		return false
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		return false
	}
	return body["error"] == guardMessage
}

func isUnregistered(rec *httptest.ResponseRecorder) bool {
	return rec.Code == http.StatusNotFound &&
		strings.HasPrefix(rec.Header().Get("Content-Type"), "text/plain")
}

func seedAdmin(t *testing.T, db *sql.DB) {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte("s3cret"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("захэшировать пароль: %v", err)
	}
	if _, err := repoauth.New(db).CreateUser("admin", string(hash)); err != nil {
		t.Fatalf("создать пользователя: %v", err)
	}
}

func loginCookie(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()

	rec := doReq(t, h, http.MethodPost, "/api/auth/login", `{"nickname":"admin","password":"s3cret"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login: статус %d, ожидается %d", rec.Code, http.StatusOK)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == lib.SessionCookieName {
			return c
		}
	}
	t.Fatalf("cookie %q не найдена в Set-Cookie", lib.SessionCookieName)
	return nil
}

func TestBuildHandlerRoutesRegistered(t *testing.T) {
	h, db := newFixture(t)
	seedAdmin(t, db)

	t.Run("контроль незарегистрированного пути", func(t *testing.T) {
		rec := doReq(t, h, http.MethodGet, "/api/__nonexistent__", "", loginCookie(t, h))
		if !isUnregistered(rec) {
			t.Fatalf("контрольный путь не распознан как незарегистрированный: %d %q",
				rec.Code, rec.Header().Get("Content-Type"))
		}
	})

	for _, r := range apiRoutes() {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			rec := doReq(t, h, r.method, r.path, r.body, loginCookie(t, h))
			if isUnregistered(rec) {
				t.Fatalf("маршрут %s %s не зарегистрирован", r.method, r.path)
			}
			if rec.Code == http.StatusMethodNotAllowed {
				t.Fatalf("метод %s для пути %s не зарегистрирован (405)", r.method, r.path)
			}
			if guardUnauthorized(rec) {
				t.Fatalf("маршрут %s %s отклонён guard при валидной сессии", r.method, r.path)
			}
		})
	}
}

func TestBuildHandlerProtectedRequireSession(t *testing.T) {
	h, _ := newFixture(t)

	for _, r := range apiRoutes() {
		if !r.protected {
			continue
		}
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			rec := doReq(t, h, r.method, r.path, r.body, nil)
			if !guardUnauthorized(rec) {
				t.Fatalf("ожидался 401 guard, получено %d %q", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestBuildHandlerPublicPaths(t *testing.T) {
	h, _ := newFixture(t)

	cases := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodPost, "/api/auth/login", `{}`, http.StatusBadRequest},
		{http.MethodPost, "/api/auth/logout", "", http.StatusNoContent},
		{http.MethodGet, "/api/auth/me", "", http.StatusUnauthorized},
	}

	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			rec := doReq(t, h, tc.method, tc.path, tc.body, nil)
			if guardUnauthorized(rec) {
				t.Fatalf("публичный путь %s %s заблокирован guard", tc.method, tc.path)
			}
			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, tc.want)
			}
		})
	}
}

func TestBuildHandlerOptionsBypass(t *testing.T) {
	h, _ := newFixture(t)

	rec := doReq(t, h, http.MethodOptions, "/api/tasks", "", nil)
	if guardUnauthorized(rec) {
		t.Fatal("OPTIONS-запрос заблокирован guard")
	}
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func newProductionFixture(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "dir with spaces", "pantheon.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatalf("создать каталог БД: %v", err)
	}
	db, err := openDatabase(dbPath)
	if err != nil {
		t.Fatalf("открыть production БД: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatalf("ping production БД: %v", err)
	}
	if _, _, err := migrateDatabase(db); err != nil {
		t.Fatalf("применить миграции: %v", err)
	}
	return db
}

func TestOpenDatabasePragmasOnAllConnections(t *testing.T) {
	t.Run("DSN содержит утверждённые параметры", func(t *testing.T) {
		dbPath := `C:\data dir\pantheon.db`
		dsn, err := sqliteDSN(dbPath)
		if err != nil {
			t.Fatalf("построить DSN: %v", err)
		}
		base, rawQuery, ok := strings.Cut(dsn, "?")
		if !ok {
			t.Fatalf("DSN без query-части: %q", dsn)
		}
		if base != dbPath {
			t.Fatalf("путь в DSN изменён: %q -> %q", dbPath, base)
		}

		query, err := url.ParseQuery(rawQuery)
		if err != nil {
			t.Fatalf("разобрать query DSN: %v", err)
		}
		if got := query.Get("_txlock"); got != "immediate" {
			t.Fatalf("_txlock = %q, ожидается immediate", got)
		}

		wantPragmas := map[string]bool{
			"busy_timeout(5000)": true,
			"foreign_keys(ON)":   true,
			"journal_mode(WAL)":  true,
		}
		gotPragmas := query["_pragma"]
		if len(gotPragmas) != len(wantPragmas) {
			t.Fatalf("_pragma = %v, ожидается %v", gotPragmas, wantPragmas)
		}
		seen := make(map[string]bool, len(gotPragmas))
		for _, pragma := range gotPragmas {
			if !wantPragmas[pragma] {
				t.Fatalf("неожиданная pragma %q в %v", pragma, gotPragmas)
			}
			if seen[pragma] {
				t.Fatalf("повторная pragma %q в %v", pragma, gotPragmas)
			}
			seen[pragma] = true
		}
	})

	t.Run("DSN объединяет существующие параметры", func(t *testing.T) {
		const input = "file:///C:/data/pantheon.db?mode=rwc&cache=private&_time_format=sqlite&_pragma=analysis_limit(1000)&_txlock=deferred"
		dsn, err := sqliteDSN(input)
		if err != nil {
			t.Fatalf("построить DSN: %v", err)
		}
		base, rawQuery, ok := strings.Cut(dsn, "?")
		if !ok {
			t.Fatalf("DSN без query-части: %q", dsn)
		}
		if base != "file:///C:/data/pantheon.db" {
			t.Fatalf("базовый URI изменён: %q", base)
		}

		query, err := url.ParseQuery(rawQuery)
		if err != nil {
			t.Fatalf("разобрать query DSN: %v", err)
		}
		if got := query.Get("mode"); got != "rwc" {
			t.Fatalf("mode = %q, ожидается rwc", got)
		}
		if got := query.Get("cache"); got != "private" {
			t.Fatalf("cache = %q, ожидается private", got)
		}
		if got := query.Get("_time_format"); got != "sqlite" {
			t.Fatalf("_time_format = %q, ожидается sqlite", got)
		}
		txlock := query["_txlock"]
		if len(txlock) != 1 || txlock[0] != "immediate" {
			t.Fatalf("_txlock = %v, ожидается [immediate]", txlock)
		}

		wantPragmas := map[string]bool{
			"analysis_limit(1000)": true,
			"busy_timeout(5000)":   true,
			"foreign_keys(ON)":     true,
			"journal_mode(WAL)":    true,
		}
		gotPragmas := query["_pragma"]
		if len(gotPragmas) != len(wantPragmas) {
			t.Fatalf("_pragma = %v, ожидается %v", gotPragmas, wantPragmas)
		}
		seen := make(map[string]bool, len(gotPragmas))
		for _, pragma := range gotPragmas {
			if !wantPragmas[pragma] {
				t.Fatalf("неожиданная pragma %q в %v", pragma, gotPragmas)
			}
			if seen[pragma] {
				t.Fatalf("повторная pragma %q в %v", pragma, gotPragmas)
			}
			seen[pragma] = true
		}
	})

	t.Run("DSN возвращает ошибку при некорректном query", func(t *testing.T) {
		if _, err := sqliteDSN("pantheon.db?_pragma=%zz"); err == nil {
			t.Fatal("sqliteDSN: ожидалась ошибка разбора query")
		}
		db, err := openDatabase("pantheon.db?_pragma=%zz")
		if err == nil || db != nil {
			if db != nil {
				_ = db.Close()
			}
			t.Fatalf("openDatabase: db=%v err=%v, ожидалась ошибка и nil", db, err)
		}
	})

	t.Run("PRAGMA и внешние ключи на каждом соединении", func(t *testing.T) {
		db := newProductionFixture(t)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		const connCount = 4
		conns := make([]*sql.Conn, 0, connCount)
		for i := 0; i < connCount; i++ {
			conn, err := db.Conn(ctx)
			if err != nil {
				t.Fatalf("получить соединение %d: %v", i, err)
			}
			conns = append(conns, conn)
		}
		for _, conn := range conns {
			defer conn.Close()
		}

		if got := db.Stats().OpenConnections; got < connCount {
			t.Fatalf("открытых соединений = %d, ожидается не меньше %d", got, connCount)
		}

		for i, conn := range conns {
			var foreignKeys, busyTimeout int
			var journalMode string
			if err := conn.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
				t.Fatalf("соединение %d: PRAGMA foreign_keys: %v", i, err)
			}
			if foreignKeys != 1 {
				t.Fatalf("соединение %d: foreign_keys = %d, ожидается 1", i, foreignKeys)
			}
			if err := conn.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&busyTimeout); err != nil {
				t.Fatalf("соединение %d: PRAGMA busy_timeout: %v", i, err)
			}
			if busyTimeout != sqliteBusyTimeoutMS {
				t.Fatalf("соединение %d: busy_timeout = %d, ожидается %d", i, busyTimeout, sqliteBusyTimeoutMS)
			}
			if err := conn.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journalMode); err != nil {
				t.Fatalf("соединение %d: PRAGMA journal_mode: %v", i, err)
			}
			if !strings.EqualFold(journalMode, "wal") {
				t.Fatalf("соединение %d: journal_mode = %q, ожидается wal", i, journalMode)
			}

			if _, err := conn.ExecContext(ctx,
				"INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)",
				fmt.Sprintf("bad-token-%d", i), 999999, "2099-01-01T00:00:00Z", "2026-01-01T00:00:00Z",
			); err == nil {
				t.Fatalf("соединение %d: вставка с нарушением FK прошла", i)
			} else if !strings.Contains(strings.ToLower(err.Error()), "foreign key") {
				t.Fatalf("соединение %d: ожидалась ошибка FK, получено %v", i, err)
			}
		}
	})
}

func TestMigrateDatabaseLeavesConnectionOpen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "pantheon.db")
	db, err := openDatabase(dbPath)
	if err != nil {
		t.Fatalf("открыть production БД: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Fatalf("ping production БД: %v", err)
	}

	var firstVersion uint
	t.Run("первое применение оставляет БД открытой", func(t *testing.T) {
		ver, dirty, err := migrateDatabase(db)
		if err != nil {
			t.Fatalf("migrateDatabase: %v", err)
		}
		if ver == 0 {
			t.Fatal("версия миграций = 0")
		}
		if dirty {
			t.Fatal("база миграций помечена dirty")
		}
		firstVersion = ver

		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpiles").Scan(&count); err != nil {
			t.Fatalf("запрос после миграций: %v", err)
		}
		if _, err := db.Exec(
			"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z) VALUES (?, ?, ?, ?, ?, ?)",
			"test", "overworld", "stick", 0, 0, 0,
		); err != nil {
			t.Fatalf("запись после миграций: %v", err)
		}
	})

	t.Run("повторный вызов идемпотентен и не закрывает БД", func(t *testing.T) {
		if firstVersion == 0 {
			t.Fatal("первое применение миграций не выполнено")
		}
		ver, dirty, err := migrateDatabase(db)
		if err != nil {
			t.Fatalf("повторный migrateDatabase: %v", err)
		}
		if ver != firstVersion {
			t.Fatalf("версия изменилась: %d -> %d", firstVersion, ver)
		}
		if dirty {
			t.Fatal("база миграций помечена dirty после повторного вызова")
		}

		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpiles").Scan(&count); err != nil {
			t.Fatalf("запрос после повторного вызова: %v", err)
		}
		if _, err := db.Exec(
			"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z) VALUES (?, ?, ?, ?, ?, ?)",
			"test-2", "overworld", "stick", 0, 0, 0,
		); err != nil {
			t.Fatalf("запись после повторного вызова: %v", err)
		}
	})
}

func TestProductionPoolConcurrentWrites(t *testing.T) {
	db := newProductionFixture(t)
	if _, err := db.Exec(
		"CREATE TABLE write_counter (id INTEGER PRIMARY KEY, value INTEGER NOT NULL)",
	); err != nil {
		t.Fatalf("создать таблицу счётчика: %v", err)
	}
	if _, err := db.Exec("INSERT INTO write_counter (id, value) VALUES (1, 0)"); err != nil {
		t.Fatalf("создать строку счётчика: %v", err)
	}

	t.Run("ожидание блокировки и успешный коммит", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		conn1, err := db.Conn(ctx)
		if err != nil {
			t.Fatalf("получить соединение: %v", err)
		}
		defer conn1.Close()

		tx1, err := conn1.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("начать первую транзакцию: %v", err)
		}
		defer tx1.Rollback()
		if _, err := tx1.ExecContext(ctx,
			"UPDATE write_counter SET value = value + 1 WHERE id = 1"); err != nil {
			t.Fatalf("обновить счётчик в первой транзакции: %v", err)
		}

		result := make(chan error, 1)
		go func() {
			tx2, err := db.BeginTx(ctx, nil)
			if err != nil {
				result <- err
				return
			}
			defer tx2.Rollback()
			if _, err := tx2.ExecContext(ctx,
				"UPDATE write_counter SET value = value + 1 WHERE id = 1"); err != nil {
				result <- err
				return
			}
			result <- tx2.Commit()
		}()

		waitCtx, cancelWait := context.WithTimeout(ctx, 2*time.Second)
		defer cancelWait()
		poll := time.NewTicker(5 * time.Millisecond)
		defer poll.Stop()
	waitInUse:
		for {
			select {
			case err := <-result:
				t.Fatalf("вторая транзакция завершилась до наблюдения блокировки: %v", err)
			case <-poll.C:
				if db.Stats().InUse >= 2 {
					break waitInUse
				}
			case <-waitCtx.Done():
				t.Fatal("не дождались, пока вторая транзакция займёт соединение")
			}
		}

		timer := time.NewTimer(200 * time.Millisecond)
		defer timer.Stop()
		select {
		case err := <-result:
			t.Fatalf("вторая транзакция завершилась при удерживаемой блокировке: %v", err)
		case <-timer.C:
		}

		if err := tx1.Commit(); err != nil {
			t.Fatalf("закоммитить первую транзакцию: %v", err)
		}
		select {
		case err := <-result:
			if err != nil {
				t.Fatalf("вторая транзакция после снятия блокировки: %v", err)
			}
		case <-ctx.Done():
			t.Fatal("вторая транзакция не завершилась после снятия блокировки")
		}
	})

	t.Run("конкурентные read-modify-write транзакции", func(t *testing.T) {
		if _, err := db.Exec("UPDATE write_counter SET value = 0 WHERE id = 1"); err != nil {
			t.Fatalf("сбросить счётчик: %v", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		const workers = 8
		const increments = 5
		start := make(chan struct{})
		errCh := make(chan error, workers)
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				for j := 0; j < increments; j++ {
					tx, err := db.BeginTx(ctx, nil)
					if err != nil {
						errCh <- err
						return
					}
					var value int
					if err := tx.QueryRowContext(ctx,
						"SELECT value FROM write_counter WHERE id = 1").Scan(&value); err != nil {
						_ = tx.Rollback()
						errCh <- err
						return
					}
					if _, err := tx.ExecContext(ctx,
						"UPDATE write_counter SET value = ? WHERE id = 1", value+1); err != nil {
						_ = tx.Rollback()
						errCh <- err
						return
					}
					if err := tx.Commit(); err != nil {
						errCh <- err
						return
					}
				}
			}()
		}
		close(start)

		done := make(chan struct{})
		go func() {
			wg.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-ctx.Done():
			t.Fatal("конкурентные транзакции не завершились вовремя")
		}
		close(errCh)
		for err := range errCh {
			if err != nil {
				t.Fatalf("конкурентная транзакция: %v", err)
			}
		}

		var value int
		if err := db.QueryRow("SELECT value FROM write_counter WHERE id = 1").Scan(&value); err != nil {
			t.Fatalf("прочитать итоговый счётчик: %v", err)
		}
		if value != workers*increments {
			t.Fatalf("счётчик = %d, ожидается %d", value, workers*increments)
		}
	})
}

func runConcurrently(t *testing.T, workers int, fn func() error) {
	t.Helper()

	ready := make(chan struct{}, workers)
	start := make(chan struct{})
	errCh := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ready <- struct{}{}
			<-start
			errCh <- fn()
		}()
	}
	for i := 0; i < workers; i++ {
		<-ready
	}
	close(start)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatalf("параллельный запуск: %v", err)
		}
	}
}

func TestLangseedRunConcurrent(t *testing.T) {
	db := newProductionFixture(t)
	const workers = 8
	var locCount int
	var seededAt string

	t.Run("параллельный запуск", func(t *testing.T) {
		runConcurrently(t, workers, func() error {
			return langseed.Run(db)
		})

		var seededCount int
		if err := db.QueryRow("SELECT COUNT(*) FROM seeded_languages").Scan(&seededCount); err != nil {
			t.Fatalf("посчитать seeded_languages: %v", err)
		}
		if seededCount != 1 {
			t.Fatalf("записей в seeded_languages = %d, ожидается 1", seededCount)
		}
		if err := db.QueryRow(
			"SELECT seeded_at FROM seeded_languages WHERE lang = 'ru'").Scan(&seededAt); err != nil {
			t.Fatalf("прочитать seeded_at: %v", err)
		}
		if strings.TrimSpace(seededAt) == "" {
			t.Fatal("seeded_at пустой")
		}

		if err := db.QueryRow("SELECT COUNT(*) FROM item_localizations").Scan(&locCount); err != nil {
			t.Fatalf("посчитать локализации: %v", err)
		}
		if locCount <= 1000 {
			t.Fatalf("локализаций = %d, ожидается больше 1000", locCount)
		}

		var foreignCount int
		if err := db.QueryRow(
			"SELECT COUNT(*) FROM item_localizations WHERE item_id NOT LIKE 'minecraft:%'").Scan(&foreignCount); err != nil {
			t.Fatalf("посчитать item_id без префикса: %v", err)
		}
		if foreignCount != 0 {
			t.Fatalf("item_id без префикса minecraft:: %d", foreignCount)
		}

		var stickName string
		if err := db.QueryRow(
			"SELECT item_name FROM item_localizations WHERE lang = 'ru' AND item_id = 'minecraft:stick'",
		).Scan(&stickName); err != nil {
			t.Fatalf("прочитать локализацию minecraft:stick: %v", err)
		}
		if strings.TrimSpace(stickName) == "" {
			t.Fatal("название minecraft:stick пустое")
		}
	})

	t.Run("повторный запуск идемпотентен", func(t *testing.T) {
		if locCount == 0 || seededAt == "" {
			t.Fatal("первый запуск не выполнен")
		}
		runConcurrently(t, workers, func() error {
			return langseed.Run(db)
		})

		var afterCount int
		if err := db.QueryRow("SELECT COUNT(*) FROM item_localizations").Scan(&afterCount); err != nil {
			t.Fatalf("посчитать локализации после повтора: %v", err)
		}
		if afterCount != locCount {
			t.Fatalf("количество локализаций изменилось: %d -> %d", locCount, afterCount)
		}
		var afterSeededAt string
		if err := db.QueryRow(
			"SELECT seeded_at FROM seeded_languages WHERE lang = 'ru'").Scan(&afterSeededAt); err != nil {
			t.Fatalf("прочитать seeded_at после повтора: %v", err)
		}
		if afterSeededAt != seededAt {
			t.Fatalf("seeded_at изменился: %q -> %q", seededAt, afterSeededAt)
		}
		var seededCount int
		if err := db.QueryRow("SELECT COUNT(*) FROM seeded_languages").Scan(&seededCount); err != nil {
			t.Fatalf("посчитать seeded_languages после повтора: %v", err)
		}
		if seededCount != 1 {
			t.Fatalf("записей в seeded_languages после повтора = %d, ожидается 1", seededCount)
		}
	})
}

func TestAdminseedRunConcurrent(t *testing.T) {
	t.Setenv("ADMIN_NICKNAME", "root")
	t.Setenv("ADMIN_PASSWORD", "s3cret")

	db := newProductionFixture(t)
	const workers = 8
	var nickname, hash, createdAt string

	t.Run("параллельный запуск", func(t *testing.T) {
		runConcurrently(t, workers, func() error {
			return adminseed.Run(db)
		})

		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
			t.Fatalf("посчитать пользователей: %v", err)
		}
		if count != 1 {
			t.Fatalf("пользователей = %d, ожидается 1", count)
		}
		if err := db.QueryRow(
			"SELECT nickname, password_hash, created_at FROM users",
		).Scan(&nickname, &hash, &createdAt); err != nil {
			t.Fatalf("прочитать администратора: %v", err)
		}
		if nickname != "root" {
			t.Fatalf("nickname = %q, ожидается root", nickname)
		}
		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("s3cret")); err != nil {
			t.Fatalf("хэш не соответствует паролю: %v", err)
		}
		parsed, err := time.Parse(time.RFC3339, createdAt)
		if err != nil {
			t.Fatalf("created_at = %q не RFC3339: %v", createdAt, err)
		}
		if parsed.UTC().Format(time.RFC3339) != createdAt {
			t.Fatalf("created_at = %q не в UTC RFC3339", createdAt)
		}
	})

	t.Run("повторный запуск идемпотентен", func(t *testing.T) {
		if nickname == "" || hash == "" || createdAt == "" {
			t.Fatal("первый запуск не выполнен")
		}
		runConcurrently(t, workers, func() error {
			return adminseed.Run(db)
		})

		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
			t.Fatalf("посчитать пользователей после повтора: %v", err)
		}
		if count != 1 {
			t.Fatalf("пользователей после повтора = %d, ожидается 1", count)
		}
		var afterNickname, afterHash, afterCreatedAt string
		if err := db.QueryRow(
			"SELECT nickname, password_hash, created_at FROM users",
		).Scan(&afterNickname, &afterHash, &afterCreatedAt); err != nil {
			t.Fatalf("прочитать администратора после повтора: %v", err)
		}
		if afterNickname != nickname || afterHash != hash || afterCreatedAt != createdAt {
			t.Fatal("данные администратора изменились после повторного запуска")
		}
	})
}

func TestBuildHandlerUsesDataDirForMarkdownFiles(t *testing.T) {
	db := testdb.New(t)
	dir := t.TempDir()
	h := buildHandler(db, dir)
	seedAdmin(t, db)
	cookie := loginCookie(t, h)

	const content = "# data dir"
	body, err := json.Marshal(map[string]string{"content": content})
	if err != nil {
		t.Fatalf("сериализовать тело запроса: %v", err)
	}

	rec := doReq(t, h, http.MethodPost, "/api/markdownfiles", string(body), cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("статус = %d, ожидается %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}

	sum := sha256.Sum256([]byte(content))
	hash := hex.EncodeToString(sum[:])
	path := filepath.Join(dir, hash+".md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("прочитать файл %q: %v", path, err)
	}
	if string(data) != content {
		t.Fatalf("содержимое файла = %q, ожидается %q", string(data), content)
	}
}

func TestMigrateDatabaseRejectsDirtySchema(t *testing.T) {
	db := newProductionFixture(t)

	var version int
	var dirty bool
	if err := db.QueryRow("SELECT version, dirty FROM schema_migrations LIMIT 1").Scan(&version, &dirty); err != nil {
		t.Fatalf("прочитать версию миграций: %v", err)
	}
	if dirty {
		t.Fatal("схема миграций помечена dirty до проверки")
	}
	if _, err := db.Exec("UPDATE schema_migrations SET dirty = 1"); err != nil {
		t.Fatalf("выставить dirty=1: %v", err)
	}

	_, _, err := migrateDatabase(db)
	if err == nil {
		t.Fatal("migrateDatabase: ожидалась ошибка dirty-схемы")
	}
	var dirtyErr migrate.ErrDirty
	if !errors.As(err, &dirtyErr) {
		t.Fatalf("ошибка = %v, ожидается migrate.ErrDirty", err)
	}
	if dirtyErr.Version != version {
		t.Fatalf("версия в ErrDirty = %d, ожидается %d", dirtyErr.Version, version)
	}

	var afterVersion int
	var afterDirty bool
	if err := db.QueryRow("SELECT version, dirty FROM schema_migrations LIMIT 1").Scan(&afterVersion, &afterDirty); err != nil {
		t.Fatalf("прочитать состояние после ошибки: %v", err)
	}
	if afterVersion != version {
		t.Fatalf("версия изменилась: %d -> %d", version, afterVersion)
	}
	if !afterDirty {
		t.Fatal("флаг dirty сброшен после ошибки")
	}
}

func doWrappedReq(t *testing.T, h http.Handler, method, target, body string, cookie *http.Cookie, headers map[string][]string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	for name, values := range headers {
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func assertWrappedSecurityHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()

	want := map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"Content-Security-Policy": "frame-ancestors 'none'",
		"Referrer-Policy":         "no-referrer",
		"Cache-Control":           "no-store",
	}
	for name, value := range want {
		if got := rec.Header().Get(name); got != value {
			t.Fatalf("заголовок %s = %q, ожидается %q", name, got, value)
		}
	}
}

func assertWrappedRejected(t *testing.T, rec *httptest.ResponseRecorder, status int, message string) {
	t.Helper()

	if rec.Code != status {
		t.Fatalf("статус = %d, ожидается %d (тело %q)", rec.Code, status, rec.Body.String())
	}
	assertWrappedSecurityHeaders(t, rec)
	if !strings.Contains(rec.Body.String(), message) {
		t.Fatalf("тело %q не содержит %q", rec.Body.String(), message)
	}
}

func wrappedSessionCookie(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()

	rec := doWrappedReq(t, h, http.MethodPost, "/api/auth/login",
		`{"nickname":"admin","password":"s3cret"}`,
		nil,
		map[string][]string{"Content-Type": {"application/json"}},
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("логин: статус %d, ожидается %d (тело %q)", rec.Code, http.StatusOK, rec.Body.String())
	}
	assertWrappedSecurityHeaders(t, rec)
	for _, c := range rec.Result().Cookies() {
		if c.Name == lib.SessionCookieName {
			return c
		}
	}
	t.Fatalf("cookie %q не найдена в Set-Cookie", lib.SessionCookieName)
	return nil
}

func TestWrapHandlerIntegrationSecurity(t *testing.T) {
	db := testdb.New(t)
	seedAdmin(t, db)
	h := wrapHandler(buildHandler(db, t.TempDir()))

	cookie := wrappedSessionCookie(t, h)

	t.Run("логин без Content-Type отклоняется", func(t *testing.T) {
		rec := doWrappedReq(t, h, http.MethodPost, "/api/auth/login", `{}`, nil, nil)
		assertWrappedRejected(t, rec, http.StatusUnsupportedMediaType, "требуется Content-Type application/json")
	})

	t.Run("логин с плохим Origin отклоняется", func(t *testing.T) {
		rec := doWrappedReq(t, h, http.MethodPost, "/api/auth/login",
			`{"nickname":"admin","password":"s3cret"}`,
			nil,
			map[string][]string{
				"Content-Type": {"application/json"},
				"Origin":       {"https://evil.example"},
			},
		)
		assertWrappedRejected(t, rec, http.StatusForbidden, "недопустимый источник запроса")
	})

	t.Run("логин с валидным Origin проходит", func(t *testing.T) {
		rec := doWrappedReq(t, h, http.MethodPost, "/api/auth/login",
			`{"nickname":"admin","password":"s3cret"}`,
			nil,
			map[string][]string{
				"Content-Type": {"application/json"},
				"Origin":       {"http://example.com"},
			},
		)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d (тело %q)", rec.Code, http.StatusOK, rec.Body.String())
		}
		assertWrappedSecurityHeaders(t, rec)
	})

	t.Run("GET /api/tasks с сессией", func(t *testing.T) {
		rec := doWrappedReq(t, h, http.MethodGet, "/api/tasks", "", cookie, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d (тело %q)", rec.Code, http.StatusOK, rec.Body.String())
		}
		assertWrappedSecurityHeaders(t, rec)
	})

	t.Run("GET /api/tasks без сессии", func(t *testing.T) {
		rec := doWrappedReq(t, h, http.MethodGet, "/api/tasks", "", nil, nil)
		if !guardUnauthorized(rec) {
			t.Fatalf("ожидался 401 guard, получено %d %q", rec.Code, rec.Body.String())
		}
		assertWrappedSecurityHeaders(t, rec)
	})

	t.Run("POST /api/tasks с плохим Origin до guard", func(t *testing.T) {
		rec := doWrappedReq(t, h, http.MethodPost, "/api/tasks", "{}", nil, map[string][]string{
			"Content-Type": {"application/json"},
			"Origin":       {"https://evil.example"},
		})
		assertWrappedRejected(t, rec, http.StatusForbidden, "недопустимый источник запроса")
	})

	t.Run("POST /api/tasks с cross-site до guard", func(t *testing.T) {
		rec := doWrappedReq(t, h, http.MethodPost, "/api/tasks", "{}", nil, map[string][]string{
			"Content-Type":   {"application/json"},
			"Sec-Fetch-Site": {"cross-site"},
		})
		assertWrappedRejected(t, rec, http.StatusForbidden, "недопустимый источник запроса")
	})

	t.Run("logout без тела и Content-Type", func(t *testing.T) {
		rec := doWrappedReq(t, h, http.MethodPost, "/api/auth/logout", "", nil, nil)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d (тело %q)", rec.Code, http.StatusNoContent, rec.Body.String())
		}
		assertWrappedSecurityHeaders(t, rec)
	})

	t.Run("logout с плохим Origin", func(t *testing.T) {
		rec := doWrappedReq(t, h, http.MethodPost, "/api/auth/logout", "", nil, map[string][]string{
			"Origin": {"https://evil.example"},
		})
		assertWrappedRejected(t, rec, http.StatusForbidden, "недопустимый источник запроса")
	})

	t.Run("DELETE без тела доходит до guard без 415", func(t *testing.T) {
		rec := doWrappedReq(t, h, http.MethodDelete, "/api/tasks/1", "", nil, nil)
		if !guardUnauthorized(rec) {
			t.Fatalf("ожидался 401 guard, получено %d %q", rec.Code, rec.Body.String())
		}
		assertWrappedSecurityHeaders(t, rec)
	})

	t.Run("OPTIONS /api/tasks не проверяется", func(t *testing.T) {
		rec := doWrappedReq(t, h, http.MethodOptions, "/api/tasks", "", nil, map[string][]string{
			"Origin": {"https://evil.example"},
		})
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusMethodNotAllowed)
		}
		assertWrappedSecurityHeaders(t, rec)
	})
}
