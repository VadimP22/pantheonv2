package markdown_files

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"backend/dto"
)

func TestSoftDeleteMarkdownFileController(t *testing.T) {
	mux, db, dir := newTestMuxWithEnv(t)
	createRec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"файл"}`)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /api/markdownfiles = %d", createRec.Code)
	}
	created := decode[dto.MarkdownFileDTO](t, createRec)
	if _, err := db.Exec("UPDATE markdown_files SET deleted = 1 WHERE id = ?", created.ID); err != nil {
		t.Fatalf("мягко удалить markdown: %v", err)
	}
	if rec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(created.ID), ""); rec.Code != http.StatusNotFound {
		t.Fatalf("GET удалённого markdown = %d, ожидается 404", rec.Code)
	}
	if rec := do(t, mux, http.MethodPut, "/api/markdownfiles/"+itoa(created.ID), `{"content":"новый"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("PUT удалённого markdown = %d, ожидается 404", rec.Code)
	}
	if _, err := os.Stat(filepath.Join(dir, hashHex("файл")+".md")); err != nil {
		t.Fatalf("файл удалён: %v", err)
	}
}
