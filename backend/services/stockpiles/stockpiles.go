package stockpiles

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	model "backend/model/stockpiles"
	repo "backend/repository/stockpiles"
)

var (
	ErrNotFound     = errors.New("stockpiles: not found")
	ErrInvalidInput = errors.New("stockpiles: invalid input")
	ErrConflict     = errors.New("stockpiles: conflict")
)

type StockpilesService struct {
	repo *repo.StockpilesRepository
}

func New(r *repo.StockpilesRepository) *StockpilesService {
	return &StockpilesService{repo: r}
}

func (s *StockpilesService) Create(in model.Stockpile) (model.Stockpile, error) {
	if err := validateRequired(in); err != nil {
		return model.Stockpile{}, err
	}

	m := model.Stockpile{
		Name:      in.Name,
		Dimension: in.Dimension,
		IconName:  in.IconName,
		X:         in.X,
		Y:         in.Y,
		Z:         in.Z,
	}

	if err := s.repo.Create(&m); err != nil {
		return model.Stockpile{}, fmt.Errorf("create stockpile: %w", mapConflict(err))
	}

	return m, nil
}

func (s *StockpilesService) GetByID(id int64) (model.Stockpile, error) {
	res, err := s.repo.GetByID(id)
	switch {
	case err == nil:
		return *res, nil
	case errors.Is(err, sql.ErrNoRows):
		return model.Stockpile{}, ErrNotFound
	case errors.Is(err, repo.ErrConflict):
		return model.Stockpile{}, fmt.Errorf("%w: %v", ErrConflict, err)
	default:
		return model.Stockpile{}, err
	}
}

func (s *StockpilesService) List() ([]model.Stockpile, error) {
	items, err := s.repo.List()
	if err != nil {
		return nil, mapConflict(err)
	}
	return items, nil
}

func (s *StockpilesService) ListPaged(limit, offset int) ([]model.Stockpile, error) {
	items, err := s.repo.ListPaged(limit, offset)
	if err != nil {
		return nil, mapConflict(err)
	}
	return items, nil
}

func (s *StockpilesService) ListPagedWithTotal(limit, offset int) ([]model.Stockpile, int64, error) {
	items, total, err := s.repo.ListPagedWithTotal(limit, offset)
	if err != nil {
		return nil, 0, mapConflict(err)
	}
	return items, total, nil
}

func (s *StockpilesService) Count() (int64, error) {
	n, err := s.repo.Count()
	if err != nil {
		return 0, mapConflict(err)
	}
	return n, nil
}

func (s *StockpilesService) Search(query string) ([]model.Stockpile, error) {
	items, err := s.repo.Search(query)
	if err != nil {
		return nil, mapConflict(err)
	}
	return items, nil
}

func (s *StockpilesService) Update(id int64, in model.UpdateStockpileInput) (model.Stockpile, error) {
	if !hasUpdateFields(in) {
		return model.Stockpile{}, ErrInvalidInput
	}
	if in.Name != nil {
		if err := validateName(*in.Name); err != nil {
			return model.Stockpile{}, err
		}
	}
	if in.Dimension != nil {
		if err := validateDimension(*in.Dimension); err != nil {
			return model.Stockpile{}, err
		}
	}

	updated, err := s.repo.UpdateReturning(id, in)
	switch {
	case errors.Is(err, repo.ErrNoUpdateFields):
		return model.Stockpile{}, ErrInvalidInput
	case errors.Is(err, repo.ErrNotFound):
		return model.Stockpile{}, ErrNotFound
	case errors.Is(err, repo.ErrConflict):
		return model.Stockpile{}, fmt.Errorf("%w: %v", ErrConflict, err)
	case err != nil:
		return model.Stockpile{}, err
	}

	return updated, nil
}

func (s *StockpilesService) Delete(id int64) error {
	if err := s.repo.Delete(id); err != nil {
		return mapConflict(err)
	}
	return nil
}

func mapConflict(err error) error {
	if errors.Is(err, repo.ErrConflict) {
		return fmt.Errorf("%w: %v", ErrConflict, err)
	}
	return err
}

func validateRequired(in model.Stockpile) error {
	if err := validateName(in.Name); err != nil {
		return err
	}
	return validateDimension(in.Dimension)
}

func validateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	return nil
}

func validateDimension(dimension string) error {
	if strings.TrimSpace(dimension) == "" {
		return fmt.Errorf("%w: dimension is required", ErrInvalidInput)
	}
	return nil
}

func hasUpdateFields(in model.UpdateStockpileInput) bool {
	return in.Name != nil ||
		in.Dimension != nil ||
		in.IconName != nil ||
		in.X != nil ||
		in.Y != nil ||
		in.Z != nil
}
