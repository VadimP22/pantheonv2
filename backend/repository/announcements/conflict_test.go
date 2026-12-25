package announcements

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"backend/internal/testdb"
	model "backend/model/announcements"
)

func openConflictDB(t *testing.T, path, query string) *sql.DB {
	t.Helper()
	dsn := path
	if query != "" {
		dsn += "?" + query
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("открыть БД %q: %v", dsn, err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db
}

func initConflictSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	statements := []string{
		"CREATE TABLE markdown_files (id INTEGER PRIMARY KEY AUTOINCREMENT, file_hash TEXT NOT NULL DEFAULT '', deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1)))",
		"CREATE TABLE announcements (id INTEGER PRIMARY KEY AUTOINCREMENT, markdown_file_id INTEGER NOT NULL REFERENCES markdown_files(id), title TEXT NOT NULL, description TEXT NOT NULL DEFAULT '', deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1)))",
	}
	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("создать схему: %v", err)
		}
	}
}

func beginExclusiveLock(t *testing.T, path, statement string) func() {
	t.Helper()
	lockDB := openConflictDB(t, path, "_pragma=busy_timeout(5000)")
	lockDB.SetMaxOpenConns(1)
	conn, err := lockDB.Conn(context.Background())
	if err != nil {
		t.Fatalf("соединение блокировки: %v", err)
	}
	if _, err := conn.ExecContext(context.Background(), statement); err != nil {
		_ = conn.Close()
		t.Fatalf("взять блокировку %s: %v", statement, err)
	}
	released := false
	release := func() {
		if released {
			return
		}
		released = true
		if _, err := conn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
			_ = conn.Close()
			t.Fatalf("снять блокировку: %v", err)
		}
		_ = conn.Close()
	}
	t.Cleanup(release)
	return release
}

func TestAnnouncementsBusyExhaustionReturnsConflict(t *testing.T) {
	cases := []struct {
		name   string
		txlock string
	}{
		{"immediate", "&_txlock=immediate"},
		{"deferred", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "conflict.db")
			admin := openConflictDB(t, path, "_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
			admin.SetMaxOpenConns(1)
			initConflictSchema(t, admin)
			markdownID := seedMarkdownFile(t, admin, "содержимое")

			svcDB := openConflictDB(t, path, "_pragma=journal_mode(WAL)&_pragma=busy_timeout(50)"+tc.txlock)
			svcDB.SetMaxOpenConns(4)
			r := New(svcDB)

			id, err := r.Create(model.CreateAnnouncementInput{Title: "исходное", MarkdownFileID: markdownID})
			if err != nil {
				t.Fatalf("начальный Create: %v", err)
			}

			release := beginExclusiveLock(t, path, "BEGIN IMMEDIATE")

			createdID, err := r.Create(model.CreateAnnouncementInput{Title: "под блокировкой", MarkdownFileID: markdownID})
			if !errors.Is(err, ErrConflict) {
				t.Fatalf("Create под блокировкой: err = %v, ожидается ErrConflict", err)
			}
			if createdID != 0 {
				t.Fatalf("createdID = %d, ожидается 0", createdID)
			}
			ok, err := r.Update(id, model.UpdateAnnouncementInput{Title: ptr("обновлённое под блокировкой")})
			if !errors.Is(err, ErrConflict) {
				t.Fatalf("Update под блокировкой: err = %v, ожидается ErrConflict", err)
			}
			if ok {
				t.Fatal("Update под блокировкой вернул true")
			}
			deleted, err := r.Delete(id)
			if !errors.Is(err, ErrConflict) {
				t.Fatalf("Delete под блокировкой: err = %v, ожидается ErrConflict", err)
			}
			if deleted {
				t.Fatal("Delete под блокировкой вернул true")
			}
			if err := r.WithTx(func(tx *sql.Tx) error {
				_, _, err := r.UpdateTx(tx, id, model.UpdateAnnouncementInput{Title: ptr("через WithTx")})
				return err
			}); !errors.Is(err, ErrConflict) {
				t.Fatalf("WithTx под блокировкой: err = %v, ожидается ErrConflict", err)
			}

			var title string
			if err := admin.QueryRow("SELECT title FROM announcements WHERE id = ?", id).Scan(&title); err != nil {
				t.Fatalf("прочитать title: %v", err)
			}
			if title != "исходное" {
				t.Fatalf("title = %q, ожидается исходное", title)
			}
			var announcementCount int
			if err := admin.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcementCount); err != nil {
				t.Fatalf("посчитать announcements: %v", err)
			}
			if announcementCount != 1 {
				t.Fatalf("announcements = %d, ожидается 1", announcementCount)
			}

			release()

			createdID, err = r.Create(model.CreateAnnouncementInput{Title: "после блокировки", MarkdownFileID: markdownID})
			if err != nil {
				t.Fatalf("Create после снятия блокировки: %v", err)
			}
			ok, err = r.Update(createdID, model.UpdateAnnouncementInput{Title: ptr("обновлено после")})
			if err != nil || !ok {
				t.Fatalf("Update после снятия блокировки: ok=%v err=%v", ok, err)
			}
			deleted, err = r.Delete(createdID)
			if err != nil || !deleted {
				t.Fatalf("Delete после снятия блокировки: deleted=%v err=%v", deleted, err)
			}
		})
	}
}

func TestAnnouncementsReadBusyExhaustionReturnsConflict(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "read_conflict.db")
	repoDB := openConflictDB(t, path, "_pragma=busy_timeout(30)")
	repoDB.SetMaxOpenConns(2)
	initConflictSchema(t, repoDB)
	markdownID := seedMarkdownFile(t, repoDB, "содержимое")
	r := New(repoDB)
	id, err := r.Create(model.CreateAnnouncementInput{Title: "объявление", MarkdownFileID: markdownID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	release := beginExclusiveLock(t, path, "BEGIN EXCLUSIVE")

	if _, err := r.GetByID(id); !errors.Is(err, ErrConflict) {
		t.Fatalf("GetByID под блокировкой: err = %v, ожидается ErrConflict", err)
	}
	if _, err := r.List(); !errors.Is(err, ErrConflict) {
		t.Fatalf("List под блокировкой: err = %v, ожидается ErrConflict", err)
	}

	release()

	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID после снятия блокировки: %v", err)
	}
	if got.Title != "объявление" {
		t.Fatalf("Title = %q, ожидается объявление", got.Title)
	}
	items, err := r.List()
	if err != nil {
		t.Fatalf("List после снятия блокировки: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("len(items) = %d, ожидается 1", len(items))
	}
}

func TestWithTxUniqueErrorReturnsConflict(t *testing.T) {
	db := testdb.New(t)
	if _, err := db.Exec("CREATE TABLE unique_probe (id INTEGER PRIMARY KEY, value TEXT UNIQUE)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	if _, err := db.Exec("INSERT INTO unique_probe (value) VALUES ('a')"); err != nil {
		t.Fatalf("вставить значение: %v", err)
	}
	r := New(db)
	calls := 0
	err := r.WithTx(func(tx *sql.Tx) error {
		calls++
		_, err := tx.Exec("INSERT INTO unique_probe (value) VALUES ('a')")
		return err
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, ожидается ErrConflict", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, ожидается 1", calls)
	}
}
