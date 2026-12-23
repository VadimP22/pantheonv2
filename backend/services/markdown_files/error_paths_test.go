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

func newEnvWithDB(t *testing.T) (*MarkdownFileService, *sql.DB, string) {
	t.Helper()
	dir := t.TempDir()
	db := testdb.New(t)
	return New(repo.New(db, dir)), db, dir
}

func requireMarkdownGenericError(t *testing.T, err error, fragments ...string) {
	t.Helper()
	if err == nil {
		t.Fatal("ожидалась ошибка")
	}
	if errors.Is(err, ErrNotFound) {
		t.Fatalf("неожиданная ErrNotFound: %v", err)
	}
	if errors.Is(err, ErrInvalidInput) {
		t.Fatalf("неожиданная ErrInvalidInput: %v", err)
	}
	for _, fragment := range fragments {
		if !strings.Contains(err.Error(), fragment) {
			t.Fatalf("ошибка %q не содержит %q", err.Error(), fragment)
		}
	}
}

func TestCreatePropagatesFilesystemError(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	if err := os.WriteFile(dir, []byte("not a directory"), 0o644); err != nil {
		t.Fatalf("подготовить занятый путь: %v", err)
	}
	db := testdb.New(t)
	svc := New(repo.New(db, dir))

	got, err := svc.Create(model.CreateMarkdownFileInput{Content: "содержимое"})
	if got != (model.MarkdownFile{}) {
		t.Fatalf("Create = %+v, ожидается нулевое значение", got)
	}
	requireMarkdownGenericError(t, err, "create markdown file", "create data dir")

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
		t.Fatalf("посчитать markdown-строки: %v", err)
	}
	if count != 0 {
		t.Fatalf("markdown_files=%d, ожидается 0", count)
	}
	data, err := os.ReadFile(dir)
	if err != nil {
		t.Fatalf("прочитать занятый путь: %v", err)
	}
	if string(data) != "not a directory" {
		t.Fatalf("содержимое занятого пути = %q", string(data))
	}
}

func TestCreateCleansUpOnRepositoryError(t *testing.T) {
	svc, db, dir := newEnvWithDB(t)
	if _, err := db.Exec(
		"CREATE TRIGGER fail_markdown_create BEFORE INSERT ON markdown_files BEGIN SELECT RAISE(ABORT, 'create markdown file trigger'); END",
	); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}

	content := "содержимое"
	got, err := svc.Create(model.CreateMarkdownFileInput{Content: content})
	if got != (model.MarkdownFile{}) {
		t.Fatalf("Create = %+v, ожидается нулевое значение", got)
	}
	requireMarkdownGenericError(t, err, "create markdown file", "create markdown file trigger")

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
		t.Fatalf("посчитать markdown-строки: %v", err)
	}
	if count != 0 {
		t.Fatalf("markdown_files=%d, ожидается 0", count)
	}
	path := filepath.Join(dir, hashHex(content)+".md")
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("файл %q должен отсутствовать, stat error = %v", path, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("прочитать каталог данных: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("остались файлы в каталоге данных: %v", entries)
	}
}

func TestGetByIDPropagatesNonNotFoundError(t *testing.T) {
	t.Run("закрытая БД", func(t *testing.T) {
		svc, db, _ := newEnvWithDB(t)
		if err := db.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}

		got, err := svc.GetByID(42)
		if got != (model.MarkdownFile{}) {
			t.Fatalf("GetByID = %+v, ожидается нулевое значение", got)
		}
		requireMarkdownGenericError(t, err, "get markdown file by id")
		if errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("ошибка не должна быть sql.ErrNoRows: %v", err)
		}
	})

	t.Run("файл отсутствует", func(t *testing.T) {
		svc, _, dir := newEnvWithDB(t)
		created, err := svc.Create(model.CreateMarkdownFileInput{Content: "исчезающее"})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if err := os.Remove(filepath.Join(dir, created.FileHash+".md")); err != nil {
			t.Fatalf("удалить markdown-файл: %v", err)
		}

		got, err := svc.GetByID(created.ID)
		if got != (model.MarkdownFile{}) {
			t.Fatalf("GetByID = %+v, ожидается нулевое значение", got)
		}
		requireMarkdownGenericError(t, err, "get markdown file by id", "read markdown file")
		if errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("ошибка не должна быть sql.ErrNoRows: %v", err)
		}
	})
}

func TestUpdatePropagatesRepositoryError(t *testing.T) {
	svc, db, dir := newEnvWithDB(t)
	created, err := svc.Create(model.CreateMarkdownFileInput{Content: "старое"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := db.Exec(
		"CREATE TRIGGER fail_markdown_update BEFORE UPDATE ON markdown_files BEGIN SELECT RAISE(ABORT, 'update markdown file trigger'); END",
	); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}

	updated, err := svc.Update(created.ID, model.UpdateMarkdownFileInput{Content: "новое"})
	if updated != (model.MarkdownFile{}) {
		t.Fatalf("Update = %+v, ожидается нулевое значение", updated)
	}
	requireMarkdownGenericError(t, err, "update markdown file", "update markdown file trigger")

	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got != created {
		t.Fatalf("строка изменилась: %+v, ожидается %+v", got, created)
	}
	newPath := filepath.Join(dir, hashHex("новое")+".md")
	if _, err := os.Stat(newPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("файл %q должен отсутствовать, stat error = %v", newPath, err)
	}
}
