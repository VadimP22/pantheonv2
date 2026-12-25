package announcements

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	model "backend/model/announcements"
)

func TestDeleteCleanup(t *testing.T) {
	t.Run("общая ссылка сохраняет markdown и файл", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		mdID := seedMarkdownWithContent(t, mrepo, "общий")
		filePath := filepath.Join(dir, sha256Hex("общий")+".md")
		first, err := svc.Create(model.CreateAnnouncementInput{Title: "первое", MarkdownFileID: mdID})
		if err != nil {
			t.Fatalf("Create первого: %v", err)
		}
		second, err := svc.Create(model.CreateAnnouncementInput{Title: "второе", MarkdownFileID: mdID})
		if err != nil {
			t.Fatalf("Create второго: %v", err)
		}

		if err := svc.Delete(first.ID); err != nil {
			t.Fatalf("Delete первого: %v", err)
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", mdID).Scan(&count); err != nil {
			t.Fatalf("посчитать markdown_files: %v", err)
		}
		if count != 1 {
			t.Fatalf("markdown_files = %d, ожидается 1", count)
		}
		if _, err := os.Stat(filePath); err != nil {
			t.Fatalf("файл удалён при общей ссылке: %v", err)
		}

		if err := svc.Delete(second.ID); err != nil {
			t.Fatalf("Delete второго: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", mdID).Scan(&count); err != nil {
			t.Fatalf("посчитать markdown_files после второго удаления: %v", err)
		}
		if count != 0 {
			t.Fatalf("активных markdown_files после второго удаления = %d, ожидается 0", count)
		}
		if _, err := os.Stat(filePath); err != nil {
			t.Fatalf("файл удалён после последней ссылки: %v", err)
		}
		if entries := dirEntries(t, dir); len(entries) != 1 {
			t.Fatalf("файл должен остаться: %v", entries)
		}
	})

	t.Run("общий хэш сохраняет файл до последней строки", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		content := "общий контент"
		hash := sha256Hex(content)
		firstMarkdown := seedMarkdownWithContent(t, mrepo, content)
		secondMarkdown := seedMarkdownWithContent(t, mrepo, content)
		ann1, err := svc.Create(model.CreateAnnouncementInput{Title: "первое", MarkdownFileID: firstMarkdown})
		if err != nil {
			t.Fatalf("Create первого: %v", err)
		}
		ann2, err := svc.Create(model.CreateAnnouncementInput{Title: "второе", MarkdownFileID: secondMarkdown})
		if err != nil {
			t.Fatalf("Create второго: %v", err)
		}
		filePath := filepath.Join(dir, hash+".md")

		if err := svc.Delete(ann1.ID); err != nil {
			t.Fatalf("Delete первого: %v", err)
		}
		var firstCount, secondCount int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", firstMarkdown).Scan(&firstCount); err != nil {
			t.Fatalf("посчитать первую строку: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", secondMarkdown).Scan(&secondCount); err != nil {
			t.Fatalf("посчитать вторую строку: %v", err)
		}
		if firstCount != 0 || secondCount != 1 {
			t.Fatalf("markdown_files: first=%d second=%d, ожидается 0 и 1", firstCount, secondCount)
		}
		if _, err := os.Stat(filePath); err != nil {
			t.Fatalf("общий файл удалён при наличии второй строки: %v", err)
		}

		if err := svc.Delete(ann2.ID); err != nil {
			t.Fatalf("Delete второго: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", secondMarkdown).Scan(&secondCount); err != nil {
			t.Fatalf("посчитать вторую строку после удаления: %v", err)
		}
		if secondCount != 0 {
			t.Fatalf("активная вторая строка markdown_files осталась: %d", secondCount)
		}
		if _, err := os.Stat(filePath); err != nil {
			t.Fatalf("общий файл удалён после последней строки: %v", err)
		}
		if entries := dirEntries(t, dir); len(entries) != 1 {
			t.Fatalf("файл должен остаться: %v", entries)
		}
	})

	t.Run("ошибка удаления не удаляет строки и файл", func(t *testing.T) {
		svc, _, db, dir := newEnvWithDB(t)
		created, err := svc.CreateWithMarkdownContent("Заголовок", "Описание", "содержимое")
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent: %v", err)
		}
		filePath := filepath.Join(dir, sha256Hex("содержимое")+".md")
		if _, err := db.Exec("CREATE TRIGGER fail_delete BEFORE UPDATE OF deleted ON announcements BEGIN SELECT RAISE(ABORT, 'delete blocked'); END"); err != nil {
			t.Fatalf("создать триггер: %v", err)
		}
		err = svc.Delete(created.ID)
		if err == nil {
			t.Fatal("Delete не вернул ошибку")
		}
		if !strings.Contains(err.Error(), "delete blocked") {
			t.Fatalf("неожиданная ошибка Delete: %v", err)
		}
		if _, err := svc.GetByID(created.ID); err != nil {
			t.Fatalf("объявление удалено несмотря на ошибку: %v", err)
		}
		var markdownCount int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ?", created.MarkdownFileID).Scan(&markdownCount); err != nil {
			t.Fatalf("посчитать markdown_files: %v", err)
		}
		if markdownCount != 1 {
			t.Fatalf("markdown_files = %d, ожидается 1", markdownCount)
		}
		if _, err := os.Stat(filePath); err != nil {
			t.Fatalf("файл удалён несмотря на ошибку: %v", err)
		}
	})
}

