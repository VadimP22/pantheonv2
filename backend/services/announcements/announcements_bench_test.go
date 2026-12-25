package announcements

import (
	"database/sql"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"backend/internal/benchdb"
	model "backend/model/announcements"
	annrepo "backend/repository/announcements"
	markrepo "backend/repository/markdown_files"
)

var (
	benchAnnouncementsListSink      []model.Announcement
	benchAnnouncementsContentSink   []AnnouncementWithContent
	benchAnnouncementsItemSink      model.Announcement
	benchAnnouncementsDeletedIDSink int64
)

func benchAnnouncementsNewService(b *testing.B) (*AnnouncementService, *sql.DB, string) {
	b.Helper()
	db := benchdb.New(b)
	dir := b.TempDir()
	return New(annrepo.New(db), markrepo.New(db, dir)), db, dir
}

func benchAnnouncementsContentPrefix(b *testing.B) string {
	b.Helper()
	return strings.Repeat("# Бенчмарк объявления\n\n", 20)
}

func benchAnnouncementsSeedMixed(b *testing.B, db *sql.DB, dir string, total int) []int64 {
	b.Helper()
	prefix := benchAnnouncementsContentPrefix(b)
	sharedHashes := make([]string, 4)
	for i := range sharedHashes {
		content := prefix + "shared-" + strconv.Itoa(i)
		hash := sha256Hex(content)
		if err := os.WriteFile(filepath.Join(dir, hash+".md"), []byte(content), 0o644); err != nil {
			b.Fatalf("записать общий markdown-файл %d: %v", i, err)
		}
		sharedHashes[i] = hash
	}
	uniqueHashes := make([]string, 25)
	for i := range uniqueHashes {
		content := prefix + "unique-" + strconv.Itoa(i)
		hash := sha256Hex(content)
		if err := os.WriteFile(filepath.Join(dir, hash+".md"), []byte(content), 0o644); err != nil {
			b.Fatalf("записать уникальный markdown-файл %d: %v", i, err)
		}
		uniqueHashes[i] = hash
	}
	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию seed: %v", err)
	}
	defer func() { _ = tx.Rollback() }()

	duplicate := total / 10
	distinctMarkdown := total - duplicate
	sharedMarkdown := distinctMarkdown - len(uniqueHashes)
	markdownIDs := make([]int64, 0, distinctMarkdown)
	for i := 0; i < distinctMarkdown; i++ {
		hash := sharedHashes[i%len(sharedHashes)]
		if i >= sharedMarkdown {
			hash = uniqueHashes[i-sharedMarkdown]
		}
		res, err := tx.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", hash)
		if err != nil {
			b.Fatalf("вставить markdown-файл %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("получить id markdown-файла %d: %v", i, err)
		}
		markdownIDs = append(markdownIDs, id)
	}
	announcementIDs := make([]int64, 0, total)
	for i := 0; i < total; i++ {
		markdownIndex := i
		if i >= distinctMarkdown {
			markdownIndex = i - distinctMarkdown
		}
		res, err := tx.Exec(
			"INSERT INTO announcements (markdown_file_id, title, description) VALUES (?, ?, ?)",
			markdownIDs[markdownIndex],
			"Объявление "+strconv.Itoa(i),
			"Описание "+strconv.Itoa(i),
		)
		if err != nil {
			b.Fatalf("вставить объявление %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("получить id объявления %d: %v", i, err)
		}
		announcementIDs = append(announcementIDs, id)
	}
	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать seed: %v", err)
	}
	return announcementIDs
}

