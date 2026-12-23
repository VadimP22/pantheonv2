package stockpile_resources

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	model "backend/model/stockpile_resources"
	regrepo "backend/repository/item_registry"
	repo "backend/repository/stockpile_resources"
	stockpilesrepo "backend/repository/stockpiles"
)

var (
	ErrNotFound     = errors.New("stockpile_resources: not found")
	ErrInvalidInput = errors.New("stockpile_resources: invalid input")
	ErrInsufficient = errors.New("stockpile_resources: insufficient amount")
	ErrConflict     = errors.New("stockpile_resources: conflict")
)

type StockpileResourcesService struct {
	resources  *repo.StockpileResourcesRepository
	stockpiles *stockpilesrepo.StockpilesRepository
	reg        *regrepo.ItemRegistryRepository
}

func New(resources *repo.StockpileResourcesRepository, stockpiles *stockpilesrepo.StockpilesRepository, reg *regrepo.ItemRegistryRepository) *StockpileResourcesService {
	return &StockpileResourcesService{resources: resources, stockpiles: stockpiles, reg: reg}
}

func (s *StockpileResourcesService) Deposit(stockpileID int64, itemID string, count int64) (model.StockpileResource, error) {
	itemID, err := s.validate(stockpileID, itemID, count)
	if err != nil {
		return model.StockpileResource{}, err
	}

	exists, err := s.reg.ExistsByItemID(itemID)
	if err != nil {
		return model.StockpileResource{}, fmt.Errorf("check item %q: %w", itemID, mapRepoError(err))
	}
	if !exists {
		return model.StockpileResource{}, fmt.Errorf("%w: unknown item %q", ErrInvalidInput, itemID)
	}

	rec, err := s.resources.Deposit(stockpileID, itemID, count)
	if err != nil {
		return model.StockpileResource{}, mapRepoError(err)
	}
	return rec, nil
}

func (s *StockpileResourcesService) Withdraw(stockpileID int64, itemID string, count int64) error {
	itemID, err := s.validate(stockpileID, itemID, count)
	if err != nil {
		return err
	}
	if err := s.resources.Withdraw(stockpileID, itemID, count); err != nil {
		return mapRepoError(err)
	}
	return nil
}

func (s *StockpileResourcesService) ListByStockpile(stockpileID int64, query string) ([]model.StockpileResource, error) {
	if stockpileID < 1 {
		return nil, fmt.Errorf("%w: stockpile id must be positive", ErrInvalidInput)
	}
	if err := s.ensureStockpile(stockpileID); err != nil {
		return nil, err
	}

	items, err := s.resources.ListByStockpile(stockpileID)
	if err != nil {
		return nil, mapRepoError(err)
	}

	if ql := strings.ToLower(strings.TrimSpace(query)); ql != "" {
		items, err = s.filterByQuery(items, ql)
		if err != nil {
			return nil, err
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		if items[i].ItemCount != items[j].ItemCount {
			return items[i].ItemCount > items[j].ItemCount
		}
		if items[i].ItemID != items[j].ItemID {
			return items[i].ItemID < items[j].ItemID
		}
		return items[i].ID < items[j].ID
	})
	return items, nil
}

func (s *StockpileResourcesService) filterByQuery(items []model.StockpileResource, ql string) ([]model.StockpileResource, error) {
	candidates, err := s.reg.LocalizationsSnapshot()
	if err != nil {
		return nil, fmt.Errorf("list candidates: %w", mapRepoError(err))
	}

	nameMatches := make(map[string]struct{})
	for _, c := range candidates {
		if strings.Contains(strings.ToLower(c.ItemName), ql) {
			nameMatches[c.ItemID] = struct{}{}
		}
	}

	filtered := make([]model.StockpileResource, 0, len(items))
	for _, it := range items {
		if _, ok := nameMatches[it.ItemID]; ok || strings.Contains(strings.ToLower(it.ItemID), ql) {
			filtered = append(filtered, it)
		}
	}
	return filtered, nil
}

func (s *StockpileResourcesService) validate(stockpileID int64, itemID string, count int64) (string, error) {
	if stockpileID < 1 {
		return "", fmt.Errorf("%w: stockpile id must be positive", ErrInvalidInput)
	}
	trimmed := strings.TrimSpace(itemID)
	if trimmed == "" {
		return "", fmt.Errorf("%w: item id is required", ErrInvalidInput)
	}
	if count < 1 || count > model.MaxResourceCount {
		return "", fmt.Errorf("%w: count out of range", ErrInvalidInput)
	}
	if err := s.ensureStockpile(stockpileID); err != nil {
		return "", err
	}
	return trimmed, nil
}

func (s *StockpileResourcesService) ensureStockpile(id int64) error {
	_, err := s.stockpiles.GetByID(id)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("%w: stockpile %d", ErrNotFound, id)
	case errors.Is(err, stockpilesrepo.ErrConflict):
		return fmt.Errorf("%w: %v", ErrConflict, err)
	default:
		return fmt.Errorf("get stockpile %d: %w", id, err)
	}
}

func mapRepoError(err error) error {
	switch {
	case errors.Is(err, repo.ErrNotFound):
		return fmt.Errorf("%w: %v", ErrNotFound, err)
	case errors.Is(err, repo.ErrInvalidInput):
		return fmt.Errorf("%w: %v", ErrInvalidInput, err)
	case errors.Is(err, repo.ErrInsufficient):
		return fmt.Errorf("%w: %v", ErrInsufficient, err)
	case errors.Is(err, repo.ErrConflict), errors.Is(err, regrepo.ErrConflict):
		return fmt.Errorf("%w: %v", ErrConflict, err)
	default:
		return err
	}
}
