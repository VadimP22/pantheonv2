package markdown_files

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	model "backend/model/markdown_files"
	repo "backend/repository/markdown_files"
)

func TestMapConflict(t *testing.T) {
	if mapped := mapConflict(repo.ErrConflict); !errors.Is(mapped, ErrConflict) {
		t.Fatalf("mapConflict(repo.ErrConflict) = %v, ожидается ErrConflict", mapped)
	}
	wrapped := errors.Join(errors.New("контекст"), repo.ErrConflict)
	if mapped := mapConflict(wrapped); !errors.Is(mapped, ErrConflict) {
		t.Fatalf("mapConflict(wrapped) = %v, ожидается ErrConflict", mapped)
	}
	other := errors.New("boom")
	if got := mapConflict(other); got != other {
		t.Fatalf("обычная ошибка изменена: %v", got)
	}
}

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

func TestMarkdownServiceBusyExhaustionReturnsConflict(t *testing.T) {
	cases := []struct {
		name   string
		txlock string
	}{
		{"immediate", "&_txlock=immediate"},
		{"deferred", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "conflict.db")
			dir := filepath.Join(root, "data")
			admin := openConflictDB(t, path, "_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
			admin.SetMaxOpenConns(1)
			if _, err := admin.Exec(
				"CREATE TABLE markdown_files (id INTEGER PRIMARY KEY AUTOINCREMENT, file_hash TEXT NOT NULL DEFAULT '', deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1)))",
			); err != nil {
				t.Fatalf("создать схему: %v", err)
			}
			svcDB := openConflictDB(t, path, "_pragma=journal_mode(WAL)&_pragma=busy_timeout(50)"+tc.txlock)
			svcDB.SetMaxOpenConns(4)
			svc := New(repo.New(svcDB, dir))

			original := "исходный"
			created, err := svc.Create(model.CreateMarkdownFileInput{Content: original})
			if err != nil {
				t.Fatalf("начальный Create: %v", err)
			}

			release := beginExclusiveLock(t, path, "BEGIN IMMEDIATE")

			newContent := "новое под блокировкой"
			newHash := hashHex(newContent)
			if _, err := svc.Create(model.CreateMarkdownFileInput{Content: newContent}); !errors.Is(err, ErrConflict) {
				t.Fatalf("Create под блокировкой: err = %v, ожидается ErrConflict", err)
			}
			if _, err := os.Stat(filepath.Join(dir, newHash+".md")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("файл остался после ErrConflict Create: %v", err)
			}
			var markdownCount int
			if err := admin.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownCount); err != nil {
				t.Fatalf("посчитать markdown_files: %v", err)
			}
			if markdownCount != 1 {
				t.Fatalf("markdown_files = %d, ожидается 1", markdownCount)
			}

			updatedContent := "обновление под блокировкой"
			if _, err := svc.Update(created.ID, model.UpdateMarkdownFileInput{Content: updatedContent}); !errors.Is(err, ErrConflict) {
				t.Fatalf("Update под блокировкой: err = %v, ожидается ErrConflict", err)
			}
			var fileHash string
			if err := admin.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", created.ID).Scan(&fileHash); err != nil {
				t.Fatalf("прочитать file_hash: %v", err)
			}
			if fileHash != created.FileHash {
				t.Fatalf("file_hash = %q, ожидается %q", fileHash, created.FileHash)
			}
			if _, err := os.Stat(filepath.Join(dir, hashHex(updatedContent)+".md")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("новый файл остался после ErrConflict Update: %v", err)
			}

			release()

			if _, err := svc.Create(model.CreateMarkdownFileInput{Content: newContent}); err != nil {
				t.Fatalf("Create после снятия блокировки: %v", err)
			}
			if _, err := svc.Update(created.ID, model.UpdateMarkdownFileInput{Content: updatedContent}); err != nil {
				t.Fatalf("Update после снятия блокировки: %v", err)
			}
		})
	}
}

func TestMarkdownServiceReadBusyExhaustionReturnsConflict(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "read_conflict.db")
	dir := filepath.Join(root, "data")
	svcDB := openConflictDB(t, path, "_pragma=busy_timeout(30)")
	svcDB.SetMaxOpenConns(2)
	if _, err := svcDB.Exec(
		"CREATE TABLE markdown_files (id INTEGER PRIMARY KEY AUTOINCREMENT, file_hash TEXT NOT NULL DEFAULT '', deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1)))",
	); err != nil {
		t.Fatalf("создать схему: %v", err)
	}
	svc := New(repo.New(svcDB, dir))
	content := "контент"
	created, err := svc.Create(model.CreateMarkdownFileInput{Content: content})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	release := beginExclusiveLock(t, path, "BEGIN EXCLUSIVE")

	if _, err := svc.GetByID(created.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("GetByID под блокировкой: err = %v, ожидается ErrConflict", err)
	}

	release()

	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID после снятия блокировки: %v", err)
	}
	if got.Content != content {
		t.Fatalf("Content = %q, ожидается %q", got.Content, content)
	}
}
