package markdown_files

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	model "backend/model/markdown_files"
)

const (
	colID       = "id"
	colFileHash = "file_hash"
)

type MarkdownFileRepository struct {
	db  *sql.DB
	dir string
}

func New(db *sql.DB, dir string) *MarkdownFileRepository {
	if err := ConfigureSQLiteConcurrency(db); err != nil {
		log.Printf("configure sqlite concurrency: %v", err)
	}
	return &MarkdownFileRepository{db: db, dir: dir}
}

func (r *MarkdownFileRepository) Create(fileHash, content string) (int64, error) {
	var id int64
	err := r.WithWriteLock(func(l *LockedMarkdownFileRepository) error {
		var (
			created  bool
			resultID int64
			opErr    error
		)
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					if created {
						_ = l.CleanupNewFile(fileHash)
					}
					panic(rec)
				}
			}()
			tx, err := r.db.Begin()
			if err != nil {
				opErr = fmt.Errorf("begin create markdown file: %w", err)
				return
			}
			committed := false
			defer func() {
				if !committed {
					_ = tx.Rollback()
				}
			}()
			createdID, err := l.CreateTx(tx, fileHash, content, &created)
			if err != nil {
				_ = tx.Rollback()
				if created {
					if cleanupErr := l.CleanupNewFile(fileHash); cleanupErr != nil {
						opErr = fmt.Errorf("create markdown file: %w", errors.Join(err, cleanupErr))
						return
					}
				}
				opErr = fmt.Errorf("create markdown file: %w", err)
				return
			}
			if err := tx.Commit(); err != nil {
				_ = tx.Rollback()
				if created {
					if cleanupErr := l.CleanupNewFile(fileHash); cleanupErr != nil {
						opErr = fmt.Errorf("commit create markdown file: %w", errors.Join(err, cleanupErr))
						return
					}
				}
				opErr = fmt.Errorf("commit create markdown file: %w", err)
				return
			}
			committed = true
			resultID = createdID
		}()
		if opErr != nil {
			return opErr
		}
		id = resultID
		return nil
	})
	return id, err
}

func (r *MarkdownFileRepository) GetContentsByIDs(ids []int64) (map[int64]string, error) {
	out := make(map[int64]string)
	unique := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id < 1 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return out, nil
	}

	placeholders := make([]string, len(unique))
	args := make([]any, len(unique))
	for i, id := range unique {
		placeholders[i] = "?"
		args[i] = id
	}
	query := "SELECT " + colID + ", " + colFileHash + " FROM markdown_files WHERE " +
		colID + " IN (" + strings.Join(placeholders, ", ") + ")"
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("get markdown files by ids: %w", err)
	}

	byHash := make(map[string][]int64)
	for rows.Next() {
		var id int64
		var fileHash string
		if err := rows.Scan(&id, &fileHash); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan markdown file by id: %w", err)
		}
		byHash[fileHash] = append(byHash[fileHash], id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, fmt.Errorf("iterate markdown files by ids: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close markdown files rows: %w", err)
	}

	for fileHash, hashIDs := range byHash {
		content, readErr := r.readFile(fileHash)
		if readErr != nil {
			continue
		}
		if sha256Hex(content) == fileHash {
			for _, id := range hashIDs {
				out[id] = content
			}
			continue
		}
		for _, id := range hashIDs {
			file, repairErr := r.GetByID(id)
			if repairErr == nil && file != nil {
				out[id] = file.Content
			}
		}
	}
	return out, nil
}

func (r *MarkdownFileRepository) GetByID(id int64) (*model.MarkdownFile, error) {
	gotID, fileHash, content, err := r.readState(id)
	if err != nil {
		return nil, err
	}
	if sha256Hex(content) == fileHash {
		return &model.MarkdownFile{ID: gotID, FileHash: fileHash, Content: content}, nil
	}

	var repaired model.MarkdownFile
	var (
		repairCreated bool
		repairHash    string
	)
	err = r.WithWriteLock(func(l *LockedMarkdownFileRepository) error {
		defer func() {
			if rec := recover(); rec != nil {
				if repairCreated {
					_ = l.CleanupNewFile(repairHash)
				}
				panic(rec)
			}
		}()
		return r.repairLegacyLocked(l, id, &repaired, &repairCreated, &repairHash)
	})
	if err != nil {
		return nil, err
	}
	return &repaired, nil
}

