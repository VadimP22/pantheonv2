package markdown_files

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"backend/internal/testdb"
)

// newRepo открывает тестовую БД и возвращает репозиторий markdown-файлов
// с каталогом данных dir.
func newRepo(t *testing.T, dir string) (*MarkdownFileRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db, dir), db
}

func TestCreateWritesFileAndRow(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)

	id, err := r.Create("abc123", "# Заголовок")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id <= 0 {
		t.Fatalf("id = %d, ожидается > 0", id)
	}

	data, err := os.ReadFile(filepath.Join(dir, "abc123.md"))
	if err != nil {
		t.Fatalf("прочитать файл с диска: %v", err)
	}
	if string(data) != "# Заголовок" {
		t.Fatalf("содержимое файла = %q", string(data))
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ?", id).Scan(&count); err != nil {
		t.Fatalf("посчитать строки markdown_files: %v", err)
	}
	if count != 1 {
		t.Fatalf("строк в БД = %d, ожидается 1", count)
	}
}

func TestCreateCreatesMissingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "data")
	r, _ := newRepo(t, dir)

	if _, err := r.Create("hash", "содержимое"); err != nil {
		t.Fatalf("Create: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "hash.md")); err != nil {
		t.Fatalf("файл не создан: %v", err)
	}
}

func TestGetByID(t *testing.T) {
	dir := t.TempDir()
	r, _ := newRepo(t, dir)

	t.Run("читает содержимое с диска", func(t *testing.T) {
		id, err := r.Create("hash", "текст")
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		got, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.ID != id || got.FileHash != "hash" || got.Content != "текст" {
			t.Fatalf("получено %+v", *got)
		}
	})

	t.Run("отсутствующий id", func(t *testing.T) {
		if _, err := r.GetByID(999); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("err = %v, ожидается sql.ErrNoRows", err)
		}
	})

	t.Run("файл отсутствует на диске", func(t *testing.T) {
		id, err := r.Create("lost", "текст")
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if err := os.Remove(filepath.Join(dir, "lost.md")); err != nil {
			t.Fatalf("удалить файл с диска: %v", err)
		}

		if _, err := r.GetByID(id); err == nil {
			t.Fatal("GetByID не вернул ошибку при отсутствующем файле")
		}
	})
}

func TestUpdate(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)

	t.Run("перезаписывает файл", func(t *testing.T) {
		id, err := r.Create("hash", "старое")
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		ok, err := r.Update(id, "новое")
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if !ok {
			t.Fatal("Update вернул false")
		}

		data, err := os.ReadFile(filepath.Join(dir, "hash.md"))
		if err != nil {
			t.Fatalf("прочитать файл с диска: %v", err)
		}
		if string(data) != "новое" {
			t.Fatalf("содержимое файла = %q, ожидается %q", string(data), "новое")
		}

		var fileHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&fileHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if fileHash != "hash" {
			t.Fatalf("file_hash = %q, ожидается hash", fileHash)
		}

		got, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.Content != "новое" {
			t.Fatalf("Content = %q, ожидается %q", got.Content, "новое")
		}
	})

	t.Run("отсутствующий id", func(t *testing.T) {
		ok, err := r.Update(999, "новое")
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if ok {
			t.Fatal("Update вернул true для отсутствующего id")
		}
	})
}

func TestExists(t *testing.T) {
	dir := t.TempDir()
	r, _ := newRepo(t, dir)

	id, err := r.Create("hash", "текст")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	exists, err := r.Exists(id)
	if err != nil {
		t.Fatalf("Exists: %v", err)
	}
	if !exists {
		t.Fatal("Exists вернул false для существующей строки")
	}

	exists, err = r.Exists(999)
	if err != nil {
		t.Fatalf("Exists отсутствующего id: %v", err)
	}
	if exists {
		t.Fatal("Exists вернул true для отсутствующей строки")
	}
}
