package announcements

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	model "backend/model/announcements"
)

func requireAnnouncementGenericError(t *testing.T, err error, fragments ...string) {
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

func TestCreateWithMarkdownContentTitleValidation(t *testing.T) {
	tests := []struct {
		name  string
		title string
	}{
		{name: "пустой заголовок", title: ""},
		{name: "заголовок из пробелов", title: "   "},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, _, db, dir := newEnvWithDB(t)

			got, err := svc.CreateWithMarkdownContent(tc.title, "Описание", "содержимое")
			if got != (model.Announcement{}) {
				t.Fatalf("CreateWithMarkdownContent = %+v, ожидается нулевое значение", got)
			}
			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
			}
			if !strings.Contains(err.Error(), "title is required") {
				t.Fatalf("ошибка %q не содержит title is required", err.Error())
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
}

func TestUpdateTitleValidation(t *testing.T) {
	tests := []struct {
		name  string
		title string
	}{
		{name: "пустой заголовок", title: ""},
		{name: "заголовок из пробелов", title: "   "},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, mrepo, _, _ := newEnvWithDB(t)
			mdID := seedMarkdownWithContent(t, mrepo, "old")
			created, err := svc.Create(model.CreateAnnouncementInput{
				Title:          "исходный",
				Description:    "описание",
				MarkdownFileID: mdID,
			})
			if err != nil {
				t.Fatalf("Create: %v", err)
			}

			updated, err := svc.Update(created.ID, model.UpdateAnnouncementInput{
				Title:       ptr(tc.title),
				Description: ptr("новое описание"),
			})
			if updated != (model.Announcement{}) {
				t.Fatalf("Update = %+v, ожидается нулевое значение", updated)
			}
			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
			}
			if !strings.Contains(err.Error(), "title is required") {
				t.Fatalf("ошибка %q не содержит title is required", err.Error())
			}

			got, err := svc.GetByID(created.ID)
			if err != nil {
				t.Fatalf("GetByID: %v", err)
			}
			if got != created {
				t.Fatalf("строка изменилась: %+v, ожидается %+v", got, created)
			}
		})
	}
}

func TestListPropagatesRepositoryError(t *testing.T) {
	svc, _, db, _ := newEnvWithDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	items, err := svc.List()
	if items != nil {
		t.Fatalf("List = %+v, ожидается nil", items)
	}
	requireAnnouncementGenericError(t, err, "list announcements")
}

func TestListWithContentPropagatesRepositoryError(t *testing.T) {
	svc, _, db, _ := newEnvWithDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	items, err := svc.ListWithContent()
	if items != nil {
		t.Fatalf("ListWithContent = %+v, ожидается nil", items)
	}
	requireAnnouncementGenericError(t, err, "list announcements")
}

func TestListWithContentPropagatesContentsError(t *testing.T) {
	svc, mrepo, db, _ := newEnvWithDB(t)
	mdID := seedMarkdownWithContent(t, mrepo, "содержимое")
	if _, err := svc.Create(model.CreateAnnouncementInput{
		Title:          "объявление",
		MarkdownFileID: mdID,
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	statements := []string{
		"ALTER TABLE markdown_files RENAME TO markdown_files_source",
		"CREATE VIEW markdown_files AS SELECT id, file_hash FROM markdown_files_source",
		"DROP TABLE markdown_files_source",
	}
	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("подготовить представление markdown_files: %v", err)
		}
	}

	items, err := svc.ListWithContent()
	if items != nil {
		t.Fatalf("ListWithContent = %+v, ожидается nil", items)
	}
	requireAnnouncementGenericError(t, err, "list announcement contents", "markdown_files_source")
}

func TestGetByIDPropagatesRepositoryError(t *testing.T) {
	svc, _, db, _ := newEnvWithDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	got, err := svc.GetByID(42)
	if got != (model.Announcement{}) {
		t.Fatalf("GetByID = %+v, ожидается нулевое значение", got)
	}
	requireAnnouncementGenericError(t, err, "get announcement by id 42")
	if errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("ошибка не должна быть sql.ErrNoRows: %v", err)
	}
}

func TestCreatePropagatesRepositoryError(t *testing.T) {
	svc, mrepo, db, _ := newEnvWithDB(t)
	mdID := seedMarkdown(t, mrepo)
	if _, err := db.Exec(
		"CREATE TRIGGER fail_announcement_create BEFORE INSERT ON announcements BEGIN SELECT RAISE(ABORT, 'create announcement trigger'); END",
	); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}

	got, err := svc.Create(model.CreateAnnouncementInput{
		Title:          "новое",
		MarkdownFileID: mdID,
	})
	if got != (model.Announcement{}) {
		t.Fatalf("Create = %+v, ожидается нулевое значение", got)
	}
	requireAnnouncementGenericError(t, err, "create announcement", "create announcement trigger")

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
}

func TestUpdatePropagatesRepositoryError(t *testing.T) {
	svc, mrepo, db, _ := newEnvWithDB(t)
	mdID := seedMarkdown(t, mrepo)
	created, err := svc.Create(model.CreateAnnouncementInput{
		Title:          "исходное",
		Description:    "описание",
		MarkdownFileID: mdID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := db.Exec(
		"CREATE TRIGGER fail_announcement_update BEFORE UPDATE ON announcements BEGIN SELECT RAISE(ABORT, 'update announcement trigger'); END",
	); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}

	updated, err := svc.Update(created.ID, model.UpdateAnnouncementInput{Title: ptr("изменённое")})
	if updated != (model.Announcement{}) {
		t.Fatalf("Update = %+v, ожидается нулевое значение", updated)
	}
	requireAnnouncementGenericError(
		t,
		err,
		fmt.Sprintf("update announcement %d", created.ID),
		"update announcement trigger",
	)

	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got != created {
		t.Fatalf("строка изменилась: %+v, ожидается %+v", got, created)
	}
}

func TestDeletePropagatesRepositoryError(t *testing.T) {
	svc, mrepo, db, _ := newEnvWithDB(t)
	mdID := seedMarkdown(t, mrepo)
	created, err := svc.Create(model.CreateAnnouncementInput{
		Title:          "исходное",
		Description:    "описание",
		MarkdownFileID: mdID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := db.Exec(
		"CREATE TRIGGER fail_announcement_delete BEFORE UPDATE OF deleted ON announcements BEGIN SELECT RAISE(ABORT, 'delete announcement trigger'); END",
	); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}

	err = svc.Delete(created.ID)
	requireAnnouncementGenericError(
		t,
		err,
		fmt.Sprintf("delete announcement %d", created.ID),
		"delete announcement trigger",
	)

	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got != created {
		t.Fatalf("строка изменилась: %+v, ожидается %+v", got, created)
	}
}
