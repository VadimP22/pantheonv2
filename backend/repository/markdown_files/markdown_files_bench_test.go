package markdown_files

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"os"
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

var (
	benchMarkdownExistsSink  bool
	benchMarkdownLockSink    *LockedMarkdownFileRepository
	benchMarkdownRemovedSink bool
)

type benchMarkdownSeed struct {
	ids    []int64
	hashes []string
}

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

func benchMarkdownInsertSeed(b *testing.B, tx *sql.Tx, repo *MarkdownFileRepository, prefix string, count int) benchMarkdownSeed {
	b.Helper()

	seed := benchMarkdownSeed{
		ids:    make([]int64, 0, count),
		hashes: make([]string, 0, count),
	}
	for i := 0; i < count; i++ {
		content := prefix + "seed " + strconv.Itoa(i)
		hash := benchMarkdownHash(content)
		if err := os.WriteFile(repo.filePath(hash), []byte(content), 0o644); err != nil {
			b.Fatalf("записать markdown-файл %d: %v", i, err)
		}
		res, err := tx.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", hash)
		if err != nil {
			b.Fatalf("вставить markdown-файл %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id markdown-файла %d: %v", i, err)
		}
		seed.ids = append(seed.ids, id)
		seed.hashes = append(seed.hashes, hash)
	}
	return seed
}

func benchSeedMarkdownTx(b *testing.B, repo *MarkdownFileRepository, db *sql.DB, prefix string, count int) benchMarkdownSeed {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида markdown-файлов: %v", err)
	}
	defer tx.Rollback()

	seed := benchMarkdownInsertSeed(b, tx, repo, prefix, count)

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид markdown-файлов: %v", err)
	}
	return seed
}

func benchSeedMarkdownOrphans(b *testing.B, repo *MarkdownFileRepository, db *sql.DB, prefix string, baseCount, orphanCount int) []string {
	b.Helper()

	benchSeedMarkdownTx(b, repo, db, prefix, baseCount)

	hashes := make([]string, 0, orphanCount)
	for i := 0; i < orphanCount; i++ {
		content := prefix + "orphan " + strconv.Itoa(i)
		hash := benchMarkdownHash(content)
		if err := os.WriteFile(repo.filePath(hash), []byte(content), 0o644); err != nil {
			b.Fatalf("записать markdown-файл-сироту %d: %v", i, err)
		}
		hashes = append(hashes, hash)
	}
	return hashes
}

func benchSeedMarkdownRepairs(b *testing.B, repo *MarkdownFileRepository, db *sql.DB, prefix string, baseCount, repairCount int) []int64 {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида repair markdown-файлов: %v", err)
	}
	defer tx.Rollback()

	benchMarkdownInsertSeed(b, tx, repo, prefix, baseCount)

	actualContent := prefix + "repair actual"
	ids := make([]int64, 0, repairCount)
	for i := 0; i < repairCount; i++ {
		oldContent := prefix + "repair old " + strconv.Itoa(i)
		oldHash := benchMarkdownHash(oldContent)
		if err := os.WriteFile(repo.filePath(oldHash), []byte(actualContent), 0o644); err != nil {
			b.Fatalf("записать повреждённый markdown-файл %d: %v", i, err)
		}
		res, err := tx.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", oldHash)
		if err != nil {
			b.Fatalf("вставить repair markdown-файл %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id repair markdown-файла %d: %v", i, err)
		}
		ids = append(ids, id)
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид repair markdown-файлов: %v", err)
	}
	return ids
}

func BenchmarkMarkdownFilesExists(b *testing.B) {
	repo, db := benchNewMarkdownRepo(b)
	seed := benchSeedMarkdownTx(b, repo, db, benchMarkdownPrefix(), 200)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		exists, err := repo.Exists(seed.ids[i%len(seed.ids)])
		if err != nil {
			b.Fatalf("Exists: %v", err)
		}
		benchMarkdownExistsSink = exists
	}
}

func BenchmarkMarkdownFilesWithWriteLock(b *testing.B) {
	repo, _ := benchNewMarkdownRepo(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var locked *LockedMarkdownFileRepository
		err := repo.WithWriteLock(func(l *LockedMarkdownFileRepository) error {
			locked = l
			return nil
		})
		if err != nil {
			b.Fatalf("WithWriteLock: %v", err)
		}
		benchMarkdownLockSink = locked
	}
}

func BenchmarkMarkdownFilesCreateTx(b *testing.B) {
	repo, db := benchNewMarkdownRepo(b)
	prefix := benchMarkdownPrefix()
	benchSeedMarkdownTx(b, repo, db, prefix, 200)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		content := prefix + "create-tx " + strconv.Itoa(i)
		hash := benchMarkdownHash(content)
		var id int64
		err := repo.WithWriteLock(func(l *LockedMarkdownFileRepository) error {
			tx, err := db.Begin()
			if err != nil {
				return err
			}
			created := false
			createdID, err := l.CreateTx(tx, hash, content, &created)
			if err != nil {
				_ = tx.Rollback()
				return err
			}
			if err := tx.Commit(); err != nil {
				_ = tx.Rollback()
				return err
			}
			id = createdID
			return nil
		})
		if err != nil {
			b.Fatalf("CreateTx: %v", err)
		}
		if id <= 0 {
			b.Fatalf("CreateTx: id = %d, ожидается > 0", id)
		}
		benchMarkdownIDSink = id
	}
}

