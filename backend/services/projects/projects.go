package projects

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	model "backend/model/projects"
	repo "backend/repository/projects"
)

var (
	ErrNotFound     = errors.New("projects: not found")
	ErrInvalidInput = errors.New("projects: invalid input")
	ErrConflict     = errors.New("projects: conflict")
)

type projectsRepository interface {
	CreateWithVersion(*model.CreateProjectInput) (string, error)
	GetByIDWithVersion(int64) (*model.Project, string, error)
	ListPaged(int, int, string) ([]*model.Project, error)
	ListPagedWithTotal(int, int, string) ([]*model.Project, int64, error)
	Count(string) (int64, error)
	Search(string) ([]*model.Project, error)
	Update(int64, model.UpdateProjectInput) (bool, error)
	Save(int64, model.UpdateProjectInput, *[]int64, string) (*model.Project, string, error)
	ReplaceTasks(int64, []int64) error
	LinkTask(int64, int64) error
	Delete(int64) (bool, error)
}

type ProjectsService struct {
	repo projectsRepository
}

func New(r *repo.ProjectsRepository) *ProjectsService {
	return &ProjectsService{repo: r}
}

func (s *ProjectsService) CreateWithVersion(in model.CreateProjectInput) (model.Project, string, error) {
	if strings.TrimSpace(in.Name) == "" {
		return model.Project{}, "", fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if in.Priority < 1 || in.Priority > 3 {
		return model.Project{}, "", fmt.Errorf("%w: priority must be 1..3", ErrInvalidInput)
	}
	m := model.CreateProjectInput{
		Name:        in.Name,
		Description: in.Description,
		IconID:      in.IconID,
		Priority:    in.Priority,
	}
	version, err := s.repo.CreateWithVersion(&m)
	if err != nil {
		if errors.Is(err, repo.ErrConcurrentUpdate) || errors.Is(err, repo.ErrVersionConflict) {
			return model.Project{}, "", fmt.Errorf("%w: %w", ErrConflict, err)
		}
		return model.Project{}, "", fmt.Errorf("create project: %w", err)
	}
	return model.Project{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		IconID:      m.IconID,
		Priority:    m.Priority,
		UpdatedAt:   m.UpdatedAt,
	}, version, nil
}

func (s *ProjectsService) Create(in model.CreateProjectInput) (model.Project, error) {
	project, _, err := s.CreateWithVersion(in)
	return project, err
}

func (s *ProjectsService) GetByIDWithVersion(id int64) (model.Project, string, error) {
	p, version, err := s.repo.GetByIDWithVersion(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Project{}, "", ErrNotFound
		}
		if errors.Is(err, repo.ErrVersionConflict) || errors.Is(err, repo.ErrConcurrentUpdate) {
			return model.Project{}, "", fmt.Errorf("%w: %w", ErrConflict, err)
		}
		return model.Project{}, "", fmt.Errorf("get project by id %d with version: %w", id, err)
	}
	return *p, version, nil
}

func (s *ProjectsService) GetByID(id int64) (model.Project, error) {
	p, _, err := s.GetByIDWithVersion(id)
	return p, err
}

func mapRepoConflict(err error) error {
	if errors.Is(err, repo.ErrVersionConflict) || errors.Is(err, repo.ErrConcurrentUpdate) {
		return fmt.Errorf("%w: %w", ErrConflict, err)
	}
	return err
}

func (s *ProjectsService) ListPaged(limit, offset int, query string) ([]*model.Project, error) {
	items, err := s.repo.ListPaged(limit, offset, normalizeQuery(query))
	if err != nil {
		return nil, mapRepoConflict(err)
	}
	return items, nil
}

func (s *ProjectsService) ListPagedWithTotal(limit, offset int, query string) ([]*model.Project, int64, error) {
	items, total, err := s.repo.ListPagedWithTotal(limit, offset, normalizeQuery(query))
	if err != nil {
		return nil, 0, mapRepoConflict(err)
	}
	return items, total, nil
}

func (s *ProjectsService) Count(query string) (int64, error) {
	total, err := s.repo.Count(normalizeQuery(query))
	if err != nil {
		return 0, mapRepoConflict(err)
	}
	return total, nil
}

func (s *ProjectsService) Search(query string) ([]*model.Project, error) {
	items, err := s.repo.Search(normalizeQuery(query))
	if err != nil {
		return nil, mapRepoConflict(err)
	}
	return items, nil
}

func normalizeQuery(query string) string {
	return strings.TrimSpace(query)
}

func (s *ProjectsService) Update(id int64, in model.UpdateProjectInput) (model.Project, error) {
	if !hasProjectUpdateFields(in) {
		return model.Project{}, fmt.Errorf("%w: no fields to update", ErrInvalidInput)
	}
	if err := validateProjectFields(in); err != nil {
		return model.Project{}, err
	}

	updated, err := s.repo.Update(id, in)
	switch {
	case errors.Is(err, repo.ErrNoUpdateFields):
		return model.Project{}, fmt.Errorf("%w: no fields to update", ErrInvalidInput)
	case errors.Is(err, repo.ErrVersionConflict), errors.Is(err, repo.ErrConcurrentUpdate):
		return model.Project{}, fmt.Errorf("%w: %w", ErrConflict, err)
	case err != nil:
		return model.Project{}, err
	case !updated:
		return model.Project{}, ErrNotFound
	}
	return s.GetByID(id)
}

