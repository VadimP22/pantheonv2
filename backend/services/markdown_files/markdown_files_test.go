package markdown_files

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"backend/internal/testdb"
	model "backend/model/markdown_files"
	repo "backend/repository/markdown_files"
)

// newEnv собирает сервис markdown-файлов поверх тестовой БД и временного каталога данных.
func newEnv(t *testing.T) (*MarkdownFileService, string) {
	t.Helper()
	dir := t.TempDir()
	db := testdb.New(t)
	return New(repo.New(db, dir)), dir
}

// hashHex возвращает sha256-хеш строки в виде lowercase hex.
func hashHex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", sum[:])
}

func TestCreateComputesHashAndWritesFile(t *testing.T) {
	svc, dir := newEnv(t)
	const content = "# hello"

	created, err := svc.Create(model.CreateMarkdownFileInput{Content: content})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID < 1 {
		t.Fatalf("ID = %d, ожидается положительный", created.ID)
	}
	if want := hashHex(content); created.FileHash != want {
		t.Fatalf("FileHash = %q, ожидается %q", created.FileHash, want)
	}
	if created.Content != content {
		t.Fatalf("Content = %q, ожидается %q", created.Content, content)
	}

	data, err := os.ReadFile(filepath.Join(dir, created.FileHash+".md"))
	if err != nil {
		t.Fatalf("прочитать записанный файл: %v", err)
	}
	if string(data) != content {
		t.Fatalf("содержимое файла = %q, ожидается %q", string(data), content)
	}
}

func TestGetByID(t *testing.T) {
	svc, _ := newEnv(t)
	const content = "тело"

	created, err := svc.Create(model.CreateMarkdownFileInput{Content: content})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Content != content || got.FileHash != created.FileHash {
		t.Fatalf("GetByID = %+v, ожидается Content=%q FileHash=%q", got, content, created.FileHash)
	}
}

func TestGetByIDNotFound(t *testing.T) {
	svc, _ := newEnv(t)

	if _, err := svc.GetByID(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ожидалась ErrNotFound, получено %v", err)
	}
}

func TestUpdate(t *testing.T) {
	svc, _ := newEnv(t)

	created, err := svc.Create(model.CreateMarkdownFileInput{Content: "старое"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	updated, err := svc.Update(created.ID, model.UpdateMarkdownFileInput{Content: "новое"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Content != "новое" {
		t.Fatalf("Update.Content = %q, ожидается новое", updated.Content)
	}

	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Content != "новое" {
		t.Fatalf("после Update Content = %q, ожидается новое", got.Content)
	}
	if got.FileHash != created.FileHash {
		t.Fatalf("FileHash изменился: %q -> %q", created.FileHash, got.FileHash)
	}
}

func TestUpdateNotFound(t *testing.T) {
	svc, _ := newEnv(t)

	if _, err := svc.Update(999, model.UpdateMarkdownFileInput{Content: "x"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ожидалась ErrNotFound, получено %v", err)
	}
}
