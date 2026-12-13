package announcements

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	model "backend/model/announcements"
	repo "backend/repository/announcements"
	markrepo "backend/repository/markdown_files"
)

var (
	ErrNotFound     = errors.New("announcements: not found")
	ErrInvalidInput = errors.New("announcements: invalid input")
)

type AnnouncementService struct {
	repo     *repo.AnnouncementRepository
	markdown *markrepo.MarkdownFileRepository
}

func New(r *repo.AnnouncementRepository, markdown *markrepo.MarkdownFileRepository) *AnnouncementService {
	return &AnnouncementService{repo: r, markdown: markdown}
}

func (s *AnnouncementService) ensureMarkdownExists(markdownFileID int64) error {
	exists, err := s.markdown.Exists(markdownFileID)
	if err != nil {
		return fmt.Errorf("check markdown file %d: %w", markdownFileID, err)
	}
	if !exists {
		return fmt.Errorf("%w: unknown markdown file %d", ErrInvalidInput, markdownFileID)
	}
	return nil
}

func (s *AnnouncementService) List() ([]model.Announcement, error) {
	return s.repo.List()
}

func (s *AnnouncementService) GetByID(id int64) (model.Announcement, error) {
	a, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Announcement{}, ErrNotFound
		}
		return model.Announcement{}, fmt.Errorf("get announcement by id %d: %w", id, err)
	}
	return *a, nil
}

func (s *AnnouncementService) Create(in model.CreateAnnouncementInput) (model.Announcement, error) {
	if strings.TrimSpace(in.Title) == "" {
		return model.Announcement{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if err := s.ensureMarkdownExists(in.MarkdownFileID); err != nil {
		return model.Announcement{}, err
	}

	id, err := s.repo.Create(in)
	if err != nil {
		return model.Announcement{}, fmt.Errorf("create announcement: %w", err)
	}
	return s.GetByID(id)
}

func (s *AnnouncementService) Update(id int64, in model.UpdateAnnouncementInput) (model.Announcement, error) {
	if in.Title != nil && strings.TrimSpace(*in.Title) == "" {
		return model.Announcement{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if in.MarkdownFileID != nil {
		if err := s.ensureMarkdownExists(*in.MarkdownFileID); err != nil {
			return model.Announcement{}, err
		}
	}

	updated, err := s.repo.Update(id, in)
	switch {
	case errors.Is(err, repo.ErrNoUpdateFields):
		return model.Announcement{}, ErrInvalidInput
	case err != nil:
		return model.Announcement{}, fmt.Errorf("update announcement %d: %w", id, err)
	case !updated:
		return model.Announcement{}, ErrNotFound
	}
	return s.GetByID(id)
}

func (s *AnnouncementService) Delete(id int64) error {
	ok, err := s.repo.Delete(id)
	if err != nil {
		return fmt.Errorf("delete announcement %d: %w", id, err)
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}