func TestUpdateMarkdownCleanup(t *testing.T) {
	t.Run("смена markdown удаляет старую строку и файл", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		firstMarkdown := seedMarkdownWithContent(t, mrepo, "первый")
		secondMarkdown := seedMarkdownWithContent(t, mrepo, "второй")
		announcement, err := svc.Create(model.CreateAnnouncementInput{Title: "t", MarkdownFileID: firstMarkdown})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		updated, err := svc.Update(announcement.ID, model.UpdateAnnouncementInput{MarkdownFileID: ptr(secondMarkdown)})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if updated.MarkdownFileID != secondMarkdown {
			t.Fatalf("MarkdownFileID = %d, ожидается %d", updated.MarkdownFileID, secondMarkdown)
		}
		var firstActive, firstDeleted, secondActive int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", firstMarkdown).Scan(&firstActive); err != nil {
			t.Fatalf("посчитать первый markdown: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 1", firstMarkdown).Scan(&firstDeleted); err != nil {
			t.Fatalf("посчитать удалённый первый markdown: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", secondMarkdown).Scan(&secondActive); err != nil {
			t.Fatalf("посчитать второй markdown: %v", err)
		}
		if firstActive != 0 || firstDeleted != 1 || secondActive != 1 {
			t.Fatalf("markdown_files: firstActive=%d firstDeleted=%d secondActive=%d, ожидается 0 и 1 и 1", firstActive, firstDeleted, secondActive)
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex("первый")+".md")); err != nil {
			t.Fatalf("старый файл удалён: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex("второй")+".md")); err != nil {
			t.Fatalf("новый файл отсутствует: %v", err)
		}
		if entries := dirEntries(t, dir); len(entries) != 2 {
			t.Fatalf("файлы в каталоге: %v", entries)
		}
	})

	t.Run("общая ссылка сохраняет старую строку и файл", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		firstMarkdown := seedMarkdownWithContent(t, mrepo, "первый")
		secondMarkdown := seedMarkdownWithContent(t, mrepo, "второй")
		first, err := svc.Create(model.CreateAnnouncementInput{Title: "первое", MarkdownFileID: firstMarkdown})
		if err != nil {
			t.Fatalf("Create первого: %v", err)
		}
		second, err := svc.Create(model.CreateAnnouncementInput{Title: "второе", MarkdownFileID: firstMarkdown})
		if err != nil {
			t.Fatalf("Create второго: %v", err)
		}
		firstFile := filepath.Join(dir, sha256Hex("первый")+".md")

		if _, err := svc.Update(first.ID, model.UpdateAnnouncementInput{MarkdownFileID: ptr(secondMarkdown)}); err != nil {
			t.Fatalf("Update первого: %v", err)
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", firstMarkdown).Scan(&count); err != nil {
			t.Fatalf("посчитать markdown_files: %v", err)
		}
		if count != 1 {
			t.Fatalf("активная старая строка удалена при общей ссылке: %d", count)
		}
		if _, err := os.Stat(firstFile); err != nil {
			t.Fatalf("старый файл удалён при общей ссылке: %v", err)
		}

		if _, err := svc.Update(second.ID, model.UpdateAnnouncementInput{MarkdownFileID: ptr(secondMarkdown)}); err != nil {
			t.Fatalf("Update второго: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", firstMarkdown).Scan(&count); err != nil {
			t.Fatalf("посчитать markdown_files после второй смены: %v", err)
		}
		if count != 0 {
			t.Fatalf("активная старая строка не удалена: %d", count)
		}
		if _, err := os.Stat(firstFile); err != nil {
			t.Fatalf("старый файл удалён: %v", err)
		}
	})

	t.Run("общий хэш сохраняет файл", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		sharedContent := "общий"
		firstMarkdown := seedMarkdownWithContent(t, mrepo, sharedContent)
		neighborMarkdown := seedMarkdownWithContent(t, mrepo, sharedContent)
		secondMarkdown := seedMarkdownWithContent(t, mrepo, "второй")
		announcement, err := svc.Create(model.CreateAnnouncementInput{Title: "t", MarkdownFileID: firstMarkdown})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		if _, err := svc.Update(announcement.ID, model.UpdateAnnouncementInput{MarkdownFileID: ptr(secondMarkdown)}); err != nil {
			t.Fatalf("Update: %v", err)
		}
		var firstCount, neighborCount int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", firstMarkdown).Scan(&firstCount); err != nil {
			t.Fatalf("посчитать первую строку: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", neighborMarkdown).Scan(&neighborCount); err != nil {
			t.Fatalf("посчитать строку-соседа: %v", err)
		}
		if firstCount != 0 || neighborCount != 1 {
			t.Fatalf("markdown_files: first=%d neighbor=%d, ожидается 0 и 1", firstCount, neighborCount)
		}
		sharedFile := filepath.Join(dir, sha256Hex(sharedContent)+".md")
		if _, err := os.Stat(sharedFile); err != nil {
			t.Fatalf("общий файл удалён при наличии строки-соседа: %v", err)
		}

		neighborAnnouncement, err := svc.Create(model.CreateAnnouncementInput{Title: "сосед", MarkdownFileID: neighborMarkdown})
		if err != nil {
			t.Fatalf("Create соседа: %v", err)
		}
		if err := svc.Delete(neighborAnnouncement.ID); err != nil {
			t.Fatalf("Delete соседа: %v", err)
		}
		if _, err := os.Stat(sharedFile); err != nil {
			t.Fatalf("общий файл удалён после последней строки: %v", err)
		}
	})

	t.Run("ошибка обновления не удаляет старую строку и файл", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		firstMarkdown := seedMarkdownWithContent(t, mrepo, "первый")
		announcement, err := svc.Create(model.CreateAnnouncementInput{Title: "t", MarkdownFileID: firstMarkdown})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		firstFile := filepath.Join(dir, sha256Hex("первый")+".md")

		if _, err := svc.Update(announcement.ID, model.UpdateAnnouncementInput{MarkdownFileID: ptr(int64(999))}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("Update с неизвестным markdown: err = %v, ожидается ErrInvalidInput", err)
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ?", firstMarkdown).Scan(&count); err != nil {
			t.Fatalf("посчитать markdown_files: %v", err)
		}
		if count != 1 {
			t.Fatalf("markdown_files = %d, ожидается 1", count)
		}
		if _, err := os.Stat(firstFile); err != nil {
			t.Fatalf("файл удалён при ошибке: %v", err)
		}
		got, err := svc.GetByID(announcement.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.MarkdownFileID != firstMarkdown {
			t.Fatalf("MarkdownFileID = %d, ожидается %d", got.MarkdownFileID, firstMarkdown)
		}
	})

	t.Run("ошибка commit откатывает удаление старой строки и файла", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		firstMarkdown := seedMarkdownWithContent(t, mrepo, "первый")
		secondMarkdown := seedMarkdownWithContent(t, mrepo, "второй")
		announcement, err := svc.Create(model.CreateAnnouncementInput{Title: "t", MarkdownFileID: firstMarkdown})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		firstFile := filepath.Join(dir, sha256Hex("первый")+".md")

		statements := []string{
			"PRAGMA foreign_keys = ON",
			"CREATE TABLE cleanup_parent (id INTEGER PRIMARY KEY)",
			"CREATE TABLE cleanup_child (id INTEGER PRIMARY KEY, parent_id INTEGER NOT NULL REFERENCES cleanup_parent(id) DEFERRABLE INITIALLY DEFERRED)",
			"CREATE TRIGGER fail_commit_after_update AFTER UPDATE ON announcements BEGIN INSERT INTO cleanup_child (parent_id) VALUES (999); END",
		}
		for _, stmt := range statements {
			if _, err := db.Exec(stmt); err != nil {
				t.Fatalf("подготовить commit-ошибку: %v", err)
			}
		}

		_, err = svc.Update(announcement.ID, model.UpdateAnnouncementInput{MarkdownFileID: ptr(secondMarkdown)})
		if err == nil {
			t.Fatal("Update не вернул ошибку commit")
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ?", firstMarkdown).Scan(&count); err != nil {
			t.Fatalf("посчитать markdown_files: %v", err)
		}
		if count != 1 {
			t.Fatalf("старая строка markdown_files удалена при откате: %d", count)
		}
		if _, err := os.Stat(firstFile); err != nil {
			t.Fatalf("старый файл удалён при откате: %v", err)
		}
		got, err := svc.GetByID(announcement.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.MarkdownFileID != firstMarkdown {
			t.Fatalf("MarkdownFileID = %d, ожидается %d", got.MarkdownFileID, firstMarkdown)
		}
	})
}

func openAnnouncementConflictSchema(t *testing.T, db *sql.DB) {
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
