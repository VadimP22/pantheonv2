package markdown_files

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"backend/internal/testdb"
	model "backend/model/markdown_files"
	repo "backend/repository/markdown_files"
)

func newLimitEnv(t *testing.T) (*MarkdownFileService, *sql.DB, string) {
	t.Helper()
	dir := t.TempDir()
	db := testdb.New(t)
	return New(repo.New(db, dir)), db, dir
}

func TestContentSizeLimit(t *testing.T) {
	t.Run("Create принимает ровно максимум", func(t *testing.T) {
		svc, db, dir := newLimitEnv(t)
		content := strings.Repeat("a", model.MaxContentBytes)
		created, err := svc.Create(model.CreateMarkdownFileInput{Content: content})
		if err != nil {
			t.Fatalf("Create(max): %v", err)
		}
		if created.Content != content {
			t.Fatalf("Content len = %d, ожидается %d", len(created.Content), len(content))
		}
		data, err := os.ReadFile(filepath.Join(dir, created.FileHash+".md"))
		if err != nil {
			t.Fatalf("прочитать файл: %v", err)
		}
		if len(data) != model.MaxContentBytes {
			t.Fatalf("размер файла = %d, ожидается %d", len(data), model.MaxContentBytes)
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
			t.Fatalf("посчитать строки: %v", err)
		}
		if count != 1 {
			t.Fatalf("строк = %d, ожидается 1", count)
		}
	})

	t.Run("Create отклоняет максимум плюс один", func(t *testing.T) {
		svc, db, dir := newLimitEnv(t)
		content := strings.Repeat("a", model.MaxContentBytes+1)
		_, err := svc.Create(model.CreateMarkdownFileInput{Content: content})
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("err = %v, ожидается ErrInvalidInput", err)
		}
		if !strings.Contains(err.Error(), "превышает") {
			t.Fatalf("err = %v, ожидается русская причина", err)
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
			t.Fatalf("посчитать строки: %v", err)
		}
		if count != 0 {
			t.Fatalf("строк = %d, ожидается 0", count)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("прочитать каталог: %v", err)
		}
		if len(entries) != 0 {
			t.Fatalf("остались файлы: %v", entries)
		}
	})

	t.Run("Update границы и сохранность при отказе", func(t *testing.T) {
		svc, db, dir := newLimitEnv(t)
		original := "исходный"
		created, err := svc.Create(model.CreateMarkdownFileInput{Content: original})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		oversized := strings.Repeat("b", model.MaxContentBytes+1)
		_, err = svc.Update(created.ID, model.UpdateMarkdownFileInput{Content: oversized})
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("Update(max+1): err = %v, ожидается ErrInvalidInput", err)
		}
		if !strings.Contains(err.Error(), "превышает") {
			t.Fatalf("err = %v, ожидается русская причина", err)
		}
		got, err := svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID после отказа: %v", err)
		}
		if got.Content != original || got.FileHash != created.FileHash {
			t.Fatalf("после отказа = %+v, ожидается исходное %+v", got, created)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("прочитать каталог: %v", err)
		}
		if len(entries) != 1 || entries[0].Name() != created.FileHash+".md" {
			t.Fatalf("файлы после отказа: %v", entries)
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
			t.Fatalf("посчитать строки: %v", err)
		}
		if count != 1 {
			t.Fatalf("строк = %d, ожидается 1", count)
		}

		exact := strings.Repeat("c", model.MaxContentBytes)
		updated, err := svc.Update(created.ID, model.UpdateMarkdownFileInput{Content: exact})
		if err != nil {
			t.Fatalf("Update(max): %v", err)
		}
		if updated.Content != exact {
			t.Fatalf("Content len = %d, ожидается %d", len(updated.Content), len(exact))
		}
		data, err := os.ReadFile(filepath.Join(dir, updated.FileHash+".md"))
		if err != nil {
			t.Fatalf("прочитать новый файл: %v", err)
		}
		if len(data) != model.MaxContentBytes {
			t.Fatalf("размер нового файла = %d, ожидается %d", len(data), model.MaxContentBytes)
		}
		if _, err := os.Stat(filepath.Join(dir, created.FileHash+".md")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("старый файл не удалён: %v", err)
		}
	})
}