func (r *MarkdownFileRepository) readState(id int64) (int64, string, string, error) {
	var (
		gotID    int64
		fileHash string
	)
	err := r.db.QueryRow(
		"SELECT "+colID+", "+colFileHash+" FROM markdown_files WHERE "+colID+" = ?", id,
	).Scan(&gotID, &fileHash)
	if err != nil {
		return 0, "", "", fmt.Errorf("get markdown file by id %d: %w", id, err)
	}
	content, err := r.readFile(fileHash)
	if err != nil {
		return 0, "", "", err
	}
	return gotID, fileHash, content, nil
}

func (r *MarkdownFileRepository) repairLegacyLocked(
	l *LockedMarkdownFileRepository,
	id int64,
	result *model.MarkdownFile,
	created *bool,
	cleanupHash *string,
) error {
	const maxAttempts = 3
	for attempt := 0; attempt < maxAttempts; attempt++ {
		gotID, fileHash, content, err := r.readState(id)
		if err != nil {
			return err
		}
		actualHash := sha256Hex(content)
		if actualHash == fileHash {
			if created != nil {
				*created = false
			}
			*result = model.MarkdownFile{ID: gotID, FileHash: fileHash, Content: content}
			return nil
		}

		isCreated, err := l.ensureFile(actualHash, content)
		if err != nil {
			return fmt.Errorf("repair markdown file %d: %w", id, err)
		}
		if created != nil {
			*created = isCreated
		}
		if cleanupHash != nil {
			*cleanupHash = actualHash
		}
		updated, err := r.updateFileHashIfCurrent(id, fileHash, actualHash)
		if err != nil || !updated {
			if isCreated {
				if cleanupErr := l.CleanupNewFile(actualHash); cleanupErr != nil {
					if err != nil {
						return fmt.Errorf("repair markdown file %d: %w", id, errors.Join(err, cleanupErr))
					}
					return fmt.Errorf("repair markdown file %d cleanup: %w", id, cleanupErr)
				}
			}
			if created != nil {
				*created = false
			}
			if err != nil {
				return err
			}
			continue
		}
		if created != nil {
			*created = false
		}
		*result = model.MarkdownFile{ID: gotID, FileHash: actualHash, Content: content}
		return nil
	}
	return fmt.Errorf("repair markdown file %d: concurrent modification", id)
}

func (r *MarkdownFileRepository) updateFileHashIfCurrent(id int64, oldHash, newHash string) (bool, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return false, fmt.Errorf("begin repair markdown file %d: %w", id, err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	res, err := tx.Exec(
		"UPDATE markdown_files SET "+colFileHash+" = ? WHERE "+colID+" = ? AND "+colFileHash+" = ?",
		newHash, id, oldHash,
	)
	if err != nil {
		return false, fmt.Errorf("update markdown file %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("update markdown file %d rows affected: %w", id, err)
	}
	if n == 0 {
		return false, nil
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit update markdown file %d: %w", id, err)
	}
	committed = true
	return true, nil
}

func (r *MarkdownFileRepository) Update(id int64, content string) (bool, error) {
	var updated bool
	newHash := sha256Hex(content)
	err := r.WithWriteLock(func(l *LockedMarkdownFileRepository) error {
		var (
			opUpdated bool
			opErr     error
			created   bool
		)
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					if created {
						_ = l.CleanupNewFile(newHash)
					}
					panic(rec)
				}
			}()
			tx, err := r.db.Begin()
			if err != nil {
				opErr = fmt.Errorf("begin update markdown file %d: %w", id, err)
				return
			}
			committed := false
			defer func() {
				if !committed {
					_ = tx.Rollback()
				}
			}()
			ok, _, err := l.UpdateTx(tx, id, content, &created)
			if err != nil {
				_ = tx.Rollback()
				if created {
					if cleanupErr := l.CleanupNewFile(newHash); cleanupErr != nil {
						opErr = fmt.Errorf("update markdown file %d: %w", id, errors.Join(err, cleanupErr))
						return
					}
				}
				opErr = fmt.Errorf("update markdown file %d: %w", id, err)
				return
			}
			if !ok {
				_ = tx.Rollback()
				if created {
					if cleanupErr := l.CleanupNewFile(newHash); cleanupErr != nil {
						opErr = fmt.Errorf("update markdown file %d: %w", id, cleanupErr)
						return
					}
				}
				return
			}
			if err := tx.Commit(); err != nil {
				_ = tx.Rollback()
				if created {
					if cleanupErr := l.CleanupNewFile(newHash); cleanupErr != nil {
						opErr = fmt.Errorf("commit update markdown file %d: %w", id, errors.Join(err, cleanupErr))
						return
					}
				}
				opErr = fmt.Errorf("commit update markdown file %d: %w", id, err)
				return
			}
			committed = true
			opUpdated = true
		}()
		if opErr != nil {
			return opErr
		}
		updated = opUpdated
		return nil
	})
	return updated, err
}

