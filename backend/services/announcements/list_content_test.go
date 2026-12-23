package announcements

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	model "backend/model/announcements"
)

func TestListWithContent(t *testing.T) {
	t.Run("пустой список", func(t *testing.T) {
		svc, _ := newEnv(t)
		items, err := svc.ListWithContent()
		if err != nil {
			t.Fatalf("ListWithContent: %v", err)
		}
		if items == nil || len(items) != 0 {
			t.Fatalf("items = %#v, ожидается пустой не-nil срез", items)
		}
	})

	t.Run("контент, пустой markdown и отсутствующий файл", func(t *testing.T) {
		svc, mrepo, _, dir := newEnvWithDB(t)
		firstMarkdown := seedMarkdownWithContent(t, mrepo, "# первый")
		emptyMarkdown := seedMarkdownWithContent(t, mrepo, "")
		missingContent := "пропажа"
		missingMarkdown := seedMarkdownWithContent(t, mrepo, missingContent)
		if err := os.Remove(filepath.Join(dir, sha256Hex(missingContent)+".md")); err != nil {
			t.Fatalf("удалить markdown-файл: %v", err)
		}

		first, err := svc.Create(model.CreateAnnouncementInput{Title: "первое", MarkdownFileID: firstMarkdown})
		if err != nil {
			t.Fatalf("Create первого: %v", err)
		}
		second, err := svc.Create(model.CreateAnnouncementInput{Title: "общее", MarkdownFileID: firstMarkdown})
		if err != nil {
			t.Fatalf("Create второго: %v", err)
		}
		third, err := svc.Create(model.CreateAnnouncementInput{Title: "пустое", MarkdownFileID: emptyMarkdown})
		if err != nil {
			t.Fatalf("Create третьего: %v", err)
		}
		fourth, err := svc.Create(model.CreateAnnouncementInput{Title: "без файла", MarkdownFileID: missingMarkdown})
		if err != nil {
			t.Fatalf("Create четвёртого: %v", err)
		}

		items, err := svc.ListWithContent()
		if err != nil {
			t.Fatalf("ListWithContent: %v", err)
		}
		if len(items) != 4 {
			t.Fatalf("len = %d, ожидается 4", len(items))
		}
		byID := make(map[int64]AnnouncementWithContent, len(items))
		for _, item := range items {
			byID[item.Announcement.ID] = item
		}
		if got := byID[first.ID]; got.Content == nil || *got.Content != "# первый" {
			t.Fatalf("первое = %+v", got)
		}
		if got := byID[second.ID]; got.Content == nil || *got.Content != "# первый" {
			t.Fatalf("второе = %+v", got)
		}
		if got := byID[third.ID]; got.Content == nil || *got.Content != "" {
			t.Fatalf("третье = %+v, ожидается non-nil пустая строка", got)
		}
		if got := byID[fourth.ID]; got.Content != nil {
			t.Fatalf("четвёртое = %+v, ожидается nil content", got)
		}
	})
}

func TestListWithContentLarge(t *testing.T) {
	svc, mrepo, db, _ := newEnvWithDB(t)
	contents := []string{"# первый", "# второй", "# третий"}
	hashes := make([]string, len(contents))
	for i, content := range contents {
		hashes[i] = sha256Hex(content)
		if _, err := mrepo.Create(hashes[i], content); err != nil {
			t.Fatalf("создать markdown %d: %v", i, err)
		}
	}

	const total = 1205
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("начать транзакцию: %v", err)
	}
	markdownIDs := make([]int64, 0, total)
	for i := 0; i < total; i++ {
		res, err := tx.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", hashes[i%len(hashes)])
		if err != nil {
			_ = tx.Rollback()
			t.Fatalf("вставить markdown %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			_ = tx.Rollback()
			t.Fatalf("id markdown %d: %v", i, err)
		}
		markdownIDs = append(markdownIDs, id)
	}
	for i, markdownID := range markdownIDs {
		if _, err := tx.Exec(
			"INSERT INTO announcements (markdown_file_id, title, description) VALUES (?, ?, ?)",
			markdownID, fmt.Sprintf("объявление-%d", i), "d",
		); err != nil {
			_ = tx.Rollback()
			t.Fatalf("вставить объявление %d: %v", i, err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("зафиксировать транзакцию: %v", err)
	}

	items, err := svc.ListWithContent()
	if err != nil {
		t.Fatalf("ListWithContent: %v", err)
	}
	if len(items) != total {
		t.Fatalf("len(items) = %d, ожидается %d", len(items), total)
	}
	for i, item := range items {
		want := contents[i%len(contents)]
		if item.Content == nil || *item.Content != want {
			t.Fatalf("элемент %d: content = %v, ожидается %q", i, item.Content, want)
		}
	}
}
