package markdown_files

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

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
	return &MarkdownFileRepository{db: db, dir: dir}
}

func (r *MarkdownFileRepository) Create(fileHash, content string) (int64, error) {
	if err := r.writeFile(fileHash, content); err != nil {
		return 0, err
	}
	res, err := r.db.Exec("INSERT INTO markdown_files ("+colFileHash+") VALUES (?)", fileHash)
	if err != nil {
		return 0, fmt.Errorf("insert markdown file: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("insert markdown file: %w", err)
	}
	return id, nil
}

func (r *MarkdownFileRepository) GetByID(id int64) (*model.MarkdownFile, error) {
	var (
		gotID    int64
		fileHash string
	)
	err := r.db.QueryRow(
		"SELECT "+colID+", "+colFileHash+" FROM markdown_files WHERE "+colID+" = ?", id,
	).Scan(&gotID, &fileHash)
	if err != nil {
		return nil, fmt.Errorf("get markdown file by id %d: %w", id, err)
	}
	content, err := r.readFile(fileHash)
	if err != nil {
		return nil, err
	}
	return &model.MarkdownFile{ID: gotID, FileHash: fileHash, Content: content}, nil
}

func (r *MarkdownFileRepository) Update(id int64, content string) (bool, error) {
	var fileHash string
	err := r.db.QueryRow(
		"SELECT "+colFileHash+" FROM markdown_files WHERE "+colID+" = ?", id,
	).Scan(&fileHash)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, fmt.Errorf("get markdown file by id %d: %w", id, err)
	}
	if err := r.writeFile(fileHash, content); err != nil {
		return false, err
	}
	return true, nil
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

func (r *MarkdownFileRepository) filePath(fileHash string) string {
	return filepath.Join(r.dir, fileHash+".md")
}

func (r *MarkdownFileRepository) writeFile(fileHash, content string) error {
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return fmt.Errorf("create data dir %q: %w", r.dir, err)
	}
	if err := os.WriteFile(r.filePath(fileHash), []byte(content), 0o644); err != nil {
		return fmt.Errorf("write markdown file %q: %w", fileHash, err)
	}
	return nil
}

func (r *MarkdownFileRepository) readFile(fileHash string) (string, error) {
	data, err := os.ReadFile(r.filePath(fileHash))
	if err != nil {
		return "", fmt.Errorf("read markdown file %q: %w", fileHash, err)
	}
	return string(data), nil
}
