package announcements

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	model "backend/model/announcements"
	markmodel "backend/model/markdown_files"
)

func countRowsForUpdateTest(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM " + table + " WHERE deleted = 0").Scan(&count); err != nil {
		t.Fatalf("посчитать %s: %v", table, err)
	}
	return count
}

func setupUpdateCommitFailure(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("включить foreign_keys: %v", err)
	}
	statements := []string{
		"CREATE TABLE update_cleanup_parent (id INTEGER PRIMARY KEY)",
		"CREATE TABLE update_cleanup_child (id INTEGER PRIMARY KEY, parent_id INTEGER NOT NULL REFERENCES update_cleanup_parent(id) DEFERRABLE INITIALLY DEFERRED)",
		"CREATE TRIGGER fail_commit_after_announcement_update AFTER UPDATE ON announcements BEGIN INSERT INTO update_cleanup_child (parent_id) VALUES (999); END",
	}
	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("подготовить commit-ошибку Update: %v", err)
		}
	}
}

func callUpdateRecover(svc *AnnouncementService, id int64, in model.UpdateAnnouncementInput) (ann model.Announcement, err error, recovered any) {
	defer func() {
		recovered = recover()
	}()
	ann, err = svc.Update(id, in)
	return ann, err, recovered
}

func TestUpdateWithMarkdownContent(t *testing.T) {
	t.Run("только content", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		oldContent := "старый контент"
		newContent := "новый контент"
		created, err := svc.CreateWithMarkdownContent("Заголовок", "Описание", oldContent)
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent: %v", err)
		}
		oldPath := filepath.Join(dir, sha256Hex(oldContent)+".md")
		newPath := filepath.Join(dir, sha256Hex(newContent)+".md")

		updated, err := svc.Update(created.ID, model.UpdateAnnouncementInput{Content: ptr(newContent)})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if updated.MarkdownFileID == created.MarkdownFileID || updated.MarkdownFileID <= 0 {
			t.Fatalf("MarkdownFileID = %d, ожидается новый id вместо %d", updated.MarkdownFileID, created.MarkdownFileID)
		}
		if updated.Title != "Заголовок" || updated.Description != "Описание" {
			t.Fatalf("объявление = %+v", updated)
		}
		got, err := svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got != updated {
			t.Fatalf("GetByID = %+v, ожидается %+v", got, updated)
		}
		markdown, err := mrepo.GetByID(updated.MarkdownFileID)
		if err != nil {
			t.Fatalf("GetByID markdown: %v", err)
		}
		if markdown.Content != newContent || markdown.FileHash != sha256Hex(newContent) {
			t.Fatalf("markdown = %+v", *markdown)
		}
		if _, err := os.Stat(newPath); err != nil {
			t.Fatalf("новый файл отсутствует: %v", err)
		}
		if _, err := os.Stat(oldPath); err != nil {
			t.Fatalf("старый файл удалён: %v", err)
		}
		if countRowsForUpdateTest(t, db, "markdown_files") != 1 {
			t.Fatalf("markdown_files = %d, ожидается 1", countRowsForUpdateTest(t, db, "markdown_files"))
		}
		entries := dirEntries(t, dir)
		if len(entries) != 2 {
			t.Fatalf("файлы в каталоге: %v", entries)
		}
		foundOld, foundNew := false, false
		for _, name := range entries {
			if name == sha256Hex(oldContent)+".md" {
				foundOld = true
			}
			if name == sha256Hex(newContent)+".md" {
				foundNew = true
			}
		}
		if !foundOld || !foundNew {
			t.Fatalf("файлы в каталоге: %v", entries)
		}
	})

	t.Run("title description и content", func(t *testing.T) {
		svc, mrepo, _, _ := newEnvWithDB(t)
		created, err := svc.CreateWithMarkdownContent("Старый", "Старое описание", "старый")
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent: %v", err)
		}
		updated, err := svc.Update(created.ID, model.UpdateAnnouncementInput{
			Title:       ptr("Новый"),
			Description: ptr("Новое описание"),
			Content:     ptr("# Новый markdown"),
		})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if updated.Title != "Новый" || updated.Description != "Новое описание" || updated.MarkdownFileID == created.MarkdownFileID {
			t.Fatalf("updated = %+v", updated)
		}
		markdown, err := mrepo.GetByID(updated.MarkdownFileID)
		if err != nil {
			t.Fatalf("GetByID markdown: %v", err)
		}
		if markdown.Content != "# Новый markdown" {
			t.Fatalf("content = %q", markdown.Content)
		}
	})

	t.Run("пустой content допустим", func(t *testing.T) {
		svc, mrepo, _, _ := newEnvWithDB(t)
		created, err := svc.CreateWithMarkdownContent("Заголовок", "", "непустой")
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent: %v", err)
		}
		updated, err := svc.Update(created.ID, model.UpdateAnnouncementInput{Content: ptr("")})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		markdown, err := mrepo.GetByID(updated.MarkdownFileID)
		if err != nil {
			t.Fatalf("GetByID markdown: %v", err)
		}
		if markdown.Content != "" || markdown.FileHash != sha256Hex("") {
			t.Fatalf("markdown = %+v", *markdown)
		}
	})

	t.Run("тот же content сохраняет файл", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		content := "одинаковый"
		created, err := svc.CreateWithMarkdownContent("Заголовок", "", content)
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent: %v", err)
		}
		updated, err := svc.Update(created.ID, model.UpdateAnnouncementInput{Content: ptr(content)})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if updated.MarkdownFileID == created.MarkdownFileID {
			t.Fatalf("ожидался новый markdown id")
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex(content)+".md")); err != nil {
			t.Fatalf("файл удалён при обновлении на тот же контент: %v", err)
		}
		if countRowsForUpdateTest(t, db, "markdown_files") != 1 {
			t.Fatalf("markdown_files = %d, ожидается 1", countRowsForUpdateTest(t, db, "markdown_files"))
		}
		markdown, err := mrepo.GetByID(updated.MarkdownFileID)
		if err != nil {
			t.Fatalf("GetByID markdown: %v", err)
		}
		if markdown.Content != content {
			t.Fatalf("content = %q", markdown.Content)
		}
	})
}