func benchAnnouncementsSeedDelete(b *testing.B, db *sql.DB, dir string, count int) []int64 {
	b.Helper()
	prefix := benchAnnouncementsContentPrefix(b)
	hashes := make([]string, count)
	for i := 0; i < count; i++ {
		content := prefix + "delete-" + strconv.Itoa(i)
		hash := sha256Hex(content)
		if err := os.WriteFile(filepath.Join(dir, hash+".md"), []byte(content), 0o644); err != nil {
			b.Fatalf("записать markdown-файл для удаления %d: %v", i, err)
		}
		hashes[i] = hash
	}
	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию seed удаления: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	ids := make([]int64, 0, count)
	for i, hash := range hashes {
		res, err := tx.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", hash)
		if err != nil {
			b.Fatalf("вставить markdown-файл для удаления %d: %v", i, err)
		}
		markdownID, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("получить id markdown-файла для удаления %d: %v", i, err)
		}
		annRes, err := tx.Exec(
			"INSERT INTO announcements (markdown_file_id, title, description) VALUES (?, ?, ?)",
			markdownID,
			"Удаление "+strconv.Itoa(i),
			"Описание",
		)
		if err != nil {
			b.Fatalf("вставить удаляемое объявление %d: %v", i, err)
		}
		id, err := annRes.LastInsertId()
		if err != nil {
			b.Fatalf("получить id удаляемого объявления %d: %v", i, err)
		}
		ids = append(ids, id)
	}
	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать seed удаления: %v", err)
	}
	return ids
}

func BenchmarkAnnouncementsList(b *testing.B) {
	svc, db, dir := benchAnnouncementsNewService(b)
	benchAnnouncementsSeedMixed(b, db, dir, 1205)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := svc.List()
		if err != nil {
			b.Fatalf("List: %v", err)
		}
		benchAnnouncementsListSink = items
	}
}

func BenchmarkAnnouncementsListWithContent(b *testing.B) {
	cases := []struct {
		name  string
		total int
	}{
		{name: "в пределах одного батча", total: 500},
		{name: "несколько батчей", total: 1205},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			svc, db, dir := benchAnnouncementsNewService(b)
			benchAnnouncementsSeedMixed(b, db, dir, tc.total)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				items, err := svc.ListWithContent()
				if err != nil {
					b.Fatalf("ListWithContent: %v", err)
				}
				benchAnnouncementsContentSink = items
			}
		})
	}
}

func BenchmarkAnnouncementsGetByID(b *testing.B) {
	svc, db, dir := benchAnnouncementsNewService(b)
	ids := benchAnnouncementsSeedMixed(b, db, dir, 1205)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		item, err := svc.GetByID(ids[i%len(ids)])
		if err != nil {
			b.Fatalf("GetByID: %v", err)
		}
		benchAnnouncementsItemSink = item
	}
}

func BenchmarkAnnouncementsCreateWithMarkdownContent(b *testing.B) {
	svc, db, dir := benchAnnouncementsNewService(b)
	benchAnnouncementsSeedMixed(b, db, dir, 200)
	prefix := benchAnnouncementsContentPrefix(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		content := prefix + "create-" + strconv.Itoa(i)
		created, err := svc.CreateWithMarkdownContent("Создание "+strconv.Itoa(i), "Описание", content)
		if err != nil {
			b.Fatalf("CreateWithMarkdownContent: %v", err)
		}
		benchAnnouncementsItemSink = created
	}
}

func BenchmarkAnnouncementsUpdate(b *testing.B) {
	b.Run("замена содержимого", func(b *testing.B) {
		const total = 200
		svc, db, dir := benchAnnouncementsNewService(b)
		ids := benchAnnouncementsSeedMixed(b, db, dir, total)
		distinct := total - total/10
		targetID := ids[distinct-1]
		prefix := benchAnnouncementsContentPrefix(b)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			content := prefix + "update-" + strconv.Itoa(i)
			updated, err := svc.Update(targetID, model.UpdateAnnouncementInput{Content: &content})
			if err != nil {
				b.Fatalf("Update: %v", err)
			}
			benchAnnouncementsItemSink = updated
		}
	})
}

func BenchmarkAnnouncementsDelete(b *testing.B) {
	svc, db, dir := benchAnnouncementsNewService(b)
	ids := benchAnnouncementsSeedDelete(b, db, dir, b.N)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		id := ids[i]
		if err := svc.Delete(id); err != nil {
			b.Fatalf("Delete %d: %v", id, err)
		}
		benchAnnouncementsDeletedIDSink = id
	}
}
