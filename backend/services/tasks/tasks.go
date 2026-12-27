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
	exists, err := s.reg.ExistsByItemID(itemID)
	if err != nil {
		return fmt.Errorf("check item %q: %w", itemID, mapRegistryError(err))
	}
	if !exists {
		return fmt.Errorf("%w: unknown item %q", ErrInvalidInput, itemID)
	}
	return nil
}

func mapRegistryError(err error) error {
	if errors.Is(err, regrepo.ErrConflict) {
		return fmt.Errorf("%w: %w", ErrConflict, err)
	}
	return err
}

func hasStockpile(id *int64) bool {
	return id != nil && *id > 0
}

func validateCount(name string, value int64) error {
	if value < 0 || value > model.MaxItemCount {
		return fmt.Errorf("%w: %s out of range", ErrInvalidInput, name)
	}
	return nil
}

func (s *TasksService) Create(in model.CreateTaskInput) (model.Task, error) {
	if strings.TrimSpace(in.Name) == "" {
		return model.Task{}, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if err := validateCount("item_count", in.ItemCount); err != nil {
		return model.Task{}, err
	}
	if err := validateCount("target_item_count", in.TargetItemCount); err != nil {
		return model.Task{}, err
	}
	if in.ProjectID != nil && *in.ProjectID < 1 {
		return model.Task{}, fmt.Errorf("%w: project_id must be positive", ErrInvalidInput)
	}

	trimmedItemID := strings.TrimSpace(in.ItemID)
	trimmedIcon := strings.TrimSpace(in.IconItemName)
	finalIcon := trimmedIcon
	if !in.IsCheckbox {
		if trimmedItemID == "" {
			return model.Task{}, fmt.Errorf("%w: item_id is required for resource tasks", ErrInvalidInput)
		}
		if err := s.ensureItemExists(trimmedItemID); err != nil {
			return model.Task{}, err
		}
		if !hasStockpile(in.StockpileID) {
			return model.Task{}, fmt.Errorf("%w: stockpile_id is required for resource tasks", ErrInvalidInput)
		}
		finalIcon = trimmedItemID
	} else {
		if trimmedIcon == "" {
			return model.Task{}, fmt.Errorf("%w: icon_item_name is required for checkbox tasks", ErrInvalidInput)
		}
		if err := s.ensureItemExists(trimmedIcon); err != nil {
			return model.Task{}, err
		}
		if trimmedItemID != "" {
			if err := s.ensureItemExists(trimmedItemID); err != nil {
				return model.Task{}, err
			}
		}
	}

	created, err := s.repo.CreateAtomic(in.Name, in.Description, finalIcon, in.IsCheckbox, false, trimmedItemID, in.ItemCount, in.TargetItemCount, in.StockpileID, in.ProjectID)
	if err != nil {
		return model.Task{}, fmt.Errorf("create task: %w", mapRepoError(err))
	}
	return created, nil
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

func (s *TasksService) ListPage(limit, offset int, userID int64, mine bool, projectID *int64, done *bool) (model.TaskPage, error) {
	page, err := s.repo.ListPage(limit, offset, userID, mine, projectID, done)
	if err != nil {
		return model.TaskPage{}, mapReadError(err)
	}
	return page, nil
}

func (s *TasksService) Search(query string) ([]model.Task, error) {
	items, err := s.repo.Search(query)
	if err != nil {
		return nil, mapReadError(err)
	}
	return items, nil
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

func (s *TasksService) Deposit(id int64, count int64, userIDs ...int64) (model.Task, error) {
	if count < 1 || count > model.MaxItemCount {
		return model.Task{}, fmt.Errorf("tasks: deposit count %d: %w", count, ErrInvalidInput)
	}
	if _, err := parseDepositUserID(userIDs); err != nil {
		return model.Task{}, err
	}
	res, err := s.repo.Deposit(id, count, userIDs...)
	if err != nil {
		return model.Task{}, fmt.Errorf("tasks: deposit %d: %w", id, mapRepoError(err))
	}
	return res, nil
}

func parseDepositUserID(userIDs []int64) (int64, error) {
	if len(userIDs) == 0 {
		return 0, nil
	}
	if len(userIDs) > 1 {
		return 0, fmt.Errorf("%w: too many user ids", ErrInvalidInput)
	}
	if userIDs[0] < 1 {
		return 0, fmt.Errorf("%w: invalid user", ErrInvalidInput)
	}
	return userIDs[0], nil
}

func (s *TasksService) Update(id int64, in model.UpdateTaskInput) (model.Task, error) {
	if !hasUpdateFields(in) {
		return model.Task{}, ErrInvalidInput
	}
	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		return model.Task{}, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if in.ItemCount != nil {
		if err := validateCount("item_count", *in.ItemCount); err != nil {
			return model.Task{}, err
		}
	}
	if in.TargetItemCount != nil {
		if err := validateCount("target_item_count", *in.TargetItemCount); err != nil {
			return model.Task{}, err
		}
	}

	current, err := s.GetByID(id)
	if err != nil {
		return model.Task{}, err
	}

	normalized := in
	validatedItemID := ""
	if in.ItemID != nil {
		v := strings.TrimSpace(*in.ItemID)
		normalized.ItemID = &v
		if v != "" {
			if err := s.ensureItemExists(v); err != nil {
				return model.Task{}, err
			}
			validatedItemID = v
		}
	}
	if in.IconItemName != nil {
		v := strings.TrimSpace(*in.IconItemName)
		normalized.IconItemName = &v
		if v != "" {
			if err := s.ensureItemExists(v); err != nil {
				return model.Task{}, err
			}
		}
	}

	state := computeUpdateFinalState(current, in, normalized)
	if !state.isCheckbox {
		finalItemID := strings.TrimSpace(state.itemID)
		if finalItemID == "" {
			return model.Task{}, fmt.Errorf("%w: item_id is required for resource tasks", ErrInvalidInput)
		}
		if finalItemID != validatedItemID {
			if err := s.ensureItemExists(finalItemID); err != nil {
				return model.Task{}, err
			}
		}
	}

	updated, err := s.repo.UpdateAtomic(id, normalized)
	if err != nil {
		return model.Task{}, mapRepoError(err)
	}
	return updated, nil
}

type updateFinalState struct {
	isCheckbox   bool
	itemID       string
	iconItemName string
}

func computeUpdateFinalState(current model.Task, in, normalized model.UpdateTaskInput) updateFinalState {
	state := updateFinalState{
		isCheckbox:   current.IsCheckbox,
		itemID:       current.ItemID,
		iconItemName: current.IconItemName,
	}
	if in.IsCheckbox != nil {
		state.isCheckbox = *in.IsCheckbox
	}
	if normalized.ItemID != nil {
		state.itemID = *normalized.ItemID
	}
	if normalized.IconItemName != nil {
		state.iconItemName = *normalized.IconItemName
	}
	if !state.isCheckbox {
		syncTrigger := normalized.ItemID != nil || (current.IsCheckbox && !state.isCheckbox)
		if syncTrigger && (normalized.IconItemName == nil || strings.TrimSpace(state.iconItemName) == "") {
			state.iconItemName = strings.TrimSpace(state.itemID)
		}
	}
	return state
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
	case errors.Is(err, repo.ErrInvalidInput):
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
