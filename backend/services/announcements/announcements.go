package announcements

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"

	model "backend/model/announcements"
	markmodel "backend/model/markdown_files"
	repo "backend/repository/announcements"
	markrepo "backend/repository/markdown_files"
)

var (
	ErrNotFound     = errors.New("announcements: not found")
	ErrInvalidInput = errors.New("announcements: invalid input")
	ErrConflict     = errors.New("announcements: conflict")
)

type AnnouncementService struct {
	repo     *repo.AnnouncementRepository
	markdown *markrepo.MarkdownFileRepository
}

func New(r *repo.AnnouncementRepository, markdown *markrepo.MarkdownFileRepository) *AnnouncementService {
	return &AnnouncementService{repo: r, markdown: markdown}
}

func (s *AnnouncementService) List() ([]model.Announcement, error) {
	items, err := s.repo.List()
	if err != nil {
		return nil, mapConflict(err)
	}
	return items, nil
}

type AnnouncementWithContent struct {
	Announcement model.Announcement
	Content      *string
}

func (s *AnnouncementService) ListWithContent() ([]AnnouncementWithContent, error) {
	items, err := s.repo.List()
	if err != nil {
		return nil, mapConflict(err)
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
		return nil, fmt.Errorf("list announcement contents: %w", mapConflict(err))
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
		return model.Announcement{}, fmt.Errorf("get announcement by id %d: %w", id, mapConflict(err))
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
		return model.Announcement{}, mapConflict(err)
	}
	return result, nil
}

func (s *AnnouncementService) CreateWithMarkdownContent(title, description, content string) (model.Announcement, error) {
	if strings.TrimSpace(title) == "" {
		return model.Announcement{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if err := validateContent(content); err != nil {
		return model.Announcement{}, err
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
		return model.Announcement{}, mapConflict(err)
	}
	return result, nil
}

func (s *AnnouncementService) Update(id int64, in model.UpdateAnnouncementInput) (model.Announcement, error) {
	if in.Title != nil && strings.TrimSpace(*in.Title) == "" {
		return model.Announcement{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if in.Content != nil && in.MarkdownFileID != nil {
		return model.Announcement{}, fmt.Errorf("%w: content and markdown_file_id are mutually exclusive", ErrInvalidInput)
	}
	if in.Content != nil {
		if err := validateContent(*in.Content); err != nil {
			return model.Announcement{}, err
		}
	}
	if in.Title == nil && in.Description == nil && in.MarkdownFileID == nil && in.Content == nil {
		return model.Announcement{}, ErrInvalidInput
	}

	var result model.Announcement
	err := s.markdown.WithWriteLock(func(lm *markrepo.LockedMarkdownFileRepository) error {
		created := false
		newHash := ""
		var cleanupHash string
		txErr := func() (err error) {
			defer func() {
				if rec := recover(); rec != nil {
					if created {
						_ = lm.CleanupNewFile(newHash)
					}
					panic(rec)
				}
			}()
			return s.repo.WithTx(func(tx *sql.Tx) error {
				cleanupHash = ""
				updateIn := in
				if in.Content != nil {
					newHash = sha256Hex(*in.Content)
					markdownID, err := lm.CreateTx(tx, newHash, *in.Content, &created)
					if err != nil {
						return fmt.Errorf("create markdown file: %w", err)
					}
					updateIn.MarkdownFileID = &markdownID
					updateIn.Content = nil
				}
				updated, hash, err := s.repo.UpdateTx(tx, id, updateIn)
				cleanupHash = hash
				switch {
				case errors.Is(err, repo.ErrNoUpdateFields):
					return ErrInvalidInput
				case errors.Is(err, repo.ErrMarkdownFileNotFound):
					var markdownID int64
					if updateIn.MarkdownFileID != nil {
						markdownID = *updateIn.MarkdownFileID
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
		}()
		if txErr != nil {
			if created {
				if cleanupErr := lm.CleanupNewFile(newHash); cleanupErr != nil {
					return fmt.Errorf("update announcement %d with markdown: %w", id, errors.Join(txErr, cleanupErr))
				}
			}
			return txErr
		}
		if cleanupHash != "" {
			if cleanupErr := lm.RemoveFileIfUnreferenced(cleanupHash); cleanupErr != nil {
				log.Printf("cleanup announcement %d old markdown file %q: %v", id, cleanupHash, cleanupErr)
			}
		}
		return nil
	})
	if err != nil {
		return model.Announcement{}, mapConflict(err)
	}
	return result, nil
}

func (s *AnnouncementService) Delete(id int64) error {
	var deleted bool
	var cleanupHash string
	err := s.markdown.WithWriteLock(func(lm *markrepo.LockedMarkdownFileRepository) error {
		deleted = false
		cleanupHash = ""
		err := s.repo.WithTx(func(tx *sql.Tx) error {
			deleted = false
			cleanupHash = ""
			ok, hash, err := s.repo.DeleteTx(tx, id)
			if err != nil {
				return err
			}
			deleted = ok
			cleanupHash = hash
			return nil
		})
		if err != nil {
			return err
		}
		if deleted && cleanupHash != "" {
			if cleanupErr := lm.RemoveFileIfUnreferenced(cleanupHash); cleanupErr != nil {
				log.Printf("cleanup announcement %d markdown file %q: %v", id, cleanupHash, cleanupErr)
			}
		}
		return nil
	})
	if err != nil {
		return mapConflict(fmt.Errorf("delete announcement %d: %w", id, err))
	}
	if !deleted {
		return ErrNotFound
	}
	return nil
}

func validateContent(content string) error {
	if len(content) > markmodel.MaxContentBytes {
		return fmt.Errorf("%w: содержимое превышает допустимый размер %d байт", ErrInvalidInput, markmodel.MaxContentBytes)
	}
	return nil
}

func mapConflict(err error) error {
	if errors.Is(err, repo.ErrConflict) || errors.Is(err, markrepo.ErrConflict) {
		return fmt.Errorf("%w: %v", ErrConflict, err)
	}
	return err
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