func TestUpdateWithMarkdownContentValidation(t *testing.T) {
	t.Run("content и markdown_file_id одновременно", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		created, err := svc.CreateWithMarkdownContent("Заголовок", "", "старый")
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent: %v", err)
		}
		mdID := seedMarkdownWithContent(t, mrepo, "другой")
		_, err = svc.Update(created.ID, model.UpdateAnnouncementInput{
			Content:        ptr("новый"),
			MarkdownFileID: &mdID,
		})
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("err = %v, ожидается ErrInvalidInput", err)
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex("новый")+".md")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("файл создан при невалидной комбинации: %v", err)
		}
		if countRowsForUpdateTest(t, db, "markdown_files") != 2 {
			t.Fatalf("markdown_files = %d, ожидается 2", countRowsForUpdateTest(t, db, "markdown_files"))
		}
	})

	t.Run("пустой title с content", func(t *testing.T) {
		svc, _, db, dir := newEnvWithDB(t)
		created, err := svc.CreateWithMarkdownContent("Заголовок", "", "старый")
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent: %v", err)
		}
		for _, title := range []string{"", "   "} {
			_, err = svc.Update(created.ID, model.UpdateAnnouncementInput{
				Title:   ptr(title),
				Content: ptr("новый"),
			})
			if !errors.Is(err, ErrInvalidInput) || !strings.Contains(err.Error(), "title is required") {
				t.Fatalf("title=%q: err = %v, ожидается ErrInvalidInput title is required", title, err)
			}
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex("новый")+".md")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("файл создан при пустом title: %v", err)
		}
		if countRowsForUpdateTest(t, db, "markdown_files") != 1 {
			t.Fatalf("markdown_files = %d, ожидается 1", countRowsForUpdateTest(t, db, "markdown_files"))
		}
	})

	t.Run("лимит размера", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		created, err := svc.CreateWithMarkdownContent("Заголовок", "", "старый")
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent: %v", err)
		}
		maxContent := strings.Repeat("a", markmodel.MaxContentBytes)
		updated, err := svc.Update(created.ID, model.UpdateAnnouncementInput{Content: &maxContent})
		if err != nil {
			t.Fatalf("Update(max): %v", err)
		}
		markdown, err := mrepo.GetByID(updated.MarkdownFileID)
		if err != nil {
			t.Fatalf("GetByID markdown: %v", err)
		}
		if len(markdown.Content) != markmodel.MaxContentBytes {
			t.Fatalf("len(Content) = %d", len(markdown.Content))
		}
		oversized := strings.Repeat("b", markmodel.MaxContentBytes+1)
		_, err = svc.Update(created.ID, model.UpdateAnnouncementInput{Content: &oversized})
		if !errors.Is(err, ErrInvalidInput) || !strings.Contains(err.Error(), "превышает") {
			t.Fatalf("err = %v, ожидается ErrInvalidInput превышает", err)
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex(oversized)+".md")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("файл создан при превышении размера: %v", err)
		}
		if countRowsForUpdateTest(t, db, "markdown_files") != 1 {
			t.Fatalf("markdown_files = %d, ожидается 1", countRowsForUpdateTest(t, db, "markdown_files"))
		}
	})

	t.Run("отсутствующее объявление", func(t *testing.T) {
		svc, _, db, dir := newEnvWithDB(t)
		_, err := svc.Update(999, model.UpdateAnnouncementInput{Content: ptr("новый")})
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("err = %v, ожидается ErrNotFound", err)
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex("новый")+".md")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("файл остался после ErrNotFound: %v", err)
		}
		if countRowsForUpdateTest(t, db, "markdown_files") != 0 {
			t.Fatalf("markdown_files = %d, ожидается 0", countRowsForUpdateTest(t, db, "markdown_files"))
		}
	})
}

