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

var (
	ErrNotFound     = errors.New("markdown_files: not found")
	ErrInvalidInput = errors.New("markdown_files: invalid input")
	ErrConflict     = errors.New("markdown_files: conflict")
)

type MarkdownFileService struct {
	repo *repo.MarkdownFileRepository
}

func New(r *repo.MarkdownFileRepository) *MarkdownFileService {
	return &MarkdownFileService{repo: r}
}

func (s *MarkdownFileService) Create(in model.CreateMarkdownFileInput) (model.MarkdownFile, error) {
	if err := validateContent(in.Content); err != nil {
		return model.MarkdownFile{}, err
	}
	hash := sha256Hex(in.Content)
	id, err := s.repo.Create(hash, in.Content)
	if err != nil {
		return model.MarkdownFile{}, fmt.Errorf("create markdown file: %w", mapConflict(err))
	}
	return model.MarkdownFile{ID: id, FileHash: hash, Content: in.Content}, nil
}

func (s *MarkdownFileService) GetByID(id int64) (model.MarkdownFile, error) {
	m, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.MarkdownFile{}, ErrNotFound
		}
		return model.MarkdownFile{}, fmt.Errorf("get markdown file by id %d: %w", id, mapConflict(err))
	}
	return *m, nil
}

func (s *MarkdownFileService) Update(id int64, in model.UpdateMarkdownFileInput) (model.MarkdownFile, error) {
	if err := validateContent(in.Content); err != nil {
		return model.MarkdownFile{}, err
	}
	newHash := sha256Hex(in.Content)
	found, err := s.repo.Update(id, in.Content)
	if err != nil {
		return model.MarkdownFile{}, fmt.Errorf("update markdown file %d: %w", id, mapConflict(err))
	}
	if !found {
		return model.MarkdownFile{}, ErrNotFound
	}
	return model.MarkdownFile{ID: id, FileHash: newHash, Content: in.Content}, nil
}

func validateContent(content string) error {
	if len(content) > model.MaxContentBytes {
		return fmt.Errorf("%w: содержимое превышает допустимый размер %d байт", ErrInvalidInput, model.MaxContentBytes)
	}
	return nil
}

func mapConflict(err error) error {
	if errors.Is(err, repo.ErrConflict) {
		return fmt.Errorf("%w: %v", ErrConflict, err)
	}
	return err
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
