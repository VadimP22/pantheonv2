package projects

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	model "backend/model/projects"
	repo "backend/repository/projects"
)

var (
	// ErrNotFound — проект не найден.
	ErrNotFound = errors.New("projects: not found")
	// ErrInvalidInput — некорректные входные данные.
	ErrInvalidInput = errors.New("projects: invalid input")
)

// ProjectsService — сервис проектов.
type ProjectsService struct {
	repo *repo.ProjectsRepository
}

// New создаёт сервис проектов.
func New(r *repo.ProjectsRepository) *ProjectsService {
	return &ProjectsService{repo: r}
}

// Create создаёт проект после валидации.
func (s *ProjectsService) Create(in model.CreateProjectInput) (model.Project, error) {
	if in.Name == "" {
		return model.Project{}, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if in.Priority < 1 || in.Priority > 3 {
		return model.Project{}, fmt.Errorf("%w: priority must be 1..3", ErrInvalidInput)
	}
	m := model.CreateProjectInput{
		Name:        in.Name,
		Description: in.Description,
		IconID:      in.IconID,
		Priority:    in.Priority,
	}
	if err := s.repo.Create(&m); err != nil {
		return model.Project{}, fmt.Errorf("create project: %w", err)
	}
	return model.Project{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		IconID:      m.IconID,
		Priority:    m.Priority,
		UpdatedAt:   m.UpdatedAt,
	}, nil
}

// GetByID возвращает проект по идентификатору.
func (s *ProjectsService) GetByID(id int64) (model.Project, error) {
	p, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Project{}, ErrNotFound
		}
		return model.Project{}, fmt.Errorf("get project by id %d: %w", id, err)
	}
	return *p, nil
}

// ListPaged возвращает страницу проектов; непустой query фильтрует по имени.
func (s *ProjectsService) ListPaged(limit, offset int, query string) ([]*model.Project, error) {
	return s.repo.ListPaged(limit, offset, normalizeQuery(query))
}

// Count возвращает общее число проектов с учётом того же фильтра по имени.
func (s *ProjectsService) Count(query string) (int64, error) {
	return s.repo.Count(normalizeQuery(query))
}

// normalizeQuery приводит query к единому виду для ListPaged и Count.
func normalizeQuery(query string) string {
	return strings.TrimSpace(query)
}

// LinkTask связывает задачу с проектом.
func (s *ProjectsService) LinkTask(projectID, taskID int64) error {
	err := s.repo.LinkTask(projectID, taskID)
	if err != nil {
		text := err.Error()
		for {
			if text == "" {
				break
			}
			if contains(text, "UNIQUE constraint failed") {
				return ErrInvalidInput
			}
			u := errors.Unwrap(err)
			if u == nil {
				break
			}
			text = u.Error()
		}
		return fmt.Errorf("link task: %w", err)
	}
	return nil
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
