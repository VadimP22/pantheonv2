package announcements

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"modernc.org/sqlite"

	"backend/internal/testdb"
	model "backend/model/announcements"
	annrepo "backend/repository/announcements"
	markrepo "backend/repository/markdown_files"
)

func ptr[T any](v T) *T { return &v }

func newEnvWithDB(t *testing.T) (*AnnouncementService, *markrepo.MarkdownFileRepository, *sql.DB, string) {
	t.Helper()
	dir := t.TempDir()
	db := testdb.New(t)
	mrepo := markrepo.New(db, dir)
	return New(annrepo.New(db), mrepo), mrepo, db, dir
}

func newEnv(t *testing.T) (*AnnouncementService, *markrepo.MarkdownFileRepository) {
	t.Helper()
	svc, mrepo, _, _ := newEnvWithDB(t)
	return svc, mrepo
}

func seedMarkdown(t *testing.T, mrepo *markrepo.MarkdownFileRepository) int64 {
	t.Helper()
	id, err := mrepo.Create(sha256Hex("content"), "content")
	if err != nil {
		t.Fatalf("создать markdown-файл: %v", err)
	}
	return id
}

func seedMarkdownWithContent(t *testing.T, mrepo *markrepo.MarkdownFileRepository, content string) int64 {
	t.Helper()
	id, err := mrepo.Create(sha256Hex(content), content)
	if err != nil {
		t.Fatalf("создать markdown-файл: %v", err)
	}
	return id
}

func dirEntries(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		t.Fatalf("прочитать каталог %q: %v", dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

type announcementFileProbeCall struct {
	path   string
	exists bool
}

var (
	announcementFileProbeMu    sync.Mutex
	announcementFileProbeCalls []announcementFileProbeCall
)

type announcementPanicProbeCall struct {
	path   string
	exists bool
}

var (
	announcementPanicProbeMu    sync.Mutex
	announcementPanicProbeCalls []announcementPanicProbeCall
)

func init() {
	sqlite.MustRegisterScalarFunction("test_announcement_file_probe", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		path, _ := args[0].(string)
		_, err := os.Stat(path)
		exists := err == nil
		announcementFileProbeMu.Lock()
		announcementFileProbeCalls = append(announcementFileProbeCalls, announcementFileProbeCall{path: path, exists: exists})
		announcementFileProbeMu.Unlock()
		if exists {
			return int64(1), nil
		}
		return int64(0), nil
	})
	sqlite.MustRegisterScalarFunction("test_announcement_panic_on_file", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		path, _ := args[0].(string)
		_, err := os.Stat(path)
		exists := err == nil
		announcementPanicProbeMu.Lock()
		announcementPanicProbeCalls = append(announcementPanicProbeCalls, announcementPanicProbeCall{path: path, exists: exists})
		announcementPanicProbeMu.Unlock()
		panic("announcement test panic")
	})
}

func resetAnnouncementPanicProbes() {
	announcementPanicProbeMu.Lock()
	announcementPanicProbeCalls = nil
	announcementPanicProbeMu.Unlock()
}

func snapshotAnnouncementPanicProbes() []announcementPanicProbeCall {
	announcementPanicProbeMu.Lock()
	defer announcementPanicProbeMu.Unlock()
	out := make([]announcementPanicProbeCall, len(announcementPanicProbeCalls))
	copy(out, announcementPanicProbeCalls)
	return out
}

func installAnnouncementPanicTrigger(t *testing.T, db *sql.DB, triggerName, event, probePath string) {
	t.Helper()
	escapedPath := strings.ReplaceAll(probePath, "'", "''")
	query := fmt.Sprintf(
		"CREATE TRIGGER %s %s BEGIN SELECT test_announcement_panic_on_file('%s'); END",
		triggerName, event, escapedPath,
	)
	if _, err := db.Exec(query); err != nil {
		t.Fatalf("создать panic-триггер: %v", err)
	}
}

