package markdown_files

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"backend/dto"
	"backend/internal/benchdb"
	model "backend/model/markdown_files"
	repo "backend/repository/markdown_files"
	svc "backend/services/markdown_files"
)

var (
	benchMarkdownFilesRecorderSink    *httptest.ResponseRecorder
	benchMarkdownFilesDTOSink         dto.MarkdownFileDTO
	benchMarkdownFilesCreateModelSink model.CreateMarkdownFileInput
	benchMarkdownFilesUpdateModelSink model.UpdateMarkdownFileInput
)

func benchMarkdownFilesNewMux(b *testing.B) (*http.ServeMux, *sql.DB, string) {
	b.Helper()

	db := benchdb.New(b)
	dir := b.TempDir()
	controller := New(svc.New(repo.New(db, dir)))
	mux := http.NewServeMux()
	controller.Register(mux)
	return mux, db, dir
}

func benchMarkdownFilesHash(b *testing.B, content string) string {
	b.Helper()

	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func benchMarkdownFilesContent(b *testing.B, index int) string {
	b.Helper()

	return strings.Repeat("Текст markdown-файла для бенчмарка. ", 25) + strconv.Itoa(index)
}

func benchMarkdownFilesDo(b *testing.B, mux *http.ServeMux, method, target string, body []byte) *httptest.ResponseRecorder {
	b.Helper()

	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	req := httptest.NewRequest(method, target, bodyReader)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func benchMarkdownFilesTargets(b *testing.B, ids []int64) []string {
	b.Helper()

	targets := make([]string, len(ids))
	for i, id := range ids {
		targets[i] = "/api/markdownfiles/" + strconv.FormatInt(id, 10)
	}
	return targets
}

func benchMarkdownFilesSeed(b *testing.B, db *sql.DB, dir string, count int) []int64 {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида markdown-файлов: %v", err)
	}
	defer tx.Rollback()

	ids := make([]int64, 0, count)
	for i := 0; i < count; i++ {
		content := benchMarkdownFilesContent(b, i)
		fileHash := benchMarkdownFilesHash(b, content)
		if err := os.WriteFile(filepath.Join(dir, fileHash+".md"), []byte(content), 0o644); err != nil {
			b.Fatalf("записать markdown-файл сида %d: %v", i, err)
		}
		res, err := tx.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", fileHash)
		if err != nil {
			b.Fatalf("вставить markdown-файл сида %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id markdown-файла сида %d: %v", i, err)
		}
		ids = append(ids, id)
	}
	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид markdown-файлов: %v", err)
	}
	return ids
}

func BenchmarkMarkdownFilesCreate(b *testing.B) {
	b.Run("новое содержимое", func(b *testing.B) {
		mux, db, dir := benchMarkdownFilesNewMux(b)
		benchMarkdownFilesSeed(b, db, dir, 200)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			body := []byte(`{"content":"` + benchMarkdownFilesContent(b, 1000+i) + `"}`)
			rec := benchMarkdownFilesDo(b, mux, http.MethodPost, "/api/markdownfiles", body)
			if rec.Code != http.StatusCreated {
				b.Fatalf("создать markdown-файл с новым содержимым: статус = %d, ожидается %d", rec.Code, http.StatusCreated)
			}
			benchMarkdownFilesRecorderSink = rec
		}
	})

	b.Run("существующее содержимое", func(b *testing.B) {
		mux, db, dir := benchMarkdownFilesNewMux(b)
		benchMarkdownFilesSeed(b, db, dir, 200)
		content := benchMarkdownFilesContent(b, 0)
		body := []byte(`{"content":"` + content + `"}`)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec := benchMarkdownFilesDo(b, mux, http.MethodPost, "/api/markdownfiles", body)
			if rec.Code != http.StatusCreated {
				b.Fatalf("создать markdown-файл с существующим содержимым: статус = %d, ожидается %d", rec.Code, http.StatusCreated)
			}
			benchMarkdownFilesRecorderSink = rec
		}
	})
}