func TestUpdateWithMarkdownContentSharedReferences(t *testing.T) {
	t.Run("общая строка markdown не меняется", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		oldContent := "общий старый"
		first, err := svc.CreateWithMarkdownContent("Первое", "", oldContent)
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent первого: %v", err)
		}
		second, err := svc.Create(model.CreateAnnouncementInput{
			Title:          "Второе",
			MarkdownFileID: first.MarkdownFileID,
		})
		if err != nil {
			t.Fatalf("Create второго: %v", err)
		}
		newContent := "новый первый"
		updated, err := svc.Update(first.ID, model.UpdateAnnouncementInput{Content: ptr(newContent)})
		if err != nil {
			t.Fatalf("Update первого: %v", err)
		}
		if updated.MarkdownFileID == first.MarkdownFileID {
			t.Fatalf("ожидался новый markdown id")
		}
		gotSecond, err := svc.GetByID(second.ID)
		if err != nil {
			t.Fatalf("GetByID второго: %v", err)
		}
		if gotSecond.MarkdownFileID != first.MarkdownFileID {
			t.Fatalf("MarkdownFileID второго = %d, ожидается %d", gotSecond.MarkdownFileID, first.MarkdownFileID)
		}
		oldMarkdown, err := mrepo.GetByID(first.MarkdownFileID)
		if err != nil {
			t.Fatalf("GetByID старого markdown: %v", err)
		}
		if oldMarkdown.Content != oldContent {
			t.Fatalf("старый markdown изменён: %q", oldMarkdown.Content)
		}
		if countRowsForUpdateTest(t, db, "markdown_files") != 2 {
			t.Fatalf("markdown_files = %d, ожидается 2", countRowsForUpdateTest(t, db, "markdown_files"))
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex(oldContent)+".md")); err != nil {
			t.Fatalf("старый общий файл удалён: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex(newContent)+".md")); err != nil {
			t.Fatalf("новый файл отсутствует: %v", err)
		}
	})

	t.Run("общий file_hash сохраняет файл для соседа", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		sharedContent := "общий хеш"
		first, err := svc.CreateWithMarkdownContent("Первое", "", sharedContent)
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent первого: %v", err)
		}
		second, err := svc.CreateWithMarkdownContent("Второе", "", sharedContent)
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent второго: %v", err)
		}
		if first.MarkdownFileID == second.MarkdownFileID {
			t.Fatalf("ожидались разные строки markdown_files")
		}
		updated, err := svc.Update(first.ID, model.UpdateAnnouncementInput{Content: ptr("другой контент")})
		if err != nil {
			t.Fatalf("Update первого: %v", err)
		}
		if updated.MarkdownFileID <= 0 {
			t.Fatalf("MarkdownFileID = %d", updated.MarkdownFileID)
		}
		var oldRowCount int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", first.MarkdownFileID).Scan(&oldRowCount); err != nil {
			t.Fatalf("посчитать старую строку: %v", err)
		}
		if oldRowCount != 0 {
			t.Fatalf("старая строка не удалена: %d", oldRowCount)
		}
		neighbor, err := mrepo.GetByID(second.MarkdownFileID)
		if err != nil {
			t.Fatalf("GetByID соседнего markdown: %v", err)
		}
		if neighbor.Content != sharedContent {
			t.Fatalf("соседний markdown изменён: %q", neighbor.Content)
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex(sharedContent)+".md")); err != nil {
			t.Fatalf("общий файл удалён при наличии соседней строки: %v", err)
		}
		if countRowsForUpdateTest(t, db, "markdown_files") != 2 {
			t.Fatalf("markdown_files = %d, ожидается 2", countRowsForUpdateTest(t, db, "markdown_files"))
		}
	})
}

