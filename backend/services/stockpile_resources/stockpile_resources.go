package stockpile_resources

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"modernc.org/sqlite"

	itemmodel "backend/model/item_registry"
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

	var exists bool
	if err := withRegistryRetry(func() error {
		var err error
		exists, err = s.reg.ExistsByItemID(itemID)
		return err
	}); err != nil {
		return model.StockpileResource{}, fmt.Errorf("check item %q: %w", itemID, err)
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
	var candidates []itemmodel.ItemLocalization
	if err := withRegistryRetry(func() error {
		var err error
		candidates, err = s.reg.AllLocalizations()
		return err
	}); err != nil {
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
	case errors.Is(err, stockpilesrepo.ErrConflict):
		return fmt.Errorf("%w: %v", ErrConflict, err)
	default:
		return fmt.Errorf("get stockpile %d: %w", id, err)
	}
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

func mapRepoError(err error) error {
	switch {
	case errors.Is(err, repo.ErrNotFound):
		return fmt.Errorf("%w: %v", ErrNotFound, err)
	case errors.Is(err, repo.ErrInvalidInput):
		return fmt.Errorf("%w: %v", ErrInvalidInput, err)
	case errors.Is(err, repo.ErrInsufficient):
		return fmt.Errorf("%w: %v", ErrInsufficient, err)
	case errors.Is(err, repo.ErrConflict):
		return fmt.Errorf("%w: %v", ErrConflict, err)
	default:
		return err
	}
}