func validateProjectFields(in model.UpdateProjectInput) error {
	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if in.Priority != nil && (*in.Priority < 1 || *in.Priority > 3) {
		return fmt.Errorf("%w: priority must be 1..3", ErrInvalidInput)
	}
	return nil
}

func hasProjectUpdateFields(in model.UpdateProjectInput) bool {
	return in.Name != nil ||
		in.Description != nil ||
		in.IconID != nil ||
		in.Priority != nil
}

func (s *ProjectsService) Save(id int64, fields model.UpdateProjectInput, taskIDs *[]int64, expectedVersion *string) (model.Project, string, error) {
	if !hasProjectUpdateFields(fields) && taskIDs == nil {
		return model.Project{}, "", fmt.Errorf("%w: no fields to update", ErrInvalidInput)
	}
	if err := validateProjectFields(fields); err != nil {
		return model.Project{}, "", err
	}

	version := ""
	var normalizedTaskIDs *[]int64
	if taskIDs != nil {
		if expectedVersion == nil || strings.TrimSpace(*expectedVersion) == "" {
			return model.Project{}, "", fmt.Errorf("%w: expected_version is required", ErrInvalidInput)
		}
		if *taskIDs == nil {
			return model.Project{}, "", fmt.Errorf("%w: task_ids is required", ErrInvalidInput)
		}
		unique := dedupeTaskIDs(*taskIDs)
		normalizedTaskIDs = &unique
		version = *expectedVersion
	} else if expectedVersion != nil {
		if strings.TrimSpace(*expectedVersion) == "" {
			return model.Project{}, "", fmt.Errorf("%w: expected_version must not be empty", ErrInvalidInput)
		}
		version = *expectedVersion
	}

	project, newVersion, err := s.repo.Save(id, fields, normalizedTaskIDs, version)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrProjectNotFound):
			return model.Project{}, "", ErrNotFound
		case errors.Is(err, repo.ErrTaskNotFound),
			errors.Is(err, repo.ErrTaskInAnotherProject),
			errors.Is(err, repo.ErrNoUpdateFields):
			return model.Project{}, "", fmt.Errorf("%w: %w", ErrInvalidInput, err)
		case errors.Is(err, repo.ErrVersionConflict),
			errors.Is(err, repo.ErrConcurrentUpdate):
			return model.Project{}, "", fmt.Errorf("%w: %w", ErrConflict, err)
		default:
			return model.Project{}, "", err
		}
	}
	return *project, newVersion, nil
}

func (s *ProjectsService) ReplaceTasks(projectID int64, taskIDs []int64) (model.Project, error) {
	if taskIDs == nil {
		return model.Project{}, fmt.Errorf("%w: task_ids is required", ErrInvalidInput)
	}

	unique := dedupeTaskIDs(taskIDs)
	if err := s.repo.ReplaceTasks(projectID, unique); err != nil {
		switch {
		case errors.Is(err, repo.ErrProjectNotFound):
			return model.Project{}, ErrNotFound
		case errors.Is(err, repo.ErrTaskNotFound), errors.Is(err, repo.ErrTaskInAnotherProject):
			return model.Project{}, fmt.Errorf("%w: %w", ErrInvalidInput, err)
		case errors.Is(err, repo.ErrVersionConflict), errors.Is(err, repo.ErrConcurrentUpdate):
			return model.Project{}, fmt.Errorf("%w: %w", ErrConflict, err)
		default:
			return model.Project{}, err
		}
	}
	return s.GetByID(projectID)
}

func dedupeTaskIDs(taskIDs []int64) []int64 {
	seen := make(map[int64]struct{}, len(taskIDs))
	out := make([]int64, 0, len(taskIDs))
	for _, id := range taskIDs {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func (s *ProjectsService) Delete(id int64) error {
	deleted, err := s.repo.Delete(id)
	if err != nil {
		return mapRepoConflict(err)
	}
	if !deleted {
		return ErrNotFound
	}
	return nil
}

func (s *ProjectsService) LinkTask(projectID, taskID int64) error {
	err := s.repo.LinkTask(projectID, taskID)
	if err != nil {
		if errors.Is(err, repo.ErrProjectNotFound) {
			return ErrNotFound
		}
		if errors.Is(err, repo.ErrTaskNotFound) ||
			errors.Is(err, repo.ErrTaskInAnotherProject) ||
			errors.Is(err, repo.ErrTaskAlreadyLinked) {
			return fmt.Errorf("%w: %w", ErrInvalidInput, err)
		}
		if errors.Is(err, repo.ErrVersionConflict) || errors.Is(err, repo.ErrConcurrentUpdate) {
			return fmt.Errorf("%w: %w", ErrConflict, err)
		}
		return fmt.Errorf("link task: %w", err)
	}
	return nil
}
