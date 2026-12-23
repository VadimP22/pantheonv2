package item_registry

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	model "backend/model/item_registry"
	repo "backend/repository/item_registry"
)

var (
	ErrNotFound     = errors.New("item_registry: not found")
	ErrInvalidInput = errors.New("item_registry: invalid input")
	ErrConflict     = errors.New("item_registry: conflict")
)

type ItemRegistryService struct {
	repo *repo.ItemRegistryRepository
}

func New(r *repo.ItemRegistryRepository) *ItemRegistryService {
	return &ItemRegistryService{repo: r}
}

func (s *ItemRegistryService) GetByItemID(lang, itemID string) (model.ItemLocalization, error) {
	lang = strings.TrimSpace(lang)
	itemID = strings.TrimSpace(itemID)
	if lang == "" || itemID == "" {
		return model.ItemLocalization{}, fmt.Errorf("%w: lang and item are required", ErrInvalidInput)
	}

	res, err := s.repo.GetByItemID(lang, itemID)
	switch {
	case err == nil:
		return *res, nil
	case errors.Is(err, sql.ErrNoRows):
		return model.ItemLocalization{}, ErrNotFound
	default:
		return model.ItemLocalization{}, mapRepoError(err)
	}
}

func mapRepoError(err error) error {
	if errors.Is(err, repo.ErrConflict) {
		return fmt.Errorf("%w: %v", ErrConflict, err)
	}
	return err
}
