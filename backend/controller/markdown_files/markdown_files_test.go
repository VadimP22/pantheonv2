package markdown_files

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"backend/dto"
	"backend/internal/testdb"
	repo "backend/repository/markdown_files"
	svc "backend/services/markdown_files"
)

func newTestMux(t *testing.T) *http.ServeMux {
	t.Helper()

	mux, _, _ := newTestMuxWithEnv(t)
	return mux
}

func newTestMuxWithEnv(t *testing.T) (*http.ServeMux, *sql.DB, string) {
	t.Helper()

	db := testdb.New(t)
	dir := t.TempDir()
	ctrl := New(svc.New(repo.New(db, dir)))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, db, dir
}

func hashHex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil {
		t.Fatalf("декодировать тело: %v (body=%q)", err, rec.Body.String())
	}
	return v
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func TestMarkdownCreate(t *testing.T) {
	t.Run("успешное создание", func(t *testing.T) {
		mux := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"# Заголовок"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		got := decode[dto.MarkdownFileDTO](t, rec)
		if got.ID == 0 || got.Content != "# Заголовок" {
			t.Fatalf("ответ = %+v, ожидается непустой id и совпадающий контент", got)
		}
	})

	t.Run("пустое содержимое", func(t *testing.T) {
		mux := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":""}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		got := decode[dto.MarkdownFileDTO](t, rec)
		if got.ID == 0 || got.Content != "" {
			t.Fatalf("ответ = %+v, ожидается непустой id и пустой контент", got)
		}
	})

	t.Run("битый json", func(t *testing.T) {
		mux := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestMarkdownGet(t *testing.T) {
	mux := newTestMux(t)

	created := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"тело"}`)
	id := decode[dto.MarkdownFileDTO](t, created).ID

	t.Run("найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(id), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.MarkdownFileDTO](t, rec)
		if got.Content != "тело" {
			t.Fatalf("content = %q, ожидается тело", got.Content)
		}
	})

	t.Run("не найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/markdownfiles/999", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/markdownfiles/abc", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestMarkdownUpdate(t *testing.T) {
	mux := newTestMux(t)

	created := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"старое"}`)
	id := decode[dto.MarkdownFileDTO](t, created).ID

	t.Run("успешно", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/markdownfiles/"+itoa(id), `{"content":"новое"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.MarkdownFileDTO](t, rec)
		if got.Content != "новое" {
			t.Fatalf("content = %q, ожидается новое", got.Content)
		}

		getRec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(id), "")
		if getRec.Code != http.StatusOK {
			t.Fatalf("статус GET = %d, ожидается %d", getRec.Code, http.StatusOK)
		}
		gotAfter := decode[dto.MarkdownFileDTO](t, getRec)
		if gotAfter.Content != "новое" {
			t.Fatalf("GET после update: content = %q, ожидается новое", gotAfter.Content)
		}
	})

	t.Run("пустое содержимое", func(t *testing.T) {
		mux := newTestMux(t)

		created := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"старое"}`)
		id := decode[dto.MarkdownFileDTO](t, created).ID

		rec := do(t, mux, http.MethodPut, "/api/markdownfiles/"+itoa(id), `{"content":""}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.MarkdownFileDTO](t, rec)
		if got.Content != "" {
			t.Fatalf("content = %q, ожидается пустая строка", got.Content)
		}

		getRec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(id), "")
		if getRec.Code != http.StatusOK {
			t.Fatalf("статус GET = %d, ожидается %d", getRec.Code, http.StatusOK)
		}
		gotAfter := decode[dto.MarkdownFileDTO](t, getRec)
		if gotAfter.Content != "" {
			t.Fatalf("GET после update: content = %q, ожидается пустая строка", gotAfter.Content)
		}
	})

	t.Run("не найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/markdownfiles/999", `{"content":"x"}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		mux := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/markdownfiles/abc", `{"content":"x"}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("битый json", func(t *testing.T) {
		mux := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/markdownfiles/1", `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestMarkdownGetRepairsLegacyRow(t *testing.T) {
	mux, db, dir := newTestMuxWithEnv(t)
	originalContent := "исходное"
	actualContent := "новое полное содержимое"
	originalHash := hashHex(originalContent)
	actualHash := hashHex(actualContent)

	created := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"`+originalContent+`"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("статус создания = %d, ожидается %d", created.Code, http.StatusCreated)
	}
	id := decode[dto.MarkdownFileDTO](t, created).ID
	if err := os.WriteFile(filepath.Join(dir, originalHash+".md"), []byte(actualContent), 0o644); err != nil {
		t.Fatalf("смоделировать legacy-порчу: %v", err)
	}

	t.Run("GET возвращает восстановленное содержимое", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(id), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusOK, rec.Body.String())
		}
		got := decode[dto.MarkdownFileDTO](t, rec)
		if got.ID != id || got.Content != actualContent {
			t.Fatalf("ответ = %+v, ожидается Content=%q", got, actualContent)
		}
	})

	t.Run("строка и файл восстановлены", func(t *testing.T) {
		var fileHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&fileHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if fileHash != actualHash {
			t.Fatalf("file_hash = %q, ожидается %q", fileHash, actualHash)
		}
		data, err := os.ReadFile(filepath.Join(dir, actualHash+".md"))
		if err != nil {
			t.Fatalf("прочитать восстановленный файл: %v", err)
		}
		if string(data) != actualContent {
			t.Fatalf("содержимое файла = %q, ожидается %q", string(data), actualContent)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("прочитать каталог: %v", err)
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".tmp-") {
				t.Fatalf("остался temp-файл: %q", entry.Name())
			}
		}
	})

	t.Run("повторный GET согласован", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(id), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.MarkdownFileDTO](t, rec)
		if got.Content != actualContent {
			t.Fatalf("content = %q, ожидается %q", got.Content, actualContent)
		}
	})
}

