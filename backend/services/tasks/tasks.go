package tasks

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"modernc.org/sqlite"

	model "backend/model/tasks"
	regrepo "backend/repository/item_registry"
	repo "backend/repository/tasks"
	svcprojects "backend/services/projects"
	svcresources "backend/services/stockpile_resources"
)

var (
	ErrNotFound     = errors.New("tasks: not found")
	ErrInvalidInput = errors.New("tasks: invalid input")
	ErrConflict     = errors.New("tasks: conflict")
)

type TasksService struct {
	repo *repo.TasksRepository
	reg  *regrepo.ItemRegistryRepository
}

func New(r *repo.TasksRepository, _ *svcresources.StockpileResourcesService, reg *regrepo.ItemRegistryRepository, _ *svcprojects.ProjectsService) *TasksService {
	return &TasksService{repo: r, reg: reg}
}

func (s *TasksService) ensureItemExists(itemID string) error {
	if s.reg == nil {
		return fmt.Errorf("item registry unavailable")
	}
	var exists bool
	err := withRegistryRetry(func() error {
		var err error
		exists, err = s.reg.ExistsByItemID(itemID)
		return err
	})
	if err != nil {
		return fmt.Errorf("check item %q: %w", itemID, err)
	}
	if !exists {
		return fmt.Errorf("%w: unknown item %q", ErrInvalidInput, itemID)
	}
	return nil
}

const (
	registryMaxAttempts = 20
	registryBaseBackoff = 10 * time.Millisecond
	registryMaxBackoff  = 100 * time.Millisecond
)

func withRegistryRetry(fn func() error) error {
	for attempt := 0; ; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}
		if !isSQLiteBusyError(err) {
			return err
		}
		if attempt+1 >= registryMaxAttempts {
			return fmt.Errorf("%w: %v", ErrConflict, err)
		}
		d := registryBaseBackoff << attempt
		if d <= 0 || d > registryMaxBackoff {
			d = registryMaxBackoff
		}
		time.Sleep(d)
	}
}

func isSQLiteBusyError(err error) bool {
	var se *sqlite.Error
	if !errors.As(err, &se) {
		return false
	}
	code := se.Code() & 0xff
	return code == 5 || code == 6
}

func hasStockpile(id *int64) bool {
	return id != nil && *id > 0
}

func (s *TasksService) Create(in model.CreateTaskInput) (int64, error) {
	if strings.TrimSpace(in.Name) == "" {
		return 0, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}

	iconItemName := in.IconItemName
	if !in.IsCheckbox {
		if strings.TrimSpace(in.ItemID) == "" {
			return 0, fmt.Errorf("%w: item_id is required for resource tasks", ErrInvalidInput)
		}
		if err := s.ensureItemExists(strings.TrimSpace(in.ItemID)); err != nil {
			return 0, err
		}
		iconItemName = in.ItemID
		if !hasStockpile(in.StockpileID) {
			return 0, fmt.Errorf("%w: stockpile_id is required for resource tasks", ErrInvalidInput)
		}
	} else {
		if strings.TrimSpace(in.IconItemName) == "" {
			return 0, fmt.Errorf("%w: icon_item_name is required for checkbox tasks", ErrInvalidInput)
		}
		if err := s.ensureItemExists(strings.TrimSpace(in.IconItemName)); err != nil {
			return 0, err
		}
	}

	id, err := s.repo.CreateAtomic(in.Name, in.Description, iconItemName, in.IsCheckbox, false, in.ItemID, in.ItemCount, in.TargetItemCount, in.StockpileID, in.ProjectID)
	if err != nil {
		return 0, fmt.Errorf("create task: %w", mapRepoError(err))
	}
	return id, nil
}

func (s *TasksService) GetByID(id int64) (model.Task, error) {
	res, err := s.repo.GetByID(id)
	switch {
	case err == nil:
		return *res, nil
	case errors.Is(err, sql.ErrNoRows), errors.Is(err, repo.ErrNotFound):
		return model.Task{}, ErrNotFound
	case errors.Is(err, repo.ErrConflict):
		return model.Task{}, fmt.Errorf("%w: %v", ErrConflict, err)
	default:
		return model.Task{}, err
	}
}

func (s *TasksService) ListPaged(limit, offset int) ([]model.Task, error) {
	items, err := s.repo.ListPaged(limit, offset)
	if err != nil {
		return nil, mapReadError(err)
	}
	return items, nil
}

func (s *TasksService) Count() (int64, error) {
	n, err := s.repo.Count()
	if err != nil {
		return 0, mapReadError(err)
	}
	return n, nil
}

func (s *TasksService) Search(query string) ([]model.Task, error) {
	items, err := s.repo.Search(query)
	if err != nil {
		return nil, mapReadError(err)
	}
	return items, nil
}