func (r *MarkdownFileRepository) Exists(id int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM markdown_files WHERE "+colID+" = ?)", id,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check markdown file exists id=%d: %w", id, err)
	}
	return exists, nil
}

func (l *LockedMarkdownFileRepository) CreateTx(tx *sql.Tx, fileHash, content string, created *bool) (int64, error) {
	if sha256Hex(content) != fileHash {
		return 0, fmt.Errorf("markdown file hash mismatch: content does not match %q", fileHash)
	}
	isCreated, err := l.ensureFile(fileHash, content)
	if err != nil {
		return 0, err
	}
	if created != nil {
		*created = isCreated
	}
	res, err := tx.Exec("INSERT INTO markdown_files ("+colFileHash+") VALUES (?)", fileHash)
	if err != nil {
		return 0, fmt.Errorf("insert markdown file: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("insert markdown file: %w", err)
	}
	return id, nil
}

func (l *LockedMarkdownFileRepository) UpdateTx(tx *sql.Tx, id int64, content string, created *bool) (bool, string, error) {
	newHash := sha256Hex(content)
	res, err := tx.Exec(
		"UPDATE markdown_files SET "+colFileHash+" = ? WHERE "+colID+" = ?",
		newHash, id,
	)
	if err != nil {
		return false, "", fmt.Errorf("update markdown file %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, "", fmt.Errorf("update markdown file %d rows affected: %w", id, err)
	}
	if n == 0 {
		return false, "", nil
	}
	isCreated, err := l.ensureFile(newHash, content)
	if err != nil {
		return false, newHash, err
	}
	if created != nil {
		*created = isCreated
	}
	return true, newHash, nil
}

func (l *LockedMarkdownFileRepository) CleanupNewFile(fileHash string) error {
	var exists bool
	if err := l.repo.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM markdown_files WHERE "+colFileHash+" = ?)", fileHash,
	).Scan(&exists); err != nil {
		return fmt.Errorf("check markdown file references %q: %w", fileHash, err)
	}
	if exists {
		return nil
	}
	if err := os.Remove(l.repo.filePath(fileHash)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove markdown file %q: %w", fileHash, err)
	}
	return nil
}

func (l *LockedMarkdownFileRepository) ensureFile(fileHash, content string) (bool, error) {
	if sha256Hex(content) != fileHash {
		return false, fmt.Errorf("markdown file hash mismatch: content does not match %q", fileHash)
	}
	r := l.repo
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return false, fmt.Errorf("create data dir %q: %w", r.dir, err)
	}
	path := r.filePath(fileHash)
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		if string(data) == content {
			return false, nil
		}
		if sha256Hex(string(data)) == fileHash {
			return false, fmt.Errorf("markdown file %q content collision", fileHash)
		}
		if err := r.writeFileAtomic(fileHash, content); err != nil {
			return false, err
		}
		return false, nil
	case !errors.Is(err, os.ErrNotExist):
		return false, fmt.Errorf("read markdown file %q: %w", fileHash, err)
	}

	if err := r.writeFileAtomic(fileHash, content); err != nil {
		return false, err
	}
	return true, nil
}

func (r *MarkdownFileRepository) writeFileAtomic(fileHash, content string) error {
	tmp, err := os.CreateTemp(r.dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp markdown file %q: %w", fileHash, err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write markdown file %q: %w", fileHash, err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync markdown file %q: %w", fileHash, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close markdown file %q: %w", fileHash, err)
	}
	if err := os.Chmod(tmpPath, 0o644); err != nil {
		return fmt.Errorf("chmod markdown file %q: %w", fileHash, err)
	}
	if err := os.Rename(tmpPath, r.filePath(fileHash)); err != nil {
		return fmt.Errorf("write markdown file %q: %w", fileHash, err)
	}
	cleanup = false
	return nil
}

func (r *MarkdownFileRepository) filePath(fileHash string) string {
	return filepath.Join(r.dir, fileHash+".md")
}

func (r *MarkdownFileRepository) readFile(fileHash string) (string, error) {
	data, err := os.ReadFile(r.filePath(fileHash))
	if err != nil {
		return "", fmt.Errorf("read markdown file %q: %w", fileHash, err)
	}
	return string(data), nil
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
