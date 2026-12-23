package item_completions

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	repo "backend/repository/item_registry"
)

var (
	ErrInvalidInput = errors.New("item_completions: invalid input")
	ErrConflict     = errors.New("item_completions: conflict")
)

const defaultLang = "ru"

type completionHit struct {
	itemID string
	group  int
	pos    int
}

type ItemCompletion struct {
	ItemID   string
	ItemName string
}

type ItemCompletionsService struct {
	repo *repo.ItemRegistryRepository
}

func New(r *repo.ItemRegistryRepository) *ItemCompletionsService {
	return &ItemCompletionsService{repo: r}
}

func (s *ItemCompletionsService) Completions(query string, limit int) ([]string, error) {
	items, err := s.CompletionsWithNames(query, limit)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = item.ItemID
	}
	return ids, nil
}

func (s *ItemCompletionsService) CompletionsWithNames(query string, limit int) ([]ItemCompletion, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, fmt.Errorf("%w: query is required", ErrInvalidInput)
	}
	if limit < 1 || limit > 100 {
		return nil, fmt.Errorf("%w: limit out of range 1..100", ErrInvalidInput)
	}

	candidates, err := s.repo.LocalizationsSnapshot()
	if err != nil {
		return nil, fmt.Errorf("list candidates: %w", mapRepoError(err))
	}

	ql := strings.ToLower(q)
	best := make(map[string]completionHit)
	names := make(map[string]string)
	for _, c := range candidates {
		if c.Lang == defaultLang {
			names[c.ItemID] = c.ItemName
		}
		nameL := strings.ToLower(c.ItemName)
		idL := strings.ToLower(c.ItemID)
		var h completionHit
		switch {
		case strings.Contains(nameL, ql):
			h = completionHit{itemID: c.ItemID, group: 1, pos: runeIndex(nameL, ql)}
		case strings.Contains(idL, ql):
			h = completionHit{itemID: c.ItemID, group: 2, pos: runeIndex(idL, ql)}
		default:
			continue
		}
		if cur, ok := best[c.ItemID]; !ok || better(h, cur) {
			best[c.ItemID] = h
		}
	}

	out := make([]completionHit, 0, len(best))
	for _, h := range best {
		out = append(out, h)
	}
	sort.Slice(out, func(i, j int) bool {
		return better(out[i], out[j])
	})
	if len(out) > limit {
		out = out[:limit]
	}

	items := make([]ItemCompletion, len(out))
	for i, h := range out {
		items[i] = ItemCompletion{ItemID: h.itemID, ItemName: names[h.itemID]}
	}
	return items, nil
}

func better(a, b completionHit) bool {
	if a.group != b.group {
		return a.group < b.group
	}
	if a.pos != b.pos {
		return a.pos < b.pos
	}
	return a.itemID < b.itemID
}

func runeIndex(s, sub string) int {
	i := strings.Index(s, sub)
	if i < 0 {
		return -1
	}
	return utf8.RuneCountInString(s[:i])
}

func mapRepoError(err error) error {
	if errors.Is(err, repo.ErrConflict) {
		return fmt.Errorf("%w: %v", ErrConflict, err)
	}
	return err
}
