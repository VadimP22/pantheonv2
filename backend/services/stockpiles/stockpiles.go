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
		return model.Stockpile{}, fmt.Errorf("create stockpile: %w", err)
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
	default:
		return model.Stockpile{}, err
	}
}

func (s *StockpilesService) List() ([]model.Stockpile, error) {
	return s.repo.List()
}

func (s *StockpilesService) ListPaged(limit, offset int) ([]model.Stockpile, error) {
	return s.repo.ListPaged(limit, offset)
}

func (s *StockpilesService) Count() (int64, error) {
	return s.repo.Count()
}

func (s *StockpilesService) Search(query string) ([]model.Stockpile, error) {
	return s.repo.Search(query)
}

func (s *StockpilesService) Update(id int64, in model.UpdateStockpileInput) (model.Stockpile, error) {
	if !hasUpdateFields(in) {
		return model.Stockpile{}, ErrInvalidInput
	}
	if in.Dimension != nil && strings.TrimSpace(*in.Dimension) == "" {
		return model.Stockpile{}, fmt.Errorf("%w: dimension is required", ErrInvalidInput)
	}

	updated, err := s.repo.Update(id, in)
	switch {
	case errors.Is(err, repo.ErrNoUpdateFields):
		return model.Stockpile{}, ErrInvalidInput
	case err != nil:
		return model.Stockpile{}, err
	case !updated:
		return model.Stockpile{}, ErrNotFound
	}

	return s.GetByID(id)
}

func (s *StockpilesService) Delete(id int64) error {
	return s.repo.Delete(id)
}

func validateRequired(in model.Stockpile) error {
	if strings.TrimSpace(in.Name) == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if strings.TrimSpace(in.Dimension) == "" {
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
