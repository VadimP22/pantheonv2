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

func newEnv(t *testing.T) (*MarkdownFileService, string) {
	t.Helper()
	dir := t.TempDir()
	db := testdb.New(t)
	return New(repo.New(db, dir)), dir
}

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

func TestEmptyContentAllowed(t *testing.T) {
	t.Run("Create принимает пустую строку", func(t *testing.T) {
		svc, dir := newEnv(t)

		created, err := svc.Create(model.CreateMarkdownFileInput{Content: ""})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if created.ID < 1 || created.Content != "" {
			t.Fatalf("Create = %+v, ожидается положительный ID и пустой Content", created)
		}
		if want := hashHex(""); created.FileHash != want {
			t.Fatalf("FileHash = %q, ожидается %q", created.FileHash, want)
		}
		data, err := os.ReadFile(filepath.Join(dir, created.FileHash+".md"))
		if err != nil {
			t.Fatalf("прочитать файл: %v", err)
		}
		if len(data) != 0 {
			t.Fatalf("размер файла = %d, ожидается 0", len(data))
		}
		got, err := svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.Content != "" || got.FileHash != created.FileHash {
			t.Fatalf("GetByID = %+v, ожидается пустой Content и FileHash %q", got, created.FileHash)
		}
	})

	t.Run("Update принимает пустую строку", func(t *testing.T) {
		svc, dir := newEnv(t)
		created, err := svc.Create(model.CreateMarkdownFileInput{Content: "старое"})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		updated, err := svc.Update(created.ID, model.UpdateMarkdownFileInput{Content: ""})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if updated.Content != "" {
			t.Fatalf("Update.Content = %q, ожидается пустая строка", updated.Content)
		}
		if want := hashHex(""); updated.FileHash != want {
			t.Fatalf("Update.FileHash = %q, ожидается %q", updated.FileHash, want)
		}
		data, err := os.ReadFile(filepath.Join(dir, updated.FileHash+".md"))
		if err != nil {
			t.Fatalf("прочитать файл: %v", err)
		}
		if len(data) != 0 {
			t.Fatalf("размер файла = %d, ожидается 0", len(data))
		}
		got, err := svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.Content != "" || got.FileHash != updated.FileHash {
			t.Fatalf("GetByID = %+v, ожидается пустой Content и FileHash %q", got, updated.FileHash)
		}
	})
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
	wantHash := hashHex("новое")
	if updated.Content != "новое" || updated.FileHash != wantHash {
		t.Fatalf("Update = %+v, ожидается Content=новое FileHash=%q", updated, wantHash)
	}

	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Content != "новое" {
		t.Fatalf("после Update Content = %q, ожидается новое", got.Content)
	}
	if got.FileHash != wantHash {
		t.Fatalf("FileHash после Update = %q, ожидается %q", got.FileHash, wantHash)
	}
}

func TestUpdateNotFound(t *testing.T) {
	svc, _ := newEnv(t)

	if _, err := svc.Update(999, model.UpdateMarkdownFileInput{Content: "x"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ожидалась ErrNotFound, получено %v", err)
	}
}

func TestGetByIDRepairsLegacyHashMismatch(t *testing.T) {
	svc, dir := newEnv(t)
	originalContent := "исходное"
	actualContent := "новое полное содержимое"
	originalHash := hashHex(originalContent)
	actualHash := hashHex(actualContent)

	created, err := svc.Create(model.CreateMarkdownFileInput{Content: originalContent})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, originalHash+".md"), []byte(actualContent), 0o644); err != nil {
		t.Fatalf("смоделировать legacy-порчу: %v", err)
	}

	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.FileHash != actualHash || got.Content != actualContent {
		t.Fatalf("GetByID = %+v, ожидается FileHash=%q Content=%q", got, actualHash, actualContent)
	}
	data, err := os.ReadFile(filepath.Join(dir, actualHash+".md"))
	if err != nil {
		t.Fatalf("прочитать восстановленный файл: %v", err)
	}
	if string(data) != actualContent {
		t.Fatalf("содержимое восстановленного файла = %q", string(data))
	}
	again, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("повторный GetByID: %v", err)
	}
	if again != got {
		t.Fatalf("повторный GetByID = %+v, ожидается %+v", again, got)
	}
	updated, err := svc.Update(created.ID, model.UpdateMarkdownFileInput{Content: "после"})
	if err != nil {
		t.Fatalf("Update после восстановления: %v", err)
	}
	if updated.FileHash != hashHex("после") || updated.Content != "после" {
		t.Fatalf("Update = %+v", updated)
	}
}