func BenchmarkMarkdownFilesGetByID(b *testing.B) {
	mux, db, dir := benchMarkdownFilesNewMux(b)
	ids := benchMarkdownFilesSeed(b, db, dir, 200)
	targets := benchMarkdownFilesTargets(b, ids)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := benchMarkdownFilesDo(b, mux, http.MethodGet, targets[i%len(targets)], nil)
		if rec.Code != http.StatusOK {
			b.Fatalf("получить markdown-файл: статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchMarkdownFilesRecorderSink = rec
	}
}

func BenchmarkMarkdownFilesUpdate(b *testing.B) {
	mux, db, dir := benchMarkdownFilesNewMux(b)
	ids := benchMarkdownFilesSeed(b, db, dir, 200)
	target := "/api/markdownfiles/" + strconv.FormatInt(ids[0], 10)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		body := []byte(`{"content":"` + benchMarkdownFilesContent(b, 1000+i) + `"}`)
		rec := benchMarkdownFilesDo(b, mux, http.MethodPut, target, body)
		if rec.Code != http.StatusOK {
			b.Fatalf("обновить markdown-файл: статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchMarkdownFilesRecorderSink = rec
	}
}

func BenchmarkMarkdownFilesCreateErrors(b *testing.B) {
	cases := []struct {
		name       string
		body       []byte
		wantStatus int
	}{
		{"битый json", []byte(`{`), http.StatusBadRequest},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			mux, _, _ := benchMarkdownFilesNewMux(b)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := benchMarkdownFilesDo(b, mux, http.MethodPost, "/api/markdownfiles", tc.body)
				if rec.Code != tc.wantStatus {
					b.Fatalf("создать markdown-файл с ошибкой: статус = %d, ожидается %d", rec.Code, tc.wantStatus)
				}
				benchMarkdownFilesRecorderSink = rec
			}
		})
	}
}

func BenchmarkMarkdownFilesGetErrors(b *testing.B) {
	cases := []struct {
		name       string
		target     string
		wantStatus int
	}{
		{"некорректный id", "/api/markdownfiles/abc", http.StatusBadRequest},
		{"не найдено", "/api/markdownfiles/999999", http.StatusNotFound},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			mux, _, _ := benchMarkdownFilesNewMux(b)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := benchMarkdownFilesDo(b, mux, http.MethodGet, tc.target, nil)
				if rec.Code != tc.wantStatus {
					b.Fatalf("получить markdown-файл с ошибкой: статус = %d, ожидается %d", rec.Code, tc.wantStatus)
				}
				benchMarkdownFilesRecorderSink = rec
			}
		})
	}
}

func BenchmarkMarkdownFilesUpdateErrors(b *testing.B) {
	cases := []struct {
		name       string
		target     string
		body       []byte
		wantStatus int
	}{
		{"некорректный id", "/api/markdownfiles/abc", []byte(`{"content":"x"}`), http.StatusBadRequest},
		{"битый json", "/api/markdownfiles/1", []byte(`{`), http.StatusBadRequest},
		{"не найдено", "/api/markdownfiles/999999", []byte(`{"content":"x"}`), http.StatusNotFound},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			mux, _, _ := benchMarkdownFilesNewMux(b)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := benchMarkdownFilesDo(b, mux, http.MethodPut, tc.target, tc.body)
				if rec.Code != tc.wantStatus {
					b.Fatalf("обновить markdown-файл с ошибкой: статус = %d, ожидается %d", rec.Code, tc.wantStatus)
				}
				benchMarkdownFilesRecorderSink = rec
			}
		})
	}
}

func BenchmarkMarkdownFilesToDTO(b *testing.B) {
	content := benchMarkdownFilesContent(b, 1000)
	m := model.MarkdownFile{
		ID:       42,
		FileHash: benchMarkdownFilesHash(b, content),
		Content:  content,
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchMarkdownFilesDTOSink = toDTO(m)
	}
}

func BenchmarkMarkdownFilesToCreateModel(b *testing.B) {
	content := "контент"
	in := dto.CreateMarkdownFileInputDTO{Content: &content}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchMarkdownFilesCreateModelSink = toCreateModel(in)
	}
}

func BenchmarkMarkdownFilesToUpdateModel(b *testing.B) {
	content := "контент"
	in := dto.UpdateMarkdownFileInputDTO{Content: &content}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchMarkdownFilesUpdateModelSink = toUpdateModel(in)
	}
}
