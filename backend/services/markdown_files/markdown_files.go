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
)

type MarkdownFileService struct {
	repo *repo.MarkdownFileRepository
}

func New(r *repo.MarkdownFileRepository) *MarkdownFileService {
	return &MarkdownFileService{repo: r}
}

func (s *MarkdownFileService) Create(in model.CreateMarkdownFileInput) (model.MarkdownFile, error) {
	hash := sha256Hex(in.Content)
	id, err := s.repo.Create(hash, in.Content)
	if err != nil {
		return model.MarkdownFile{}, fmt.Errorf("create markdown file: %w", err)
	}
	return model.MarkdownFile{ID: id, FileHash: hash, Content: in.Content}, nil
}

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

func (s *MarkdownFileService) Update(id int64, in model.UpdateMarkdownFileInput) (model.MarkdownFile, error) {
	newHash := sha256Hex(in.Content)
	found, err := s.repo.Update(id, in.Content)
	if err != nil {
		return model.MarkdownFile{}, fmt.Errorf("update markdown file %d: %w", id, err)
	}
	if !found {
		return model.MarkdownFile{}, ErrNotFound
	}
	return model.MarkdownFile{ID: id, FileHash: newHash, Content: in.Content}, nil
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
