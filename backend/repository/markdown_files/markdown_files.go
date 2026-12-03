// Package markdown_files предоставляет доступ к данным markdown-файлов:
// строкам таблицы markdown_files и файлам на диске в каталоге данных.
package markdown_files

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	model "backend/model/markdown_files"
)

// Имена колонок таблицы markdown_files, используемые в запросах.
const (
	colID       = "id"
	colFileHash = "file_hash"
)

// MarkdownFileRepository обеспечивает операции над таблицей markdown_files
// и связанными файлами на диске.
type MarkdownFileRepository struct {
	db  *sql.DB
	dir string
}

// New возвращает новый MarkdownFileRepository, работающий через предоставленное
// соединение с БД и записывающий содержимое в каталог dir.
func New(db *sql.DB, dir string) *MarkdownFileRepository {
	return &MarkdownFileRepository{db: db, dir: dir}
}

// Create записывает содержимое в файл <fileHash>.md в каталоге данных и
// вставляет строку (file_hash) в таблицу markdown_files. Возвращает id.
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

// GetByID возвращает markdown-файл по идентификатору: строку БД и содержимое,
// прочитанное с диска. Если строка не найдена, возвращается ошибка, оборачивающая
// sql.ErrNoRows — вызов решает, как её обработать.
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

// Update перезаписывает содержимое существующего markdown-файла в тот же файл,
// имя которого задано сохранённым в строке хешем. Возвращает false, если строка
// с таким id не найдена. Хеш при обновлении не пересчитывается.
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

// Exists проверяет, что строка markdown_files с указанным id существует.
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

// filePath собирает путь к файлу markdown по его хешу.
func (r *MarkdownFileRepository) filePath(fileHash string) string {
	return filepath.Join(r.dir, fileHash+".md")
}

// writeFile защитно создаёт каталог данных и записывает содержимое в файл <hash>.md.
func (r *MarkdownFileRepository) writeFile(fileHash, content string) error {
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return fmt.Errorf("create data dir %q: %w", r.dir, err)
	}
	if err := os.WriteFile(r.filePath(fileHash), []byte(content), 0o644); err != nil {
		return fmt.Errorf("write markdown file %q: %w", fileHash, err)
	}
	return nil
}

// readFile читает содержимое файла <hash>.md из каталога данных.
func (r *MarkdownFileRepository) readFile(fileHash string) (string, error) {
	data, err := os.ReadFile(r.filePath(fileHash))
	if err != nil {
		return "", fmt.Errorf("read markdown file %q: %w", fileHash, err)
	}
	return string(data), nil
}
