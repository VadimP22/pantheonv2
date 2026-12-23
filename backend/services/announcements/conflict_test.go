package announcements

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	model "backend/model/announcements"
	annrepo "backend/repository/announcements"
	markrepo "backend/repository/markdown_files"
)

func TestMapConflict(t *testing.T) {
	if mapped := mapConflict(annrepo.ErrConflict); !errors.Is(mapped, ErrConflict) {
		t.Fatalf("mapConflict(annrepo.ErrConflict) = %v, ожидается ErrConflict", mapped)
	}
	if mapped := mapConflict(markrepo.ErrConflict); !errors.Is(mapped, ErrConflict) {
		t.Fatalf("mapConflict(markrepo.ErrConflict) = %v, ожидается ErrConflict", mapped)
	}
	wrapped := errors.Join(errors.New("контекст"), annrepo.ErrConflict)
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

func TestAnnouncementServiceBusyExhaustionReturnsConflict(t *testing.T) {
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
			openAnnouncementConflictSchema(t, admin)

			svcDB := openConflictDB(t, path, "_pragma=journal_mode(WAL)&_pragma=busy_timeout(50)"+tc.txlock)
			svcDB.SetMaxOpenConns(4)
			mrepo := markrepo.New(svcDB, dir)
			svc := New(annrepo.New(svcDB), mrepo)

			existing, err := svc.CreateWithMarkdownContent("исходное", "описание", "исходный контент")
			if err != nil {
				t.Fatalf("начальный CreateWithMarkdownContent: %v", err)
			}
			existingHash := sha256Hex("исходный контент")
			existingPath := filepath.Join(dir, existingHash+".md")
			if _, err := os.Stat(existingPath); err != nil {
				t.Fatalf("исходный файл отсутствует: %v", err)
			}

			release := beginExclusiveLock(t, path, "BEGIN IMMEDIATE")

			newContent := "новый контент под блокировкой"
			newHash := sha256Hex(newContent)
			if _, err := svc.CreateWithMarkdownContent("новое", "описание", newContent); !errors.Is(err, ErrConflict) {
				t.Fatalf("CreateWithMarkdownContent под блокировкой: err = %v, ожидается ErrConflict", err)
			}
			if _, err := os.Stat(filepath.Join(dir, newHash+".md")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("файл остался после ErrConflict Create: %v", err)
			}
			if entries := dirEntries(t, dir); len(entries) != 1 || entries[0] != existingHash+".md" {
				t.Fatalf("файлы после ErrConflict Create: %v", entries)
			}
			var announcementCount, markdownCount int
			if err := admin.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcementCount); err != nil {
				t.Fatalf("посчитать announcements: %v", err)
			}
			if err := admin.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownCount); err != nil {
				t.Fatalf("посчитать markdown_files: %v", err)
			}
			if announcementCount != 1 || markdownCount != 1 {
				t.Fatalf("announcements=%d markdown_files=%d, ожидается 1 и 1", announcementCount, markdownCount)
			}

			if _, err := svc.Update(existing.ID, model.UpdateAnnouncementInput{Title: ptr("новое имя под блокировкой")}); !errors.Is(err, ErrConflict) {
				t.Fatalf("Update под блокировкой: err = %v, ожидается ErrConflict", err)
			}
			if err := svc.Delete(existing.ID); !errors.Is(err, ErrConflict) {
				t.Fatalf("Delete под блокировкой: err = %v, ожидается ErrConflict", err)
			}
			var title string
			if err := admin.QueryRow("SELECT title FROM announcements WHERE id = ?", existing.ID).Scan(&title); err != nil {
				t.Fatalf("прочитать title: %v", err)
			}
			if title != "исходное" {
				t.Fatalf("title = %q, ожидается исходное", title)
			}
			if _, err := os.Stat(existingPath); err != nil {
				t.Fatalf("исходный файл пропал после ErrConflict: %v", err)
			}

			release()

			created, err := svc.CreateWithMarkdownContent("после блокировки", "описание", newContent)
			if err != nil {
				t.Fatalf("CreateWithMarkdownContent после снятия блокировки: %v", err)
			}
			if _, err := svc.Update(created.ID, model.UpdateAnnouncementInput{Title: ptr("обновлено после")}); err != nil {
				t.Fatalf("Update после снятия блокировки: %v", err)
			}
			if err := svc.Delete(created.ID); err != nil {
				t.Fatalf("Delete после снятия блокировки: %v", err)
			}
		})
	}
}

func TestAnnouncementServiceReadBusyExhaustionReturnsConflict(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "read_conflict.db")
	dir := filepath.Join(root, "data")
	svcDB := openConflictDB(t, path, "_pragma=busy_timeout(30)")
	svcDB.SetMaxOpenConns(2)
	openAnnouncementConflictSchema(t, svcDB)
	mrepo := markrepo.New(svcDB, dir)
	svc := New(annrepo.New(svcDB), mrepo)
	created, err := svc.CreateWithMarkdownContent("Заголовок", "Описание", "контент")
	if err != nil {
		t.Fatalf("CreateWithMarkdownContent: %v", err)
	}

	release := beginExclusiveLock(t, path, "BEGIN EXCLUSIVE")

	if _, err := svc.GetByID(created.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("GetByID под блокировкой: err = %v, ожидается ErrConflict", err)
	}
	if _, err := svc.ListWithContent(); !errors.Is(err, ErrConflict) {
		t.Fatalf("ListWithContent под блокировкой: err = %v, ожидается ErrConflict", err)
	}

	release()

	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID после снятия блокировки: %v", err)
	}
	if got.Title != "Заголовок" {
		t.Fatalf("Title = %q, ожидается Заголовок", got.Title)
	}
	items, err := svc.ListWithContent()
	if err != nil {
		t.Fatalf("ListWithContent после снятия блокировки: %v", err)
	}
	if len(items) != 1 || items[0].Content == nil || *items[0].Content != "контент" {
		t.Fatalf("items = %+v", items)
	}
}
