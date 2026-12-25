package markdown_files

import (
	"database/sql"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"backend/internal/benchdb"
	model "backend/model/markdown_files"
	repo "backend/repository/markdown_files"
)

var (
	benchMarkdownFilesCreateSink model.MarkdownFile
	benchMarkdownFilesGetSink    model.MarkdownFile
	benchMarkdownFilesUpdateSink model.MarkdownFile
)

func benchMarkdownFilesNewService(b *testing.B) (*MarkdownFileService, *sql.DB, string) {
	b.Helper()
	db := benchdb.New(b)
	dir := b.TempDir()
	return New(repo.New(db, dir)), db, dir
}

func benchMarkdownFilesContentPrefix(b *testing.B) string {
	b.Helper()
	return strings.Repeat("# Бенчмарк markdown-файла\n\n", 20)
}

func benchMarkdownFilesSeed(b *testing.B, db *sql.DB, dir string, count int) []int64 {
	b.Helper()
	prefix := benchMarkdownFilesContentPrefix(b)
	hashes := make([]string, count)
	for i := 0; i < count; i++ {
		content := prefix + "seed-" + strconv.Itoa(i)
		hash := sha256Hex(content)
		if err := os.WriteFile(filepath.Join(dir, hash+".md"), []byte(content), 0o644); err != nil {
			b.Fatalf("записать markdown-файл %d: %v", i, err)
		}
		hashes[i] = hash
	}
	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию seed: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	ids := make([]int64, 0, count)
	for i, hash := range hashes {
		res, err := tx.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", hash)
		if err != nil {
			b.Fatalf("вставить markdown-файл %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("получить id markdown-файла %d: %v", i, err)
		}
		ids = append(ids, id)
	}
	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать seed: %v", err)
	}
	return ids
}

func BenchmarkMarkdownFilesCreate(b *testing.B) {
	svc, db, dir := benchMarkdownFilesNewService(b)
	benchMarkdownFilesSeed(b, db, dir, 200)
	prefix := benchMarkdownFilesContentPrefix(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		content := prefix + "create-" + strconv.Itoa(i)
		created, err := svc.Create(model.CreateMarkdownFileInput{Content: content})
		if err != nil {
			b.Fatalf("Create: %v", err)
		}
		benchMarkdownFilesCreateSink = created
	}
}

func BenchmarkMarkdownFilesGetByID(b *testing.B) {
	svc, db, dir := benchMarkdownFilesNewService(b)
	ids := benchMarkdownFilesSeed(b, db, dir, 200)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		got, err := svc.GetByID(ids[i%len(ids)])
		if err != nil {
			b.Fatalf("GetByID: %v", err)
		}
		benchMarkdownFilesGetSink = got
	}
}

func BenchmarkMarkdownFilesUpdate(b *testing.B) {
	svc, db, dir := benchMarkdownFilesNewService(b)
	ids := benchMarkdownFilesSeed(b, db, dir, 200)
	targetID := ids[0]
	prefix := benchMarkdownFilesContentPrefix(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		content := prefix + "update-" + strconv.Itoa(i)
		updated, err := svc.Update(targetID, model.UpdateMarkdownFileInput{Content: content})
		if err != nil {
			b.Fatalf("Update: %v", err)
		}
		benchMarkdownFilesUpdateSink = updated
	}
}
