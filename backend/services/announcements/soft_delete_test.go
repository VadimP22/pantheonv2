package announcements

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	model "backend/model/announcements"
)

func TestSoftDeleteAnnouncementServiceKeepsFiles(t *testing.T) {
	svc, mrepo, db, dir := newEnvWithDB(t)
	mdID := seedMarkdownWithContent(t, mrepo, "содержимое")
	filePath := filepath.Join(dir, sha256Hex("содержимое")+".md")
	created, err := svc.Create(model.CreateAnnouncementInput{Title: "Объявление", MarkdownFileID: mdID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := svc.Delete(created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.GetByID(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetByID удалённого: %v, ожидается ErrNotFound", err)
	}
	if err := svc.Delete(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("повторный Delete: %v, ожидается ErrNotFound", err)
	}
	if _, err := os.Stat(filePath); err != nil {
		t.Fatalf("файл удалён: %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 1", mdID).Scan(&count); err != nil {
		t.Fatalf("прочитать markdown: %v", err)
	}
	if count != 1 {
		t.Fatalf("markdown строка не помечена удалённой: %d", count)
	}

	otherMD := seedMarkdownWithContent(t, mrepo, "другой")
	if _, err := db.Exec("UPDATE markdown_files SET deleted = 1 WHERE id = ?", otherMD); err != nil {
		t.Fatalf("мягко удалить markdown: %v", err)
	}
	if _, err := svc.Create(model.CreateAnnouncementInput{Title: "Новое", MarkdownFileID: otherMD}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Create с удалённым markdown: %v, ожидается ErrInvalidInput", err)
	}
	if _, err := svc.Update(created.ID, model.UpdateAnnouncementInput{MarkdownFileID: &otherMD}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Update удалённого объявления: %v, ожидается ErrNotFound", err)
	}
}