func BenchmarkMarkdownFilesUpdateTx(b *testing.B) {
	repo, db := benchNewMarkdownRepo(b)
	prefix := benchMarkdownPrefix()
	seed := benchSeedMarkdownTx(b, repo, db, prefix, 200)
	targetID := seed.ids[0]

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		content := prefix + "update-tx " + strconv.Itoa(i)
		var updated bool
		err := repo.WithWriteLock(func(l *LockedMarkdownFileRepository) error {
			tx, err := db.Begin()
			if err != nil {
				return err
			}
			var oldHash string
			if err := tx.QueryRow(
				"SELECT file_hash FROM markdown_files WHERE id = ?", targetID,
			).Scan(&oldHash); err != nil {
				_ = tx.Rollback()
				return err
			}
			created := false
			ok, newHash, err := l.UpdateTx(tx, targetID, content, &created)
			if err != nil {
				_ = tx.Rollback()
				return err
			}
			if err := tx.Commit(); err != nil {
				_ = tx.Rollback()
				return err
			}
			if ok && oldHash != "" && oldHash != newHash {
				if err := l.RemoveFileIfUnreferenced(oldHash); err != nil {
					return err
				}
			}
			updated = ok
			return nil
		})
		if err != nil {
			b.Fatalf("UpdateTx: %v", err)
		}
		if !updated {
			b.Fatalf("UpdateTx: updated=false")
		}
		benchMarkdownUpdatedSink = updated
	}
}

func BenchmarkMarkdownFilesRemoveFileIfUnreferenced(b *testing.B) {
	b.Run("файл используется", func(b *testing.B) {
		repo, db := benchNewMarkdownRepo(b)
		prefix := benchMarkdownPrefix()
		seed := benchSeedMarkdownTx(b, repo, db, prefix, 200)
		hash := seed.hashes[0]

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := repo.WithWriteLock(func(l *LockedMarkdownFileRepository) error {
				return l.RemoveFileIfUnreferenced(hash)
			})
			benchMarkdownRemovedSink = err == nil
			if err != nil {
				b.Fatalf("RemoveFileIfUnreferenced: %v", err)
			}
		}
	})

	b.Run("файл удаляется", func(b *testing.B) {
		repo, db := benchNewMarkdownRepo(b)
		prefix := benchMarkdownPrefix()
		hashes := benchSeedMarkdownOrphans(b, repo, db, prefix, 200, b.N)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := repo.WithWriteLock(func(l *LockedMarkdownFileRepository) error {
				return l.RemoveFileIfUnreferenced(hashes[i])
			})
			benchMarkdownRemovedSink = err == nil
			if err != nil {
				b.Fatalf("RemoveFileIfUnreferenced: %v", err)
			}
		}
	})
}

func BenchmarkMarkdownFilesCleanupNewFile(b *testing.B) {
	repo, db := benchNewMarkdownRepo(b)
	prefix := benchMarkdownPrefix()
	hashes := benchSeedMarkdownOrphans(b, repo, db, prefix, 200, b.N)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := repo.WithWriteLock(func(l *LockedMarkdownFileRepository) error {
			return l.CleanupNewFile(hashes[i])
		})
		benchMarkdownRemovedSink = err == nil
		if err != nil {
			b.Fatalf("CleanupNewFile: %v", err)
		}
	}
}

func BenchmarkMarkdownFilesCreateDuplicate(b *testing.B) {
	repo, db := benchNewMarkdownRepo(b)
	prefix := benchMarkdownPrefix()
	benchSeedMarkdownTx(b, repo, db, prefix, 200)
	sharedContent := prefix + "seed 0"
	sharedHash := benchMarkdownHash(sharedContent)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		id, err := repo.Create(sharedHash, sharedContent)
		if err != nil {
			b.Fatalf("Create duplicate: %v", err)
		}
		if id <= 0 {
			b.Fatalf("Create duplicate: id = %d, ожидается > 0", id)
		}
		benchMarkdownIDSink = id
	}
}

func BenchmarkMarkdownFilesUpdateSameContent(b *testing.B) {
	repo, db := benchNewMarkdownRepo(b)
	prefix := benchMarkdownPrefix()
	seed := benchSeedMarkdownTx(b, repo, db, prefix, 200)
	targetID := seed.ids[0]
	content := prefix + "seed 0"

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		updated, err := repo.Update(targetID, content)
		if err != nil {
			b.Fatalf("Update same content: %v", err)
		}
		if !updated {
			b.Fatalf("Update same content: updated=false")
		}
		benchMarkdownUpdatedSink = updated
	}
}

func BenchmarkMarkdownFilesGetByIDRepair(b *testing.B) {
	repo, db := benchNewMarkdownRepo(b)
	prefix := benchMarkdownPrefix()
	ids := benchSeedMarkdownRepairs(b, repo, db, prefix, 200, b.N)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		file, err := repo.GetByID(ids[i])
		if err != nil {
			b.Fatalf("GetByID repair: %v", err)
		}
		benchMarkdownFileSink = file
	}
}
