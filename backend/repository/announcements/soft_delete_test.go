package announcements

import (
	"database/sql"
	"errors"
	"testing"

	model "backend/model/announcements"
)

func TestSoftDeleteAnnouncementRepository(t *testing.T) {
	r, db := newRepo(t)
	markdownID := seedMarkdownFile(t, db, "markdown")
	id, err := r.Create(model.CreateAnnouncementInput{Title: "Объявление", MarkdownFileID: markdownID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	ok, err := r.Delete(id)
	if err != nil || !ok {
		t.Fatalf("Delete: ok=%v err=%v", ok, err)
	}
	if _, err := r.GetByID(id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetByID удалённого объявления: %v, ожидается sql.ErrNoRows", err)
	}
	if items, err := r.List(); err != nil || len(items) != 0 {
		t.Fatalf("List = %+v (err=%v), ожидается пусто", items, err)
	}
	if ok, err := r.Delete(id); err != nil || ok {
		t.Fatalf("повторный Delete: ok=%v err=%v, ожидается false nil", ok, err)
	}

	var announcementDeleted, markdownActive, markdownDeleted int
	if err := db.QueryRow("SELECT deleted FROM announcements WHERE id = ?", id).Scan(&announcementDeleted); err != nil {
		t.Fatalf("прочитать объявление: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", markdownID).Scan(&markdownActive); err != nil {
		t.Fatalf("посчитать активные markdown: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 1", markdownID).Scan(&markdownDeleted); err != nil {
		t.Fatalf("посчитать удалённые markdown: %v", err)
	}
	if announcementDeleted != 1 || markdownActive != 0 || markdownDeleted != 1 {
		t.Fatalf("announcementDeleted=%d markdownActive=%d markdownDeleted=%d", announcementDeleted, markdownActive, markdownDeleted)
	}
}

func TestSoftDeleteAnnouncementUpdateAndSharedReference(t *testing.T) {
	r, db := newRepo(t)
	firstMarkdown := seedMarkdownFile(t, db, "first")
	secondMarkdown := seedMarkdownFile(t, db, "second")
	id, err := r.Create(model.CreateAnnouncementInput{Title: "t", MarkdownFileID: firstMarkdown})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if ok, err := r.Update(id, model.UpdateAnnouncementInput{MarkdownFileID: ptr(secondMarkdown)}); err != nil || !ok {
		t.Fatalf("Update: ok=%v err=%v", ok, err)
	}
	var active, deleted int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", firstMarkdown).Scan(&active); err != nil {
		t.Fatalf("посчитать активные старые markdown: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 1", firstMarkdown).Scan(&deleted); err != nil {
		t.Fatalf("посчитать удалённые старые markdown: %v", err)
	}
	if active != 0 || deleted != 1 {
		t.Fatalf("старый markdown: active=%d deleted=%d, ожидается 0/1", active, deleted)
	}

	shared := seedMarkdownFile(t, db, "shared")
	firstID, err := r.Create(model.CreateAnnouncementInput{Title: "a", MarkdownFileID: shared})
	if err != nil {
		t.Fatalf("Create first: %v", err)
	}
	secondID, err := r.Create(model.CreateAnnouncementInput{Title: "b", MarkdownFileID: shared})
	if err != nil {
		t.Fatalf("Create second: %v", err)
	}
	if ok, err := r.Delete(firstID); err != nil || !ok {
		t.Fatalf("Delete first: ok=%v err=%v", ok, err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", shared).Scan(&active); err != nil {
		t.Fatalf("посчитать shared active: %v", err)
	}
	if active != 1 {
		t.Fatalf("shared active после первой ссылки = %d, ожидается 1", active)
	}
	if ok, err := r.Delete(secondID); err != nil || !ok {
		t.Fatalf("Delete second: ok=%v err=%v", ok, err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ? AND deleted = 0", shared).Scan(&active); err != nil {
		t.Fatalf("посчитать shared active после второй ссылки: %v", err)
	}
	if active != 0 {
		t.Fatalf("shared active после второй ссылки = %d, ожидается 0", active)
	}
}