func TestUpdateWithMarkdownContentFailureCleanup(t *testing.T) {
	t.Run("ошибка UPDATE announcements", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		oldContent := "старый"
		created, err := svc.CreateWithMarkdownContent("Заголовок", "Описание", oldContent)
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent: %v", err)
		}
		newContent := "новый при ошибке"
		if _, err := db.Exec("CREATE TRIGGER fail_update_content BEFORE UPDATE ON announcements BEGIN SELECT RAISE(ABORT, 'update blocked'); END"); err != nil {
			t.Fatalf("создать trigger: %v", err)
		}
		_, err = svc.Update(created.ID, model.UpdateAnnouncementInput{
			Title:   ptr("Новый заголовок"),
			Content: ptr(newContent),
		})
		if err == nil || !strings.Contains(err.Error(), "update blocked") {
			t.Fatalf("err = %v, ожидается update blocked", err)
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex(newContent)+".md")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("новый файл не удалён при ошибке: %v", err)
		}
		if countRowsForUpdateTest(t, db, "markdown_files") != 1 {
			t.Fatalf("markdown_files = %d, ожидается 1", countRowsForUpdateTest(t, db, "markdown_files"))
		}
		got, err := svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got != created {
			t.Fatalf("объявление изменилось: %+v, ожидается %+v", got, created)
		}
		markdown, err := mrepo.GetByID(created.MarkdownFileID)
		if err != nil {
			t.Fatalf("GetByID markdown: %v", err)
		}
		if markdown.Content != oldContent {
			t.Fatalf("старый markdown изменён: %q", markdown.Content)
		}
	})

	t.Run("ошибка commit", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		oldContent := "старый до commit"
		created, err := svc.CreateWithMarkdownContent("Заголовок", "Описание", oldContent)
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent: %v", err)
		}
		newContent := "новый до commit"
		setupUpdateCommitFailure(t, db)
		_, err = svc.Update(created.ID, model.UpdateAnnouncementInput{
			Title:   ptr("Новый"),
			Content: ptr(newContent),
		})
		if err == nil || !strings.Contains(err.Error(), "commit announcements transaction") {
			t.Fatalf("err = %v, ожидается ошибка commit", err)
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex(newContent)+".md")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("новый файл не удалён при ошибке commit: %v", err)
		}
		if countRowsForUpdateTest(t, db, "markdown_files") != 1 {
			t.Fatalf("markdown_files = %d, ожидается 1", countRowsForUpdateTest(t, db, "markdown_files"))
		}
		got, err := svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got != created {
			t.Fatalf("объявление изменилось после commit-ошибки: %+v", got)
		}
		markdown, err := mrepo.GetByID(created.MarkdownFileID)
		if err != nil {
			t.Fatalf("GetByID markdown: %v", err)
		}
		if markdown.Content != oldContent {
			t.Fatalf("старый markdown изменён: %q", markdown.Content)
		}
	})
}

func TestUpdateWithMarkdownContentPanicCleansUp(t *testing.T) {
	svc, mrepo, db, dir := newEnvWithDB(t)
	oldContent := "старый panic"
	created, err := svc.CreateWithMarkdownContent("Заголовок", "Описание", oldContent)
	if err != nil {
		t.Fatalf("CreateWithMarkdownContent: %v", err)
	}
	newContent := "новый panic"
	filePath := filepath.Join(dir, sha256Hex(newContent)+".md")
	resetAnnouncementPanicProbes()
	installAnnouncementPanicTrigger(t, db, "panic_announcement_update", "BEFORE UPDATE ON announcements", filePath)

	_, opErr, recovered := callUpdateRecover(svc, created.ID, model.UpdateAnnouncementInput{
		Title:   ptr("Новый"),
		Content: ptr(newContent),
	})
	if recovered != "announcement test panic" {
		t.Fatalf("recovered = %v, opErr = %v, ожидается panic", recovered, opErr)
	}
	calls := snapshotAnnouncementPanicProbes()
	if len(calls) == 0 || calls[0].path != filePath || !calls[0].exists {
		t.Fatalf("пробник не подтвердил создание файла до panic: %+v", calls)
	}
	if _, err := os.Stat(filePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("новый файл не удалён после panic: %v", err)
	}
	if countRowsForUpdateTest(t, db, "markdown_files") != 1 {
		t.Fatalf("markdown_files = %d, ожидается 1", countRowsForUpdateTest(t, db, "markdown_files"))
	}
	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got != created {
		t.Fatalf("объявление изменилось после panic: %+v", got)
	}
	markdown, err := mrepo.GetByID(created.MarkdownFileID)
	if err != nil {
		t.Fatalf("GetByID markdown: %v", err)
	}
	if markdown.Content != oldContent {
		t.Fatalf("старый markdown изменён: %q", markdown.Content)
	}
	if _, err := db.Exec("DROP TRIGGER panic_announcement_update"); err != nil {
		t.Fatalf("удалить trigger: %v", err)
	}
	if _, err := svc.Update(created.ID, model.UpdateAnnouncementInput{Content: ptr("после panic")}); err != nil {
		t.Fatalf("Update после panic: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, sha256Hex("после panic")+".md")); err != nil {
		t.Fatalf("файл после panic не создан: %v", err)
	}
	if countRowsForUpdateTest(t, db, "markdown_files") != 1 {
		t.Fatalf("markdown_files после panic = %d, ожидается 1", countRowsForUpdateTest(t, db, "markdown_files"))
	}
}
