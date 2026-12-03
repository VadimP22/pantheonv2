// Package markdown_files реализует сервисный слой для markdown-файлов.
package markdown_files

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	model "backend/model/markdown_files"
	repo "backend/repository/markdown_files"
)

// Ошибки уровня сервиса.
var (
	// ErrNotFound возвращается, когда markdown-файл не найден.
	ErrNotFound = errors.New("markdown_files: not found")
	// ErrInvalidInput возвращается при невалидных данных.
	ErrInvalidInput = errors.New("markdown_files: invalid input")
)

// MarkdownFileService обеспечивает операции над markdown-файлами.
type MarkdownFileService struct {
	repo *repo.MarkdownFileRepository
}

// New возвращает новый MarkdownFileService поверх предоставленного репозитория.
func New(r *repo.MarkdownFileRepository) *MarkdownFileService {
	return &MarkdownFileService{repo: r}
}

// Create создаёт markdown-файл: вычисляет sha256 содержимого, записывает файл и
// вставляет строку. Хеш вычисляется только здесь, при создании.
func (s *MarkdownFileService) Create(in model.CreateMarkdownFileInput) (model.MarkdownFile, error) {
	hash := sha256Hex(in.Content)
	id, err := s.repo.Create(hash, in.Content)
	if err != nil {
		return model.MarkdownFile{}, fmt.Errorf("create markdown file: %w", err)
	}
	return model.MarkdownFile{ID: id, FileHash: hash, Content: in.Content}, nil
}

// GetByID возвращает markdown-файл по идентификатору.
// Если запись не найдена, возвращается ErrNotFound.
func (s *MarkdownFileService) GetByID(id int64) (model.MarkdownFile, error) {
	m, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.MarkdownFile{}, ErrNotFound
		}
		return model.MarkdownFile{}, fmt.Errorf("get markdown file by id %d: %w", id, err)
	}
	return *m, nil
}

// Update перезаписывает содержимое markdown-файла в тот же файл.
// Если запись не найдена, возвращается ErrNotFound; хеш не пересчитывается.
func (s *MarkdownFileService) Update(id int64, in model.UpdateMarkdownFileInput) (model.MarkdownFile, error) {
	found, err := s.repo.Update(id, in.Content)
	if err != nil {
		return model.MarkdownFile{}, fmt.Errorf("update markdown file %d: %w", id, err)
	}
	if !found {
		return model.MarkdownFile{}, ErrNotFound
	}
	return model.MarkdownFile{ID: id, Content: in.Content}, nil
}

// sha256Hex возвращает sha256-хеш строки в виде lowercase hex.
func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
