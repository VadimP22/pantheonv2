package announcements

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"backend/dto"
	markmodel "backend/model/markdown_files"
)

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func countRows(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM " + table + " WHERE deleted = 0").Scan(&n); err != nil {
		t.Fatalf("посчитать %s: %v", table, err)
	}
	return n
}

func countDeletedRows(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM " + table + " WHERE deleted = 1").Scan(&n); err != nil {
		t.Fatalf("посчитать удалённые %s: %v", table, err)
	}
	return n
}

func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("прочитать каталог: %v", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestAnnouncementsContentSizeLimit(t *testing.T) {
	t.Run("ровно максимум принимается", func(t *testing.T) {
		mux, db, dir := newTestMuxWithDir(t)
		content := strings.Repeat("a", markmodel.MaxContentBytes)
		body := `{"title":"Новость","content":"` + content + `"}`
		rec := do(t, mux, http.MethodPost, "/api/announcements", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusCreated, rec.Body.String())
		}
		if countRows(t, db, "announcements") != 1 || countRows(t, db, "markdown_files") != 1 {
			t.Fatal("ожидается одна строка объявления и markdown")
		}
		got := decode[dto.AnnouncementDTO](t, rec)
		path := filepath.Join(dir, sha256Hex(content)+".md")
		if got.MarkdownFileID == 0 {
			t.Fatal("MarkdownFileID = 0")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("прочитать файл: %v", err)
		}
		if len(data) != markmodel.MaxContentBytes {
			t.Fatalf("размер файла = %d, ожидается %d", len(data), markmodel.MaxContentBytes)
		}
	})

	t.Run("максимум плюс один отклоняется", func(t *testing.T) {
		mux, db, dir := newTestMuxWithDir(t)
		content := strings.Repeat("a", markmodel.MaxContentBytes+1)
		body := `{"title":"Новость","content":"` + content + `"}`
		rec := do(t, mux, http.MethodPost, "/api/announcements", body)
		assertAnnouncementError(t, rec, http.StatusBadRequest, "некорректные данные")
		if countRows(t, db, "announcements") != 0 || countRows(t, db, "markdown_files") != 0 {
			t.Fatal("строки созданы при превышении размера")
		}
		if names := dirNames(t, dir); len(names) != 0 {
			t.Fatalf("остались файлы: %v", names)
		}
	})
}

func TestAnnouncementsDeleteCleanup(t *testing.T) {
	mux, db, dir := newTestMuxWithDir(t)
	createRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Новость","content":"удаляемый"}`)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("статус создания = %d", createRec.Code)
	}
	created := decode[dto.AnnouncementDTO](t, createRec)
	filePath := filepath.Join(dir, sha256Hex("удаляемый")+".md")
	if _, err := os.Stat(filePath); err != nil {
		t.Fatalf("файл не создан: %v", err)
	}

	rec := do(t, mux, http.MethodDelete, "/api/announcements/"+itoa(created.ID), "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("статус удаления = %d", rec.Code)
	}
	if countRows(t, db, "announcements") != 0 || countRows(t, db, "markdown_files") != 0 {
		t.Fatal("активные строки остались после удаления")
	}
	if countDeletedRows(t, db, "announcements") != 1 || countDeletedRows(t, db, "markdown_files") != 1 {
		t.Fatal("строки не помечены удалёнными")
	}
	if _, err := os.Stat(filePath); err != nil {
		t.Fatalf("файл удалён: %v", err)
	}
	if names := dirNames(t, dir); len(names) != 1 {
		t.Fatalf("файл должен остаться: %v", names)
	}
}

