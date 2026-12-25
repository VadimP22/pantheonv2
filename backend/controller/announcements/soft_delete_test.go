package announcements

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"backend/dto"
)

func TestSoftDeleteAnnouncementController(t *testing.T) {
	mux, db, dir := newTestMuxWithDir(t)
	createRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Новость","content":"материал"}`)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /api/announcements = %d: %s", createRec.Code, createRec.Body.String())
	}
	created := decode[dto.AnnouncementDTO](t, createRec)
	filePath := filepath.Join(dir, sha256Hex("материал")+".md")

	if rec := do(t, mux, http.MethodDelete, "/api/announcements/"+itoa(created.ID), ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE = %d, ожидается 204", rec.Code)
	}
	if rec := do(t, mux, http.MethodDelete, "/api/announcements/"+itoa(created.ID), ""); rec.Code != http.StatusNotFound {
		t.Fatalf("повторный DELETE = %d, ожидается 404", rec.Code)
	}
	if rec := do(t, mux, http.MethodGet, "/api/announcements/"+itoa(created.ID), ""); rec.Code != http.StatusNotFound {
		t.Fatalf("GET удалённого объявления = %d, ожидается 404", rec.Code)
	}
	if rec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(created.ID), `{"title":"Новое"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("PUT удалённого объявления = %d, ожидается 404", rec.Code)
	}
	listRec := do(t, mux, http.MethodGet, "/api/announcements", "")
	if items := decode[[]dto.AnnouncementDTO](t, listRec); len(items) != 0 {
		t.Fatalf("список содержит удалённое объявление: %+v", items)
	}
	if rec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(created.MarkdownFileID), ""); rec.Code != http.StatusNotFound {
		t.Fatalf("GET удалённого markdown = %d, ожидается 404", rec.Code)
	}
	if countRows(t, db, "announcements") != 0 || countDeletedRows(t, db, "announcements") != 1 {
		t.Fatal("неверное состояние announcements")
	}
	if countRows(t, db, "markdown_files") != 0 || countDeletedRows(t, db, "markdown_files") != 1 {
		t.Fatal("неверное состояние markdown_files")
	}
	if _, err := os.Stat(filePath); err != nil {
		t.Fatalf("файл удалён: %v", err)
	}
	if rec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"x","markdown_file_id":`+itoa(created.MarkdownFileID)+`}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("POST с удалённым markdown = %d, ожидается 400", rec.Code)
	}
}