func TestMarkdownDatabaseErrors(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		target        string
		body          string
		checkEmptyDir bool
	}{
		{"создание", http.MethodPost, "/api/markdownfiles", `{"content":"x"}`, true},
		{"получение", http.MethodGet, "/api/markdownfiles/1", "", false},
		{"обновление", http.MethodPut, "/api/markdownfiles/1", `{"content":"x"}`, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, db, dir := newTestMuxWithEnv(t)
			if err := db.Close(); err != nil {
				t.Fatalf("закрыть БД: %v", err)
			}
			rec := do(t, mux, tc.method, tc.target, tc.body)
			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
			}
			raw := rec.Body.String()
			body := decode[map[string]string](t, rec)
			if len(body) != 1 || body["error"] != "internal error" {
				t.Fatalf("тело = %v, ожидается только internal error", body)
			}
			lower := strings.ToLower(raw)
			if strings.Contains(lower, "sql") || strings.Contains(lower, "closed") {
				t.Fatalf("в теле утечка внутренней ошибки: %q", raw)
			}
			if tc.checkEmptyDir {
				entries, err := os.ReadDir(dir)
				if err != nil {
					t.Fatalf("прочитать каталог: %v", err)
				}
				if len(entries) != 0 {
					t.Fatalf("остались файлы: %v", entries)
				}
			}
		})
	}
}

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		want      int
		wantError string
		forbidden string
	}{
		{"не найдено", svc.ErrNotFound, http.StatusNotFound, "markdown-файл не найден", ""},
		{"обёрнутое не найдено", fmt.Errorf("wrap: %w", svc.ErrNotFound), http.StatusNotFound, "markdown-файл не найден", ""},
		{"невалидный ввод", svc.ErrInvalidInput, http.StatusBadRequest, "некорректные данные", ""},
		{"обёрнутый невалидный ввод", fmt.Errorf("%w: detail", svc.ErrInvalidInput), http.StatusBadRequest, "некорректные данные", "detail"},
		{"конфликт", svc.ErrConflict, http.StatusConflict, "конфликт изменений, повторите попытку", ""},
		{"обёрнутый конфликт", fmt.Errorf("wrap: %w", svc.ErrConflict), http.StatusConflict, "конфликт изменений, повторите попытку", ""},
		{"непредвиденная", errors.New("boom: markdown_files: secret sql"), http.StatusInternalServerError, "internal error", "boom"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeServiceError(rec, tc.err)
			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, tc.want)
			}
			raw := rec.Body.String()
			body := decode[map[string]string](t, rec)
			if len(body) != 1 || body["error"] != tc.wantError {
				t.Fatalf("тело = %v, ожидается error=%q", body, tc.wantError)
			}
			if tc.forbidden != "" && strings.Contains(raw, tc.forbidden) {
				t.Fatalf("в теле найдено %q: %q", tc.forbidden, raw)
			}
		})
	}
}
