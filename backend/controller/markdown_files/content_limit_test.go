package markdown_files

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"backend/dto"
	markmodel "backend/model/markdown_files"
)

func TestMarkdownContentSizeLimit(t *testing.T) {
	t.Run("создание пустого содержимого", func(t *testing.T) {
		mux, db, dir := newTestMuxWithEnv(t)
		rec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":""}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusCreated, rec.Body.String())
		}
		got := decode[dto.MarkdownFileDTO](t, rec)
		if got.Content != "" {
			t.Fatalf("Content = %q, ожидается пустая строка", got.Content)
		}
		data, err := os.ReadFile(filepath.Join(dir, hashHex("")+".md"))
		if err != nil {
			t.Fatalf("прочитать файл: %v", err)
		}
		if len(data) != 0 {
			t.Fatalf("размер файла = %d, ожидается 0", len(data))
		}
		if countMarkdownRows(t, db) != 1 {
			t.Fatal("ожидается одна строка markdown_files")
		}
	})

	t.Run("обновление на пустое содержимое", func(t *testing.T) {
		mux, db, dir := newTestMuxWithEnv(t)
		createdRec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"исходный"}`)
		if createdRec.Code != http.StatusCreated {
			t.Fatalf("статус создания = %d", createdRec.Code)
		}
		created := decode[dto.MarkdownFileDTO](t, createdRec)

		rec := do(t, mux, http.MethodPut, "/api/markdownfiles/"+itoa(created.ID), `{"content":""}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusOK, rec.Body.String())
		}
		got := decode[dto.MarkdownFileDTO](t, rec)
		if got.Content != "" {
			t.Fatalf("Content = %q, ожидается пустая строка", got.Content)
		}
		getRec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(created.ID), "")
		if getRec.Code != http.StatusOK {
			t.Fatalf("статус GET = %d, ожидается %d", getRec.Code, http.StatusOK)
		}
		gotAfter := decode[dto.MarkdownFileDTO](t, getRec)
		if gotAfter.Content != "" {
			t.Fatalf("Content после GET = %q, ожидается пустая строка", gotAfter.Content)
		}
		data, err := os.ReadFile(filepath.Join(dir, hashHex("")+".md"))
		if err != nil {
			t.Fatalf("прочитать файл: %v", err)
		}
		if len(data) != 0 {
			t.Fatalf("размер файла = %d, ожидается 0", len(data))
		}
		if countMarkdownRows(t, db) != 1 {
			t.Fatal("ожидается одна строка markdown_files")
		}
	})

	t.Run("создание ровно максимум", func(t *testing.T) {
		mux, db, dir := newTestMuxWithEnv(t)
		content := strings.Repeat("a", markmodel.MaxContentBytes)
		body := `{"content":"` + content + `"}`
		rec := do(t, mux, http.MethodPost, "/api/markdownfiles", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusCreated, rec.Body.String())
		}
		got := decode[dto.MarkdownFileDTO](t, rec)
		if len(got.Content) != markmodel.MaxContentBytes {
			t.Fatalf("len(Content) = %d, ожидается %d", len(got.Content), markmodel.MaxContentBytes)
		}
		data, err := os.ReadFile(filepath.Join(dir, hashHex(content)+".md"))
		if err != nil {
			t.Fatalf("прочитать файл: %v", err)
		}
		if len(data) != markmodel.MaxContentBytes {
			t.Fatalf("размер файла = %d, ожидается %d", len(data), markmodel.MaxContentBytes)
		}
		if countMarkdownRows(t, db) != 1 {
			t.Fatal("ожидается одна строка markdown_files")
		}
	})

	t.Run("создание максимум плюс один", func(t *testing.T) {
		mux, db, dir := newTestMuxWithEnv(t)
		content := strings.Repeat("a", markmodel.MaxContentBytes+1)
		body := `{"content":"` + content + `"}`
		rec := do(t, mux, http.MethodPost, "/api/markdownfiles", body)
		assertMarkdownError(t, rec, http.StatusBadRequest, "некорректные данные")
		if countMarkdownRows(t, db) != 0 {
			t.Fatal("строка создана при превышении размера")
		}
		if names := markdownDirNames(t, dir); len(names) != 0 {
			t.Fatalf("остались файлы: %v", names)
		}
	})

	t.Run("обновление границы и сохранность при отказе", func(t *testing.T) {
		mux, db, dir := newTestMuxWithEnv(t)
		original := "исходный"
		createdRec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"`+original+`"}`)
		if createdRec.Code != http.StatusCreated {
			t.Fatalf("статус создания = %d", createdRec.Code)
		}
		created := decode[dto.MarkdownFileDTO](t, createdRec)
		originalPath := filepath.Join(dir, hashHex(original)+".md")

		oversized := strings.Repeat("b", markmodel.MaxContentBytes+1)
		rec := do(t, mux, http.MethodPut, "/api/markdownfiles/"+itoa(created.ID), `{"content":"`+oversized+`"}`)
		assertMarkdownError(t, rec, http.StatusBadRequest, "некорректные данные")
		if countMarkdownRows(t, db) != 1 {
			t.Fatal("количество строк изменилось при отказе")
		}
		if _, err := os.Stat(originalPath); err != nil {
			t.Fatalf("исходный файл пропал при отказе: %v", err)
		}
		getRec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(created.ID), "")
		got := decode[dto.MarkdownFileDTO](t, getRec)
		if got.Content != original {
			t.Fatalf("Content = %q, ожидается %q", got.Content, original)
		}
		if names := markdownDirNames(t, dir); len(names) != 1 || names[0] != hashHex(original)+".md" {
			t.Fatalf("файлы после отказа: %v", names)
		}

		exact := strings.Repeat("c", markmodel.MaxContentBytes)
		updateRec := do(t, mux, http.MethodPut, "/api/markdownfiles/"+itoa(created.ID), `{"content":"`+exact+`"}`)
		if updateRec.Code != http.StatusOK {
			t.Fatalf("статус обновления = %d (body=%q)", updateRec.Code, updateRec.Body.String())
		}
		updated := decode[dto.MarkdownFileDTO](t, updateRec)
		if len(updated.Content) != markmodel.MaxContentBytes {
			t.Fatalf("len(Content) = %d, ожидается %d", len(updated.Content), markmodel.MaxContentBytes)
		}
		if _, err := os.Stat(filepath.Join(dir, hashHex(exact)+".md")); err != nil {
			t.Fatalf("новый файл отсутствует: %v", err)
		}
		if _, err := os.Stat(originalPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("старый файл не удалён: %v", err)
		}
		if names := markdownDirNames(t, dir); len(names) != 1 {
			t.Fatalf("файлы после обновления: %v", names)
		}
	})
}
