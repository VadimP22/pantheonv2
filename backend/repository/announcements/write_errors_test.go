package announcements

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

	model "backend/model/announcements"
)

func seedAnnouncement(t *testing.T, r *AnnouncementRepository, db *sql.DB, title string) (int64, int64) {
	t.Helper()

	markdownID := seedMarkdownFile(t, db, "содержимое")
	id, err := r.Create(model.CreateAnnouncementInput{
		Title:          title,
		MarkdownFileID: markdownID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	return id, markdownID
}

func TestCreatePropagatesInsertError(t *testing.T) {
	r, db := newRepo(t)
	markdownID := seedMarkdownFile(t, db, "содержимое")
	if _, err := db.Exec("CREATE TRIGGER fail_announcement_insert BEFORE INSERT ON announcements BEGIN SELECT RAISE(ABORT, 'fail announcement insert'); END"); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}

	id, err := r.Create(model.CreateAnnouncementInput{
		Title:          "объявление",
		MarkdownFileID: markdownID,
	})
	if err == nil {
		t.Fatal("Create не вернул ошибку INSERT")
	}
	if id != 0 {
		t.Fatalf("id = %d, ожидается 0", id)
	}
	if !strings.Contains(err.Error(), "insert announcement") || !strings.Contains(err.Error(), "fail announcement insert") {
		t.Fatalf("неожиданная ошибка Create: %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&count); err != nil {
		t.Fatalf("посчитать объявления: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк в announcements = %d, ожидается 0", count)
	}
}

func TestUpdatePropagatesUpdateError(t *testing.T) {
	r, db := newRepo(t)
	id, markdownID := seedAnnouncement(t, r, db, "исходный заголовок")
	if _, err := db.Exec("CREATE TRIGGER fail_announcement_update BEFORE UPDATE ON announcements BEGIN SELECT RAISE(ABORT, 'fail announcement update'); END"); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}

	updated, err := r.Update(id, model.UpdateAnnouncementInput{Title: ptr("новый заголовок")})
	if err == nil {
		t.Fatal("Update не вернул ошибку UPDATE")
	}
	if updated {
		t.Fatal("Update вернул true при ошибке")
	}
	if !strings.Contains(err.Error(), fmt.Sprintf("update announcement %d", id)) || !strings.Contains(err.Error(), "fail announcement update") {
		t.Fatalf("неожиданная ошибка Update: %v", err)
	}
	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Title != "исходный заголовок" || got.MarkdownFileID != markdownID {
		t.Fatalf("объявление изменилось: %+v", *got)
	}
}

func TestDeletePropagatesDeleteError(t *testing.T) {
	r, db := newRepo(t)
	id, markdownID := seedAnnouncement(t, r, db, "заголовок")
	if _, err := db.Exec("CREATE TRIGGER fail_announcement_delete BEFORE UPDATE OF deleted ON announcements BEGIN SELECT RAISE(ABORT, 'fail announcement delete'); END"); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}

	deleted, err := r.Delete(id)
	if err == nil {
		t.Fatal("Delete не вернул ошибку DELETE")
	}
	if deleted {
		t.Fatal("Delete вернул true при ошибке")
	}
	if !strings.Contains(err.Error(), fmt.Sprintf("delete announcement %d", id)) || !strings.Contains(err.Error(), "fail announcement delete") {
		t.Fatalf("неожиданная ошибка Delete: %v", err)
	}
	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ID != id || got.MarkdownFileID != markdownID || got.Title != "заголовок" {
		t.Fatalf("объявление удалено или изменено: %+v", *got)
	}
}
