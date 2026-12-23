package markdown_files

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strconv"
	"strings"
	"testing"

	"backend/internal/benchdb"
	model "backend/model/markdown_files"
)

var (
	benchMarkdownFileSink     *model.MarkdownFile
	benchMarkdownContentsSink map[int64]string
	benchMarkdownIDSink       int64
	benchMarkdownUpdatedSink  bool
)

func benchMarkdownHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func benchMarkdownPrefix() string {
	return strings.Repeat("# Бенчмарк markdown файла\n", 40)
}

func benchNewMarkdownRepo(b *testing.B) (*MarkdownFileRepository, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(db, b.TempDir()), db
}

func benchSeedMarkdown(b *testing.B, repo *MarkdownFileRepository, prefix string, count int) []int64 {
	b.Helper()

	ids := make([]int64, 0, count)
	for i := 0; i < count; i++ {
		content := prefix + "seed " + strconv.Itoa(i)
		id, err := repo.Create(benchMarkdownHash(content), content)
		if err != nil {
			b.Fatalf("создать markdown-файл %d: %v", i, err)
		}
		ids = append(ids, id)
	}
	return ids
}

func BenchmarkMarkdownFilesGetByID(b *testing.B) {
	repo, _ := benchNewMarkdownRepo(b)
	prefix := benchMarkdownPrefix()
	ids := benchSeedMarkdown(b, repo, prefix, 200)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		file, err := repo.GetByID(ids[i%len(ids)])
		if err != nil {
			b.Fatalf("GetByID: %v", err)
		}
		benchMarkdownFileSink = file
	}
}

func BenchmarkMarkdownFilesGetContentsByIDs(b *testing.B) {
	repo, _ := benchNewMarkdownRepo(b)
	prefix := benchMarkdownPrefix()
	ids := benchSeedMarkdown(b, repo, prefix, 200)
	batch := ids[:50]

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		contents, err := repo.GetContentsByIDs(batch)
		if err != nil {
			b.Fatalf("GetContentsByIDs: %v", err)
		}
		benchMarkdownContentsSink = contents
	}
}

func BenchmarkMarkdownFilesCreate(b *testing.B) {
	repo, _ := benchNewMarkdownRepo(b)
	prefix := benchMarkdownPrefix()
	benchSeedMarkdown(b, repo, prefix, 200)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		content := prefix + strconv.Itoa(i)
		id, err := repo.Create(benchMarkdownHash(content), content)
		if err != nil {
			b.Fatalf("Create: %v", err)
		}
		benchMarkdownIDSink = id
	}
}

func BenchmarkMarkdownFilesUpdate(b *testing.B) {
	repo, _ := benchNewMarkdownRepo(b)
	prefix := benchMarkdownPrefix()
	ids := benchSeedMarkdown(b, repo, prefix, 200)
	targetID := ids[0]

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		content := prefix + strconv.Itoa(i)
		updated, err := repo.Update(targetID, content)
		if err != nil {
			b.Fatalf("Update: %v", err)
		}
		benchMarkdownUpdatedSink = updated
	}
}
