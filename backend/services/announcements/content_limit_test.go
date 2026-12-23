package announcements

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	markmodel "backend/model/markdown_files"
)

func TestCreateWithMarkdownContentSizeLimit(t *testing.T) {
	t.Run("ровно максимум принимается", func(t *testing.T) {
		svc, mrepo, db, dir := newEnvWithDB(t)
		content := strings.Repeat("a", markmodel.MaxContentBytes)
		created, err := svc.CreateWithMarkdownContent("Заголовок", "Описание", content)
		if err != nil {
			t.Fatalf("CreateWithMarkdownContent(max): %v", err)
		}
		markdown, err := mrepo.GetByID(created.MarkdownFileID)
		if err != nil {
			t.Fatalf("GetByID markdown: %v", err)
		}
		if len(markdown.Content) != markmodel.MaxContentBytes {
			t.Fatalf("len(Content) = %d, ожидается %d", len(markdown.Content), markmodel.MaxContentBytes)
		}
		data, err := os.ReadFile(filepath.Join(dir, sha256Hex(content)+".md"))
		if err != nil {
			t.Fatalf("прочитать файл: %v", err)
		}
		if len(data) != markmodel.MaxContentBytes {
			t.Fatalf("размер файла = %d, ожидается %d", len(data), markmodel.MaxContentBytes)
		}
		var announcements, markdownFiles int
		if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
			t.Fatalf("посчитать объявления: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
			t.Fatalf("посчитать markdown_files: %v", err)
		}
		if announcements != 1 || markdownFiles != 1 {
			t.Fatalf("announcements=%d markdown_files=%d, ожидается 1 и 1", announcements, markdownFiles)
		}
	})

	t.Run("максимум плюс один отклоняется без следов", func(t *testing.T) {
		svc, _, db, dir := newEnvWithDB(t)
		content := strings.Repeat("a", markmodel.MaxContentBytes+1)
		_, err := svc.CreateWithMarkdownContent("Заголовок", "Описание", content)
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("err = %v, ожидается ErrInvalidInput", err)
		}
		if !strings.Contains(err.Error(), "превышает") {
			t.Fatalf("err = %v, ожидается русская причина", err)
		}
		var announcements, markdownFiles int
		if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
			t.Fatalf("посчитать объявления: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
			t.Fatalf("посчитать markdown_files: %v", err)
		}
		if announcements != 0 || markdownFiles != 0 {
			t.Fatalf("announcements=%d markdown_files=%d, ожидается 0 и 0", announcements, markdownFiles)
		}
		if entries := dirEntries(t, dir); len(entries) != 0 {
			t.Fatalf("остались файлы: %v", entries)
		}
	})
}
