package announcements

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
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

func (s *AnnouncementService) List() ([]model.Announcement, error) {
	return s.repo.List()
}

type AnnouncementWithContent struct {
	Announcement model.Announcement
	Content      *string
}

func (s *AnnouncementService) ListWithContent() ([]AnnouncementWithContent, error) {
	items, err := s.repo.List()
	if err != nil {
		return nil, err
	}
	out := make([]AnnouncementWithContent, len(items))
	if len(items) == 0 {
		return out, nil
	}
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.MarkdownFileID)
	}
	contents, err := s.markdown.GetContentsByIDs(ids)
	if err != nil {
		return nil, fmt.Errorf("list announcement contents: %w", err)
	}
	for i, item := range items {
		var content *string
		if value, ok := contents[item.MarkdownFileID]; ok {
			v := value
			content = &v
		}
		out[i] = AnnouncementWithContent{Announcement: item, Content: content}
	}
	return out, nil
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

	var result model.Announcement
	err := s.markdown.WithWriteLock(func(lm *markrepo.LockedMarkdownFileRepository) error {
		return s.repo.WithTx(func(tx *sql.Tx) error {
			id, err := s.repo.CreateTx(tx, in)
			if err != nil {
				if errors.Is(err, repo.ErrMarkdownFileNotFound) {
					return fmt.Errorf("%w: unknown markdown file %d", ErrInvalidInput, in.MarkdownFileID)
				}
				return fmt.Errorf("create announcement: %w", err)
			}
			a, err := s.repo.GetByIDTx(tx, id)
			if err != nil {
				return fmt.Errorf("get created announcement %d: %w", id, err)
			}
			result = *a
			return nil
		})
	})
	if err != nil {
		return model.Announcement{}, err
	}
	return result, nil
}

func (s *AnnouncementService) CreateWithMarkdownContent(title, description, content string) (model.Announcement, error) {
	if strings.TrimSpace(title) == "" {
		return model.Announcement{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	hash := sha256Hex(content)
	var result model.Announcement
	err := s.markdown.WithWriteLock(func(lm *markrepo.LockedMarkdownFileRepository) error {
		created := false
		var txErr error
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					if created {
						_ = lm.CleanupNewFile(hash)
					}
					panic(rec)
				}
			}()
			txErr = s.repo.WithTx(func(tx *sql.Tx) error {
				markdownID, err := lm.CreateTx(tx, hash, content, &created)
				if err != nil {
					return fmt.Errorf("create markdown file: %w", err)
				}
				announcementID, err := s.repo.CreateTx(tx, model.CreateAnnouncementInput{
					Title:          title,
					Description:    description,
					MarkdownFileID: markdownID,
				})
				if err != nil {
					if errors.Is(err, repo.ErrMarkdownFileNotFound) {
						return fmt.Errorf("%w: unknown markdown file %d", ErrInvalidInput, markdownID)
					}
					return fmt.Errorf("create announcement: %w", err)
				}
				a, err := s.repo.GetByIDTx(tx, announcementID)
				if err != nil {
					return fmt.Errorf("get created announcement %d: %w", announcementID, err)
				}
				result = *a
				return nil
			})
		}()
		if txErr != nil {
			if created {
				if cleanupErr := lm.CleanupNewFile(hash); cleanupErr != nil {
					return fmt.Errorf("create announcement with markdown: %w", errors.Join(txErr, cleanupErr))
				}
			}
			return txErr
		}
		return nil
	})
	if err != nil {
		return model.Announcement{}, err
	}
	return result, nil
}

func (s *AnnouncementService) Update(id int64, in model.UpdateAnnouncementInput) (model.Announcement, error) {
	if in.Title != nil && strings.TrimSpace(*in.Title) == "" {
		return model.Announcement{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	var result model.Announcement
	err := s.markdown.WithWriteLock(func(lm *markrepo.LockedMarkdownFileRepository) error {
		return s.repo.WithTx(func(tx *sql.Tx) error {
			updated, err := s.repo.UpdateTx(tx, id, in)
			switch {
			case errors.Is(err, repo.ErrNoUpdateFields):
				return ErrInvalidInput
			case errors.Is(err, repo.ErrMarkdownFileNotFound):
				var markdownID int64
				if in.MarkdownFileID != nil {
					markdownID = *in.MarkdownFileID
				}
				return fmt.Errorf("%w: unknown markdown file %d", ErrInvalidInput, markdownID)
			case err != nil:
				return fmt.Errorf("update announcement %d: %w", id, err)
			case !updated:
				return ErrNotFound
			}
			a, err := s.repo.GetByIDTx(tx, id)
			if err != nil {
				return fmt.Errorf("get updated announcement %d: %w", id, err)
			}
			result = *a
			return nil
		})
	})
	if err != nil {
		return model.Announcement{}, err
	}
	return result, nil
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

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