func (s *TasksService) ListPagedByUser(limit, offset int, userID int64) ([]model.Task, error) {
	items, err := s.repo.ListPagedByUser(limit, offset, userID)
	if err != nil {
		return nil, mapReadError(err)
	}
	return items, nil
}

func (s *TasksService) CountByUser(userID int64) (int64, error) {
	n, err := s.repo.CountByUser(userID)
	if err != nil {
		return 0, mapReadError(err)
	}
	return n, nil
}

func (s *TasksService) ListPagedByProject(projectID int64, limit, offset int) ([]model.Task, error) {
	items, err := s.repo.ListPagedByProject(projectID, limit, offset)
	if err != nil {
		return nil, mapReadError(err)
	}
	return items, nil
}

func (s *TasksService) ListPagedByProjectAndUser(projectID, userID int64, limit, offset int) ([]model.Task, error) {
	items, err := s.repo.ListPagedByProjectAndUser(projectID, userID, limit, offset)
	if err != nil {
		return nil, mapReadError(err)
	}
	return items, nil
}

func (s *TasksService) CountByProject(projectID int64) (int64, error) {
	n, err := s.repo.CountByProject(projectID)
	if err != nil {
		return 0, mapReadError(err)
	}
	return n, nil
}

func (s *TasksService) CountByProjectAndUser(projectID, userID int64) (int64, error) {
	n, err := s.repo.CountByProjectAndUser(projectID, userID)
	if err != nil {
		return 0, mapReadError(err)
	}
	return n, nil
}

func (s *TasksService) Delete(id int64) error {
	ok, err := s.repo.Delete(id)
	if err != nil {
		return fmt.Errorf("tasks: delete %d: %w", id, mapRepoError(err))
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}

func (s *TasksService) Deposit(id int64, count int64) (model.Task, error) {
	if count < 1 {
		return model.Task{}, fmt.Errorf("tasks: deposit count %d: %w", count, ErrInvalidInput)
	}
	res, err := s.repo.Deposit(id, count)
	if err != nil {
		return model.Task{}, fmt.Errorf("tasks: deposit %d: %w", id, mapRepoError(err))
	}
	return res, nil
}

func (s *TasksService) Update(id int64, in model.UpdateTaskInput) (model.Task, error) {
	if !hasUpdateFields(in) {
		return model.Task{}, ErrInvalidInput
	}

	if in.IsCheckbox != nil && !*in.IsCheckbox {
		if in.ItemID == nil || strings.TrimSpace(*in.ItemID) == "" {
			return model.Task{}, fmt.Errorf("%w: item_id is required for resource tasks", ErrInvalidInput)
		}
	}
	if in.IsCheckbox != nil && *in.IsCheckbox {
		if in.IconItemName == nil || strings.TrimSpace(*in.IconItemName) == "" {
			return model.Task{}, fmt.Errorf("%w: icon_item_name is required for checkbox tasks", ErrInvalidInput)
		}
	}
	if in.ItemID != nil && strings.TrimSpace(*in.ItemID) != "" {
		if err := s.ensureItemExists(strings.TrimSpace(*in.ItemID)); err != nil {
			return model.Task{}, err
		}
	}
	if in.IconItemName != nil && strings.TrimSpace(*in.IconItemName) != "" {
		if err := s.ensureItemExists(strings.TrimSpace(*in.IconItemName)); err != nil {
			return model.Task{}, err
		}
	}
	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		return model.Task{}, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}

	updated, err := s.repo.UpdateAtomic(id, in)
	if err != nil {
		return model.Task{}, mapRepoError(err)
	}
	return updated, nil
}

func mapReadError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, repo.ErrConflict) {
		return fmt.Errorf("%w: %v", ErrConflict, err)
	}
	return err
}

func mapRepoError(err error) error {
	switch {
	case errors.Is(err, sql.ErrNoRows), errors.Is(err, repo.ErrNotFound):
		return fmt.Errorf("%w: %v", ErrNotFound, err)
	case errors.Is(err, repo.ErrInvalidInput), errors.Is(err, repo.ErrNoUpdateFields):
		return fmt.Errorf("%w: %v", ErrInvalidInput, err)
	case errors.Is(err, repo.ErrConflict):
		return fmt.Errorf("%w: %v", ErrConflict, err)
	default:
		return err
	}
}

func hasUpdateFields(in model.UpdateTaskInput) bool {
	return in.Name != nil ||
		in.Description != nil ||
		in.IconItemName != nil ||
		in.IsCheckbox != nil ||
		in.Done != nil ||
		in.ItemID != nil ||
		in.ItemCount != nil ||
		in.TargetItemCount != nil ||
		in.StockpileID != nil ||
		in.ProjectID != nil
}