func TestAnnouncementsDeleteSharedReferenceKeepsFile(t *testing.T) {
	mux, db, dir := newTestMuxWithDir(t)
	mdRec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"общий"}`)
	if mdRec.Code != http.StatusCreated {
		t.Fatalf("статус markdown = %d", mdRec.Code)
	}
	md := decode[dto.MarkdownFileDTO](t, mdRec)
	firstRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"первое","markdown_file_id":`+itoa(md.ID)+`}`)
	secondRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"второе","markdown_file_id":`+itoa(md.ID)+`}`)
	if firstRec.Code != http.StatusCreated || secondRec.Code != http.StatusCreated {
		t.Fatalf("статусы создания: %d %d", firstRec.Code, secondRec.Code)
	}
	first := decode[dto.AnnouncementDTO](t, firstRec)
	second := decode[dto.AnnouncementDTO](t, secondRec)
	filePath := filepath.Join(dir, sha256Hex("общий")+".md")

	if rec := do(t, mux, http.MethodDelete, "/api/announcements/"+itoa(first.ID), ""); rec.Code != http.StatusNoContent {
		t.Fatalf("статус удаления первого = %d", rec.Code)
	}
	if countRows(t, db, "markdown_files") != 1 {
		t.Fatal("markdown_files удалены при общей ссылке")
	}
	if _, err := os.Stat(filePath); err != nil {
		t.Fatalf("файл удалён при общей ссылке: %v", err)
	}

	if rec := do(t, mux, http.MethodDelete, "/api/announcements/"+itoa(second.ID), ""); rec.Code != http.StatusNoContent {
		t.Fatalf("статус удаления второго = %d", rec.Code)
	}
	if countRows(t, db, "markdown_files") != 0 {
		t.Fatal("активная строка markdown_files осталась после последней ссылки")
	}
	if countDeletedRows(t, db, "markdown_files") != 1 {
		t.Fatal("markdown_files не помечен удалённым после последней ссылки")
	}
	if _, err := os.Stat(filePath); err != nil {
		t.Fatalf("файл удалён после последней ссылки: %v", err)
	}
}

func TestAnnouncementsUpdateMarkdownCleanup(t *testing.T) {
	mux, db, dir := newTestMuxWithDir(t)
	firstRec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"первый"}`)
	secondRec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"второй"}`)
	if firstRec.Code != http.StatusCreated || secondRec.Code != http.StatusCreated {
		t.Fatalf("статус markdown: %d %d", firstRec.Code, secondRec.Code)
	}
	first := decode[dto.MarkdownFileDTO](t, firstRec)
	second := decode[dto.MarkdownFileDTO](t, secondRec)
	annRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"t","markdown_file_id":`+itoa(first.ID)+`}`)
	if annRec.Code != http.StatusCreated {
		t.Fatalf("статус объявления = %d", annRec.Code)
	}
	announcement := decode[dto.AnnouncementDTO](t, annRec)
	firstPath := filepath.Join(dir, sha256Hex("первый")+".md")
	secondPath := filepath.Join(dir, sha256Hex("второй")+".md")

	updateRec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(announcement.ID), `{"markdown_file_id":`+itoa(second.ID)+`}`)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("статус обновления = %d (body=%q)", updateRec.Code, updateRec.Body.String())
	}
	updated := decode[dto.AnnouncementDTO](t, updateRec)
	if updated.MarkdownFileID != second.ID {
		t.Fatalf("MarkdownFileID = %d, ожидается %d", updated.MarkdownFileID, second.ID)
	}
	if countRows(t, db, "markdown_files") != 1 {
		t.Fatal("активная строка markdown_files должна остаться одна")
	}
	if countDeletedRows(t, db, "markdown_files") != 1 {
		t.Fatal("старая строка markdown_files не помечена удалённой")
	}
	if _, err := os.Stat(firstPath); err != nil {
		t.Fatalf("старый файл удалён: %v", err)
	}
	if _, err := os.Stat(secondPath); err != nil {
		t.Fatalf("новый файл отсутствует: %v", err)
	}
	names := dirNames(t, dir)
	if len(names) != 2 {
		t.Fatalf("файлы в каталоге: %v", names)
	}
}
