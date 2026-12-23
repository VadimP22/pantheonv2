package markdown_files

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"backend/dto"
)

func assertMarkdownError(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantMessage string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, wantStatus, rec.Body.String())
	}
	body := decode[map[string]string](t, rec)
	if len(body) != 1 || body["error"] != wantMessage {
		t.Fatalf("тело = %v, ожидается error=%q", body, wantMessage)
	}
}

func countMarkdownRows(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&n); err != nil {
		t.Fatalf("посчитать markdown_files: %v", err)
	}
	return n
}

func markdownDirNames(t *testing.T, dir string) []string {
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

func TestMarkdownErrors(t *testing.T) {
	t.Run("битый json create", func(t *testing.T) {
		mux := newTestMux(t)
		rec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{`)
		assertMarkdownError(t, rec, http.StatusBadRequest, "некорректный запрос")
	})

	t.Run("некорректный id get", func(t *testing.T) {
		mux := newTestMux(t)
		rec := do(t, mux, http.MethodGet, "/api/markdownfiles/abc", "")
		assertMarkdownError(t, rec, http.StatusBadRequest, "некорректный идентификатор")
	})

	t.Run("не найден get", func(t *testing.T) {
		mux := newTestMux(t)
		rec := do(t, mux, http.MethodGet, "/api/markdownfiles/999", "")
		assertMarkdownError(t, rec, http.StatusNotFound, "markdown-файл не найден")
	})

	t.Run("некорректный id update", func(t *testing.T) {
		mux := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/markdownfiles/abc", `{"content":"x"}`)
		assertMarkdownError(t, rec, http.StatusBadRequest, "некорректный идентификатор")
	})

	t.Run("битый json update", func(t *testing.T) {
		mux := newTestMux(t)
		created := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"x"}`)
		id := decode[dto.MarkdownFileDTO](t, created).ID
		rec := do(t, mux, http.MethodPut, "/api/markdownfiles/"+itoa(id), `{`)
		assertMarkdownError(t, rec, http.StatusBadRequest, "некорректный запрос")
	})

	t.Run("не найден update", func(t *testing.T) {
		mux := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/markdownfiles/999", `{"content":"x"}`)
		assertMarkdownError(t, rec, http.StatusNotFound, "markdown-файл не найден")
	})
}

func TestMarkdownInternalErrorMasked(t *testing.T) {
	mux, db, dir := newTestMuxWithEnv(t)
	if _, err := db.Exec("CREATE TRIGGER fail_secret BEFORE INSERT ON markdown_files BEGIN SELECT RAISE(ABORT, 'secret sql detail'); END"); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}
	rec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"текст"}`)
	assertMarkdownError(t, rec, http.StatusInternalServerError, "internal error")
	if strings.Contains(rec.Body.String(), "secret") || strings.Contains(rec.Body.String(), "markdown_files:") {
		t.Fatalf("утечка внутренней ошибки: %s", rec.Body.String())
	}
	if countMarkdownRows(t, db) != 0 {
		t.Fatal("строки созданы при ошибке")
	}
	if names := markdownDirNames(t, dir); len(names) != 0 {
		t.Fatalf("остались файлы: %v", names)
	}
}
