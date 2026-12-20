package tasks

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	model "backend/model/tasks"
	regrepo "backend/repository/item_registry"
	repo "backend/repository/tasks"
	svcprojects "backend/services/projects"
	svcresources "backend/services/stockpile_resources"
)

var (
	ErrNotFound     = errors.New("tasks: not found")
	ErrInvalidInput = errors.New("tasks: invalid input")
)

type TasksService struct {
	repo      *repo.TasksRepository
	resources *svcresources.StockpileResourcesService
	reg       *regrepo.ItemRegistryRepository
	projects  *svcprojects.ProjectsService
}

func New(r *repo.TasksRepository, resources *svcresources.StockpileResourcesService, reg *regrepo.ItemRegistryRepository, projects *svcprojects.ProjectsService) *TasksService {
	return &TasksService{repo: r, resources: resources, reg: reg, projects: projects}
}

func (s *TasksService) ensureItemExists(itemID string) error {
	exists, err := s.reg.ExistsByItemID(itemID)
	if err != nil {
		return fmt.Errorf("check item %q: %w", itemID, err)
	}
	if !exists {
		return fmt.Errorf("%w: unknown item %q", ErrInvalidInput, itemID)
	}
	return nil
}

func hasStockpile(id *int64) bool {
	return id != nil && *id > 0
}

func (s *TasksService) Create(in model.CreateTaskInput) (int64, error) {
	if strings.TrimSpace(in.Name) == "" {
		return 0, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}

	if in.ProjectID != nil && *in.ProjectID != 0 {
		if _, err := s.projects.GetByID(*in.ProjectID); err != nil {
			if errors.Is(err, svcprojects.ErrNotFound) {
				return 0, fmt.Errorf("%w: unknown project %d", ErrInvalidInput, *in.ProjectID)
			}
			return 0, fmt.Errorf("check project %d: %w", *in.ProjectID, err)
		}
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

	id, err := s.repo.Create(in.Name, in.Description, iconItemName, in.IsCheckbox, false, in.ItemID, in.ItemCount, in.TargetItemCount, in.StockpileID)
	if err != nil {
		return 0, fmt.Errorf("create task: %w", err)
	}

	if in.ProjectID != nil && *in.ProjectID != 0 {
		if err := s.projects.LinkTask(*in.ProjectID, id); err != nil {
			return 0, fmt.Errorf("link task %d to project %d: %w", id, *in.ProjectID, err)
		}
	}

	return id, nil
}

func (s *TasksService) GetByID(id int64) (model.Task, error) {
	res, err := s.repo.GetByID(id)
	switch {
	case err == nil:
		return *res, nil
	case errors.Is(err, sql.ErrNoRows):
		return model.Task{}, ErrNotFound
	default:
		return model.Task{}, err
	}
}

func (s *TasksService) ListPaged(limit, offset int) ([]model.Task, error) {
	return s.repo.ListPaged(limit, offset)
}

func (s *TasksService) Count() (int64, error) {
	return s.repo.Count()
}

func (s *TasksService) Search(query string) ([]model.Task, error) {
	return s.repo.Search(query)
}

func (s *TasksService) ListPagedByUser(limit, offset int, userID int64) ([]model.Task, error) {
	return s.repo.ListPagedByUser(limit, offset, userID)
}

func (s *TasksService) CountByUser(userID int64) (int64, error) {
	return s.repo.CountByUser(userID)
}

func (s *TasksService) Delete(id int64) error {
	ok, err := s.repo.Delete(id)
	if err != nil {
		return fmt.Errorf("tasks: delete %d: %w", id, err)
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
	t, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Task{}, fmt.Errorf("tasks: deposit %d: %w", id, ErrNotFound)
		}
		return model.Task{}, fmt.Errorf("tasks: deposit get %d: %w", id, err)
	}
	if t.IsCheckbox {
		return model.Task{}, fmt.Errorf("tasks: deposit %d is checkbox: %w", id, ErrInvalidInput)
	}
	if t.StockpileID == nil {
		return model.Task{}, fmt.Errorf("tasks: deposit %d has no stockpile: %w", id, ErrInvalidInput)
	}
	trimmed := strings.TrimSpace(t.ItemID)
	if trimmed == "" {
		return model.Task{}, fmt.Errorf("tasks: deposit %d has empty item_id: %w", id, ErrInvalidInput)
	}
	if _, err := s.resources.Deposit(*t.StockpileID, trimmed, count); err != nil {
		return model.Task{}, fmt.Errorf("tasks: deposit stockpile write %d: %w", id, err)
	}
	if ok, err := s.repo.AddItemCount(id, count); err != nil {
		return model.Task{}, fmt.Errorf("tasks: deposit add count %d: %w", id, err)
	} else if !ok {
		return model.Task{}, fmt.Errorf("tasks: deposit %d not found after write: %w", id, ErrNotFound)
	}
	res, err := s.repo.GetByID(id)
	if err != nil {
		return model.Task{}, fmt.Errorf("tasks: deposit get after write %d: %w", id, err)
	}
	return *res, nil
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

	current, err := s.repo.GetByID(id)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return model.Task{}, ErrNotFound
	case err != nil:
		return model.Task{}, fmt.Errorf("get task %d: %w", id, err)
	}

	finalIsCheckbox := current.IsCheckbox
	if in.IsCheckbox != nil {
		finalIsCheckbox = *in.IsCheckbox
	}
	finalStockpileID := current.StockpileID
	if in.StockpileID != nil {
		finalStockpileID = in.StockpileID
	}
	if !finalIsCheckbox && !hasStockpile(finalStockpileID) {
		return model.Task{}, fmt.Errorf("%w: stockpile_id is required for resource tasks", ErrInvalidInput)
	}

	updated, err := s.repo.Update(id, in)
	switch {
	case errors.Is(err, repo.ErrNoUpdateFields):
		return model.Task{}, ErrInvalidInput
	case err != nil:
		return model.Task{}, err
	case !updated:
		return model.Task{}, ErrNotFound
	}

	return s.GetByID(id)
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
		in.StockpileID != nil
}