func resetAnnouncementFileProbes() {
	announcementFileProbeMu.Lock()
	announcementFileProbeCalls = nil
	announcementFileProbeMu.Unlock()
}

func snapshotAnnouncementFileProbes() []announcementFileProbeCall {
	announcementFileProbeMu.Lock()
	defer announcementFileProbeMu.Unlock()
	out := make([]announcementFileProbeCall, len(announcementFileProbeCalls))
	copy(out, announcementFileProbeCalls)
	return out
}

func installProbeAbortTrigger(t *testing.T, db *sql.DB, triggerName, table, probePath, message string) {
	t.Helper()
	escapedPath := strings.ReplaceAll(probePath, "'", "''")
	escapedMessage := strings.ReplaceAll(message, "'", "''")
	query := fmt.Sprintf(
		"CREATE TRIGGER %s BEFORE INSERT ON %s BEGIN SELECT test_announcement_file_probe('%s'); SELECT RAISE(ABORT, '%s'); END",
		triggerName, table, escapedPath, escapedMessage,
	)
	if _, err := db.Exec(query); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}
}

func TestCreateValidation(t *testing.T) {
	svc, _ := newEnv(t)

	tests := []struct {
		name string
		in   model.CreateAnnouncementInput
	}{
		{name: "пустой title", in: model.CreateAnnouncementInput{Title: "", MarkdownFileID: 1}},
		{name: "title из пробелов", in: model.CreateAnnouncementInput{Title: "   ", MarkdownFileID: 1}},
		{name: "неизвестный markdown", in: model.CreateAnnouncementInput{Title: "t", MarkdownFileID: 999}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.Create(tc.in); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Create: ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}
}

func TestCreateGetList(t *testing.T) {
	svc, mrepo := newEnv(t)
	mdID := seedMarkdown(t, mrepo)

	created, err := svc.Create(model.CreateAnnouncementInput{Title: "объявление", Description: "d", MarkdownFileID: mdID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID < 1 {
		t.Fatalf("ID = %d, ожидается положительный", created.ID)
	}

	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Title != "объявление" || got.Description != "d" || got.MarkdownFileID != mdID {
		t.Fatalf("GetByID = %+v, ожидается совпадение с входом", got)
	}

	list, err := svc.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("List = %+v, ожидается [%d]", list, created.ID)
	}
}

func TestUpdate(t *testing.T) {
	svc, mrepo := newEnv(t)
	mdID := seedMarkdown(t, mrepo)

	created, err := svc.Create(model.CreateAnnouncementInput{Title: "старое", MarkdownFileID: mdID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	t.Run("нет полей", func(t *testing.T) {
		if _, err := svc.Update(created.ID, model.UpdateAnnouncementInput{}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("неизвестный markdown", func(t *testing.T) {
		if _, err := svc.Update(created.ID, model.UpdateAnnouncementInput{MarkdownFileID: ptr(int64(999))}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("успешное обновление", func(t *testing.T) {
		updated, err := svc.Update(created.ID, model.UpdateAnnouncementInput{Title: ptr("новое"), Description: ptr("d2")})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if updated.Title != "новое" || updated.Description != "d2" {
			t.Fatalf("Update = %+v, ожидается Title=новое Description=d2", updated)
		}
	})

	t.Run("не найдено", func(t *testing.T) {
		if _, err := svc.Update(999, model.UpdateAnnouncementInput{Title: ptr("x")}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("ожидалась ErrNotFound, получено %v", err)
		}
	})

	t.Run("не найдено при отсутствующем markdown", func(t *testing.T) {
		if _, err := svc.Update(999, model.UpdateAnnouncementInput{MarkdownFileID: ptr(int64(999))}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("ожидалась ErrNotFound, получено %v", err)
		}
	})
}

func TestGetByIDNotFound(t *testing.T) {
	svc, _ := newEnv(t)

	if _, err := svc.GetByID(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ожидалась ErrNotFound, получено %v", err)
	}
}

func TestDelete(t *testing.T) {
	svc, mrepo, db, dir := newEnvWithDB(t)
	mdID := seedMarkdown(t, mrepo)

	created, err := svc.Create(model.CreateAnnouncementInput{Title: "t", MarkdownFileID: mdID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := svc.Delete(created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.GetByID(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("после Delete GetByID: ожидалась ErrNotFound, получено %v", err)
	}
	var markdownCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", mdID).Scan(&markdownCount); err != nil {
		t.Fatalf("посчитать markdown_files: %v", err)
	}
	if markdownCount != 0 {
		t.Fatalf("активных строк markdown_files = %d, ожидается 0", markdownCount)
	}
	if entries := dirEntries(t, dir); len(entries) != 1 {
		t.Fatalf("файл должен остаться после Delete: %v", entries)
	}
	if err := svc.Delete(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Delete отсутствующего: ожидалась ErrNotFound, получено %v", err)
	}
}

func TestCreateAtomicReferenceValidation(t *testing.T) {
	svc, mrepo, db, _ := newEnvWithDB(t)

	for i := 0; i < 80; i++ {
		content := fmt.Sprintf("markdown-create-%d", i)
		mdID := seedMarkdownWithContent(t, mrepo, content)

		var (
			wg        sync.WaitGroup
			createErr error
			created   bool
			deleteErr error
		)
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, err := svc.Create(model.CreateAnnouncementInput{
				Title:          fmt.Sprintf("title-%d", i),
				MarkdownFileID: mdID,
			})
			createErr = err
			created = err == nil
		}()
		go func() {
			defer wg.Done()
			_, deleteErr = db.Exec(
				"UPDATE markdown_files SET deleted = 1 WHERE id = ? AND deleted = 0 AND NOT EXISTS (SELECT 1 FROM announcements WHERE markdown_file_id = ? AND deleted = 0)",
				mdID, mdID,
			)
		}()
		wg.Wait()

		if deleteErr != nil {
			t.Fatalf("итерация %d: DELETE: %v", i, deleteErr)
		}
		var markdownExists, announcementExists bool
		if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM markdown_files WHERE id = ? AND deleted = 0)", mdID).Scan(&markdownExists); err != nil {
			t.Fatalf("итерация %d: проверить markdown: %v", i, err)
		}
		if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM announcements WHERE markdown_file_id = ? AND deleted = 0)", mdID).Scan(&announcementExists); err != nil {
			t.Fatalf("итерация %d: проверить объявление: %v", i, err)
		}
		if created && (!markdownExists || !announcementExists) {
			t.Fatalf("итерация %d: Create успешен, но markdown=%v announcement=%v", i, markdownExists, announcementExists)
		}
		if !created {
			if createErr == nil {
				t.Fatalf("итерация %d: Create не создал объявление без ошибки", i)
			}
			if !errors.Is(createErr, ErrInvalidInput) {
				t.Fatalf("итерация %d: неожиданная ошибка Create: %v", i, createErr)
			}
			if announcementExists {
				t.Fatalf("итерация %d: объявление создано при ошибке Create", i)
			}
		}
		if announcementExists && !markdownExists {
			t.Fatalf("итерация %d: объявление ссылается на удалённый markdown", i)
		}
	}
}

func TestUpdateAtomicReferenceValidation(t *testing.T) {
	svc, mrepo, db, _ := newEnvWithDB(t)

	for i := 0; i < 80; i++ {
		firstContent := fmt.Sprintf("markdown-old-%d", i)
		secondContent := fmt.Sprintf("markdown-new-%d", i)
		firstID := seedMarkdownWithContent(t, mrepo, firstContent)
		secondID := seedMarkdownWithContent(t, mrepo, secondContent)

		created, err := svc.Create(model.CreateAnnouncementInput{Title: "t", MarkdownFileID: firstID})
		if err != nil {
			t.Fatalf("итерация %d: Create: %v", i, err)
		}

		var (
			wg        sync.WaitGroup
			updateErr error
			updated   model.Announcement
			deleteErr error
		)
		wg.Add(2)
		go func() {
			defer wg.Done()
			updated, updateErr = svc.Update(created.ID, model.UpdateAnnouncementInput{MarkdownFileID: ptr(secondID)})
		}()
		go func() {
			defer wg.Done()
			_, deleteErr = db.Exec(
				"UPDATE markdown_files SET deleted = 1 WHERE id = ? AND deleted = 0 AND NOT EXISTS (SELECT 1 FROM announcements WHERE markdown_file_id = ? AND deleted = 0)",
				secondID, secondID,
			)
		}()
		wg.Wait()

		if deleteErr != nil {
			t.Fatalf("итерация %d: DELETE: %v", i, deleteErr)
		}
		var secondExists bool
		if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM markdown_files WHERE id = ? AND deleted = 0)", secondID).Scan(&secondExists); err != nil {
			t.Fatalf("итерация %d: проверить markdown: %v", i, err)
		}
		row, err := svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("итерация %d: GetByID: %v", i, err)
		}
		if updateErr == nil {
			if updated.MarkdownFileID != secondID || row.MarkdownFileID != secondID {
				t.Fatalf("итерация %d: ссылка не обновилась: ответ=%d строка=%d", i, updated.MarkdownFileID, row.MarkdownFileID)
			}
			if !secondExists {
				t.Fatalf("итерация %d: объявление ссылается на удалённый markdown", i)
			}
			continue
		}
		if !errors.Is(updateErr, ErrInvalidInput) {
			t.Fatalf("итерация %d: неожиданная ошибка Update: %v", i, updateErr)
		}
		if row.MarkdownFileID != firstID {
			t.Fatalf("итерация %d: при ошибке ссылка изменилась на %d", i, row.MarkdownFileID)
		}
		if secondExists {
			t.Fatalf("итерация %d: markdown не удалён при ошибке Update", i)
		}
	}
}

func TestCreateWithMarkdownContent(t *testing.T) {
	svc, mrepo, db, dir := newEnvWithDB(t)
	content := "# объявление\n\nтекст"
	created, err := svc.CreateWithMarkdownContent("Заголовок", "Описание", content)
	if err != nil {
		t.Fatalf("CreateWithMarkdownContent: %v", err)
	}
	if created.ID <= 0 || created.MarkdownFileID <= 0 {
		t.Fatalf("получено %+v", created)
	}
	if created.Title != "Заголовок" || created.Description != "Описание" {
		t.Fatalf("поля объявления = %+v", created)
	}
	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got != created {
		t.Fatalf("GetByID = %+v, ожидается %+v", got, created)
	}
	markdown, err := mrepo.GetByID(created.MarkdownFileID)
	if err != nil {
		t.Fatalf("GetByID markdown: %v", err)
	}
	if markdown.Content != content || markdown.FileHash != sha256Hex(content) {
		t.Fatalf("markdown = %+v", *markdown)
	}
	data, err := os.ReadFile(filepath.Join(dir, sha256Hex(content)+".md"))
	if err != nil {
		t.Fatalf("прочитать markdown-файл: %v", err)
	}
	if string(data) != content {
		t.Fatalf("содержимое markdown-файла = %q", string(data))
	}
	var announcements, markdownFiles int
	if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
		t.Fatalf("посчитать объявления: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
		t.Fatalf("посчитать markdown-строки: %v", err)
	}
	if announcements != 1 || markdownFiles != 1 {
		t.Fatalf("announcements=%d markdown_files=%d, ожидается 1 и 1", announcements, markdownFiles)
	}

	empty, err := svc.CreateWithMarkdownContent("Пустое", "", "")
	if err != nil {
		t.Fatalf("CreateWithMarkdownContent с пустым содержимым: %v", err)
	}
	emptyMarkdown, err := mrepo.GetByID(empty.MarkdownFileID)
	if err != nil {
		t.Fatalf("GetByID пустого markdown: %v", err)
	}
	if emptyMarkdown.Content != "" || emptyMarkdown.FileHash != sha256Hex("") {
		t.Fatalf("пустой markdown = %+v", *emptyMarkdown)
	}
}

func TestCreateWithMarkdownContentFailureCleansUp(t *testing.T) {
	t.Run("ошибка вставки объявления", func(t *testing.T) {
		svc, _, db, dir := newEnvWithDB(t)
		content := "содержимое"
		filePath := filepath.Join(dir, sha256Hex(content)+".md")
		resetAnnouncementFileProbes()
		installProbeAbortTrigger(t, db, "fail_announcement_insert", "announcements", filePath, "cleanup trigger announcement")

		_, err := svc.CreateWithMarkdownContent("Заголовок", "Описание", content)
		if err == nil {
			t.Fatal("CreateWithMarkdownContent не вернул ошибку")
		}
		if !strings.Contains(err.Error(), "insert announcement") || !strings.Contains(err.Error(), "cleanup trigger announcement") {
			t.Fatalf("неожиданная ошибка CreateWithMarkdownContent: %v", err)
		}
		probes := snapshotAnnouncementFileProbes()
		if len(probes) == 0 || probes[0].path != filePath || !probes[0].exists {
			t.Fatalf("пробник не подтвердил создание markdown-файла до INSERT объявления: %+v", probes)
		}
		var announcements, markdownFiles int
		if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
			t.Fatalf("посчитать объявления: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
			t.Fatalf("посчитать markdown-строки: %v", err)
		}
		if announcements != 0 || markdownFiles != 0 {
			t.Fatalf("announcements=%d markdown_files=%d, ожидается 0 и 0", announcements, markdownFiles)
		}
		if entries := dirEntries(t, dir); len(entries) != 0 {
			t.Fatalf("остались файлы: %v", entries)
		}
	})

	t.Run("ошибка вставки markdown", func(t *testing.T) {
		svc, _, db, dir := newEnvWithDB(t)
		content := "содержимое"
		filePath := filepath.Join(dir, sha256Hex(content)+".md")
		resetAnnouncementFileProbes()
		installProbeAbortTrigger(t, db, "fail_markdown_insert", "markdown_files", filePath, "cleanup trigger markdown")

		_, err := svc.CreateWithMarkdownContent("Заголовок", "Описание", content)
		if err == nil {
			t.Fatal("CreateWithMarkdownContent не вернул ошибку")
		}
		if !strings.Contains(err.Error(), "insert markdown file") || !strings.Contains(err.Error(), "cleanup trigger markdown") {
			t.Fatalf("неожиданная ошибка CreateWithMarkdownContent: %v", err)
		}
		probes := snapshotAnnouncementFileProbes()
		if len(probes) == 0 || probes[0].path != filePath || !probes[0].exists {
			t.Fatalf("пробник не подтвердил создание markdown-файла до INSERT строки markdown: %+v", probes)
		}
		var announcements, markdownFiles int
		if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
			t.Fatalf("посчитать объявления: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
			t.Fatalf("посчитать markdown-строки: %v", err)
		}
		if announcements != 0 || markdownFiles != 0 {
			t.Fatalf("announcements=%d markdown_files=%d, ожидается 0 и 0", announcements, markdownFiles)
		}
		if entries := dirEntries(t, dir); len(entries) != 0 {
			t.Fatalf("остались файлы: %v", entries)
		}
	})
}

func TestCreateAndUpdateReturnCommittedSnapshot(t *testing.T) {
	svc, mrepo := newEnv(t)
	mdID := seedMarkdown(t, mrepo)

	created, err := svc.Create(model.CreateAnnouncementInput{
		Title:          "Исходный",
		Description:    "Описание",
		MarkdownFileID: mdID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID после Create: %v", err)
	}
	if got != created {
		t.Fatalf("ответ Create = %+v, строка = %+v", created, got)
	}

	updated, err := svc.Update(created.ID, model.UpdateAnnouncementInput{
		Title:       ptr("Новый"),
		Description: ptr("Новое описание"),
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Title != "Новый" || updated.Description != "Новое описание" || updated.MarkdownFileID != mdID {
		t.Fatalf("ответ Update = %+v", updated)
	}
	got, err = svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID после Update: %v", err)
	}
	if got != updated {
		t.Fatalf("ответ Update = %+v, строка = %+v", updated, got)
	}

	partial, err := svc.Update(created.ID, model.UpdateAnnouncementInput{Title: ptr("Только заголовок")})
	if err != nil {
		t.Fatalf("частичный Update: %v", err)
	}
	if partial.Title != "Только заголовок" || partial.Description != "Новое описание" || partial.MarkdownFileID != mdID {
		t.Fatalf("частичный ответ Update = %+v", partial)
	}
}

func TestConcurrentAnnouncementWrites(t *testing.T) {
	svc, _, db, _ := newEnvWithDB(t)

	const workers = 10
	errCh := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			created, err := svc.CreateWithMarkdownContent(
				fmt.Sprintf("заголовок-%d", index),
				"описание",
				strings.Repeat(fmt.Sprintf("содержимое-%d ", index), 100),
			)
			if err != nil {
				errCh <- fmt.Errorf("CreateWithMarkdownContent %d: %w", index, err)
				return
			}
			updated, err := svc.Update(created.ID, model.UpdateAnnouncementInput{
				Title: ptr(fmt.Sprintf("обновлено-%d", index)),
			})
			if err != nil {
				errCh <- fmt.Errorf("Update %d: %w", index, err)
				return
			}
			if updated.ID != created.ID {
				errCh <- fmt.Errorf("Update %d: id=%d, ожидается %d", index, updated.ID, created.ID)
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("%v", err)
	}

	var announcements, markdownFiles int
	if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
		t.Fatalf("посчитать объявления: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
		t.Fatalf("посчитать markdown-строки: %v", err)
	}
	if announcements != workers || markdownFiles != workers {
		t.Fatalf("announcements=%d markdown_files=%d, ожидается %d и %d", announcements, markdownFiles, workers, workers)
	}
}

func callCreateWithMarkdownContentRecover(svc *AnnouncementService, title, description, content string) (ann model.Announcement, err error, recovered any) {
	defer func() {
		recovered = recover()
	}()
	ann, err = svc.CreateWithMarkdownContent(title, description, content)
	return ann, err, recovered
}

func TestCreateWithMarkdownContentPanicCleansUp(t *testing.T) {
	t.Run("panic вставки markdown", func(t *testing.T) {
		svc, _, db, dir := newEnvWithDB(t)
		content := "содержимое panic markdown"
		filePath := filepath.Join(dir, sha256Hex(content)+".md")
		resetAnnouncementPanicProbes()
		installAnnouncementPanicTrigger(t, db, "panic_markdown_insert", "BEFORE INSERT ON markdown_files", filePath)

		_, opErr, recovered := callCreateWithMarkdownContentRecover(svc, "Заголовок", "Описание", content)
		if recovered != "announcement test panic" {
			t.Fatalf("recovered = %v, opErr = %v, ожидается panic", recovered, opErr)
		}
		calls := snapshotAnnouncementPanicProbes()
		if len(calls) == 0 || calls[0].path != filePath || !calls[0].exists {
			t.Fatalf("пробник не подтвердил создание файла до panic markdown: %+v", calls)
		}
		var announcements, markdownFiles int
		if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
			t.Fatalf("посчитать объявления: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
			t.Fatalf("посчитать markdown-строки: %v", err)
		}
		if announcements != 0 || markdownFiles != 0 {
			t.Fatalf("announcements=%d markdown_files=%d, ожидается 0 и 0", announcements, markdownFiles)
		}
		if entries := dirEntries(t, dir); len(entries) != 0 {
			t.Fatalf("остались файлы: %v", entries)
		}
		if _, err := db.Exec("DROP TRIGGER panic_markdown_insert"); err != nil {
			t.Fatalf("удалить trigger: %v", err)
		}
		if _, err := svc.CreateWithMarkdownContent("После", "panic", "после panic"); err != nil {
			t.Fatalf("CreateWithMarkdownContent после panic: %v", err)
		}
	})

	t.Run("panic вставки объявления", func(t *testing.T) {
		svc, _, db, dir := newEnvWithDB(t)
		content := "содержимое panic объявления"
		filePath := filepath.Join(dir, sha256Hex(content)+".md")
		resetAnnouncementPanicProbes()
		installAnnouncementPanicTrigger(t, db, "panic_announcement_insert", "BEFORE INSERT ON announcements", filePath)

		_, opErr, recovered := callCreateWithMarkdownContentRecover(svc, "Заголовок", "Описание", content)
		if recovered != "announcement test panic" {
			t.Fatalf("recovered = %v, opErr = %v, ожидается panic", recovered, opErr)
		}
		calls := snapshotAnnouncementPanicProbes()
		if len(calls) == 0 || calls[0].path != filePath || !calls[0].exists {
			t.Fatalf("пробник не подтвердил создание файла до panic объявления: %+v", calls)
		}
		var announcements, markdownFiles int
		if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
			t.Fatalf("посчитать объявления: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
			t.Fatalf("посчитать markdown-строки: %v", err)
		}
		if announcements != 0 || markdownFiles != 0 {
			t.Fatalf("announcements=%d markdown_files=%d, ожидается 0 и 0", announcements, markdownFiles)
		}
		if entries := dirEntries(t, dir); len(entries) != 0 {
			t.Fatalf("остались файлы: %v", entries)
		}
		if _, err := db.Exec("DROP TRIGGER panic_announcement_insert"); err != nil {
			t.Fatalf("удалить trigger: %v", err)
		}
		if _, err := svc.CreateWithMarkdownContent("После", "panic", "после panic"); err != nil {
			t.Fatalf("CreateWithMarkdownContent после panic: %v", err)
		}
	})

	t.Run("panic сохраняет общий файл", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		content := "общий файл при panic"
		hash := sha256Hex(content)
		filePath := filepath.Join(dir, hash+".md")
		originalID, err := mrepo.Create(hash, content)
		if err != nil {
			t.Fatalf("создать исходный markdown: %v", err)
		}
		resetAnnouncementPanicProbes()
		installAnnouncementPanicTrigger(t, db, "panic_markdown_insert", "BEFORE INSERT ON markdown_files", filePath)

		_, opErr, recovered := callCreateWithMarkdownContentRecover(svc, "Заголовок", "Описание", content)
		if recovered != "announcement test panic" {
			t.Fatalf("recovered = %v, opErr = %v, ожидается panic", recovered, opErr)
		}
		calls := snapshotAnnouncementPanicProbes()
		if len(calls) == 0 || calls[0].path != filePath || !calls[0].exists {
			t.Fatalf("пробник не подтвердил наличие общего файла до panic: %+v", calls)
		}
		data, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("общий файл удалён после panic: %v", err)
		}
		if string(data) != content {
			t.Fatalf("общий файл изменён: %q", string(data))
		}
		got, err := mrepo.GetByID(originalID)
		if err != nil {
			t.Fatalf("GetByID исходного markdown: %v", err)
		}
		if got.FileHash != hash || got.Content != content {
			t.Fatalf("исходный markdown повреждён: %+v", *got)
		}
		var announcements, markdownFiles int
		if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
			t.Fatalf("посчитать объявления: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
			t.Fatalf("посчитать markdown-строки: %v", err)
		}
		if announcements != 0 || markdownFiles != 1 {
			t.Fatalf("announcements=%d markdown_files=%d, ожидается 0 и 1", announcements, markdownFiles)
		}
		if entries := dirEntries(t, dir); len(entries) != 1 || entries[0] != hash+".md" {
			t.Fatalf("неожиданные файлы: %v", entries)
		}
	})
}

func setupDeferredAnnouncementCommitFailure(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("включить foreign_keys: %v", err)
	}
	statements := []string{
		"CREATE TABLE cleanup_parent (id INTEGER PRIMARY KEY)",
		"CREATE TABLE cleanup_child (id INTEGER PRIMARY KEY, parent_id INTEGER NOT NULL REFERENCES cleanup_parent(id) DEFERRABLE INITIALLY DEFERRED)",
		"CREATE TRIGGER fail_commit_after_announcement_insert AFTER INSERT ON announcements BEGIN INSERT INTO cleanup_child (parent_id) VALUES (999); END",
	}
	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("подготовить commit-ошибку CreateWithMarkdownContent: %v", err)
		}
	}
}

func TestCreateWithMarkdownContentCommitFailureCleansUp(t *testing.T) {
	t.Run("новый файл удаляется", func(t *testing.T) {
		svc, _, db, dir := newEnvWithDB(t)
		content := "содержимое commit failure"
		setupDeferredAnnouncementCommitFailure(t, db)

		if _, err := svc.CreateWithMarkdownContent("Заголовок", "Описание", content); err == nil {
			t.Fatal("CreateWithMarkdownContent не вернул ошибку commit")
		} else if !strings.Contains(err.Error(), "commit announcements transaction") {
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		var announcements, markdownFiles int
		if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
			t.Fatalf("посчитать объявления: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
			t.Fatalf("посчитать markdown-строки: %v", err)
		}
		if announcements != 0 || markdownFiles != 0 {
			t.Fatalf("announcements=%d markdown_files=%d, ожидается 0 и 0", announcements, markdownFiles)
		}
		if entries := dirEntries(t, dir); len(entries) != 0 {
			t.Fatalf("остались файлы: %v", entries)
		}
	})

	t.Run("общий файл сохраняется", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		content := "общий файл при commit failure"
		hash := sha256Hex(content)
		originalID, err := mrepo.Create(hash, content)
		if err != nil {
			t.Fatalf("создать исходный markdown: %v", err)
		}
		setupDeferredAnnouncementCommitFailure(t, db)

		if _, err := svc.CreateWithMarkdownContent("Заголовок", "Описание", content); err == nil {
			t.Fatal("CreateWithMarkdownContent не вернул ошибку commit")
		} else if !strings.Contains(err.Error(), "commit announcements transaction") {
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		data, err := os.ReadFile(filepath.Join(dir, hash+".md"))
		if err != nil {
			t.Fatalf("общий файл удалён: %v", err)
		}
		if string(data) != content {
			t.Fatalf("общий файл изменён: %q", string(data))
		}
		got, err := mrepo.GetByID(originalID)
		if err != nil {
			t.Fatalf("GetByID исходного markdown: %v", err)
		}
		if got.FileHash != hash || got.Content != content {
			t.Fatalf("исходный markdown повреждён: %+v", *got)
		}
		var announcements, markdownFiles int
		if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
			t.Fatalf("посчитать объявления: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
			t.Fatalf("посчитать markdown-строки: %v", err)
		}
		if announcements != 0 || markdownFiles != 1 {
			t.Fatalf("announcements=%d markdown_files=%d, ожидается 0 и 1", announcements, markdownFiles)
		}
		if entries := dirEntries(t, dir); len(entries) != 1 || entries[0] != hash+".md" {
			t.Fatalf("неожиданные файлы: %v", entries)
		}
	})
}
