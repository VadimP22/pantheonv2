package stockpile_resources

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	model "backend/model/stockpile_resources"
	regrepo "backend/repository/item_registry"
	repo "backend/repository/stockpile_resources"
	stockpilesrepo "backend/repository/stockpiles"
)

var (
	ErrNotFound     = errors.New("stockpile_resources: not found")
	ErrInvalidInput = errors.New("stockpile_resources: invalid input")
	ErrInsufficient = errors.New("stockpile_resources: insufficient amount")
)

type StockpileResourcesService struct {
	resources  *repo.StockpileResourcesRepository
	stockpiles *stockpilesrepo.StockpilesRepository
	reg        *regrepo.ItemRegistryRepository
	mu         sync.Mutex
}

func New(resources *repo.StockpileResourcesRepository, stockpiles *stockpilesrepo.StockpilesRepository, reg *regrepo.ItemRegistryRepository) *StockpileResourcesService {
	return &StockpileResourcesService{resources: resources, stockpiles: stockpiles, reg: reg}
}

func (s *StockpileResourcesService) Deposit(stockpileID int64, itemID string, count int64) (model.StockpileResource, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	itemID, err := s.validate(stockpileID, itemID, count)
	if err != nil {
		return model.StockpileResource{}, err
	}

	exists, err := s.reg.ExistsByItemID(itemID)
	if err != nil {
		return model.StockpileResource{}, fmt.Errorf("check item %q: %w", itemID, err)
	}
	if !exists {
		return model.StockpileResource{}, fmt.Errorf("%w: unknown item %q", ErrInvalidInput, itemID)
	}

	rec, err := s.find(stockpileID, itemID)
	if err != nil {
		return model.StockpileResource{}, err
	}

	if rec == nil {
		created := model.StockpileResource{
			StockpileID: stockpileID,
			ItemID:      itemID,
			ItemCount:   count,
		}
		if err := s.resources.Create(&created); err != nil {
			return model.StockpileResource{}, fmt.Errorf("deposit resource: %w", err)
		}
		if err := s.stockpiles.Touch(stockpileID); err != nil {
			return model.StockpileResource{}, fmt.Errorf("deposit resource: %w", err)
		}
		return created, nil
	}

	total := rec.ItemCount + count
	updated, err := s.resources.Update(rec.ID, model.UpdateStockpileResourceInput{ItemCount: &total})
	switch {
	case err != nil:
		return model.StockpileResource{}, fmt.Errorf("deposit resource: %w", err)
	case !updated:
		return model.StockpileResource{}, fmt.Errorf("%w: resource %d disappeared", ErrNotFound, rec.ID)
	}

	if err := s.stockpiles.Touch(stockpileID); err != nil {
		return model.StockpileResource{}, fmt.Errorf("deposit resource: %w", err)
	}

	rec.ItemCount = total
	return *rec, nil
}

func (s *StockpileResourcesService) Withdraw(stockpileID int64, itemID string, count int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	itemID, err := s.validate(stockpileID, itemID, count)
	if err != nil {
		return err
	}

	rec, err := s.find(stockpileID, itemID)
	if err != nil {
		return err
	}
	if rec == nil {
		return fmt.Errorf("%w: resource %q in stockpile %d", ErrNotFound, itemID, stockpileID)
	}
	if rec.ItemCount < count {
		return fmt.Errorf("%w: have %d, requested %d", ErrInsufficient, rec.ItemCount, count)
	}

	rest := rec.ItemCount - count
	if rest == 0 {
		if err := s.resources.Delete(rec.ID); err != nil {
			return fmt.Errorf("withdraw resource: %w", err)
		}
		if err := s.stockpiles.Touch(stockpileID); err != nil {
			return fmt.Errorf("withdraw resource: %w", err)
		}
		return nil
	}

	updated, err := s.resources.Update(rec.ID, model.UpdateStockpileResourceInput{ItemCount: &rest})
	switch {
	case err != nil:
		return fmt.Errorf("withdraw resource: %w", err)
	case !updated:
		return fmt.Errorf("%w: resource %d disappeared", ErrNotFound, rec.ID)
	}

	if err := s.stockpiles.Touch(stockpileID); err != nil {
		return fmt.Errorf("withdraw resource: %w", err)
	}
	return nil
}

func (s *StockpileResourcesService) ListByStockpile(stockpileID int64, query string) ([]model.StockpileResource, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if stockpileID < 1 {
		return nil, fmt.Errorf("%w: stockpile id must be positive", ErrInvalidInput)
	}
	if err := s.ensureStockpile(stockpileID); err != nil {
		return nil, err
	}

	items, err := s.resources.ListByStockpile(stockpileID)
	if err != nil {
		return nil, err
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
	candidates, err := s.reg.AllLocalizations()
	if err != nil {
		return nil, fmt.Errorf("list candidates: %w", err)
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
	if count < 1 {
		return "", fmt.Errorf("%w: count must be positive", ErrInvalidInput)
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
	default:
		return fmt.Errorf("get stockpile %d: %w", id, err)
	}
}

func (s *StockpileResourcesService) find(stockpileID int64, itemID string) (*model.StockpileResource, error) {
	rec, err := s.resources.GetByStockpileAndItem(stockpileID, itemID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}
