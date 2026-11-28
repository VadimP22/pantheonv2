// Package item_completions реализует автодополнение имён предметов: поиск
// подстроки (регистронезависимый, сверка в Go) по item_name, затем по item_id,
// с дедупликацией по item_id и лимитом. Таблица item_localizations читается
// через repository/item_registry (только чтение; SQL остаётся в репозитории).
package item_completions

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	repo "backend/repository/item_registry"
)

// ErrInvalidInput возвращается при пустом query или limit вне 1..100.
var ErrInvalidInput = errors.New("item_completions: invalid input")

// completionHit — одно совпадение предмета: канонический item_id, группа
// ранжирования (1 — совпадение по item_name, 2 — по item_id) и позиция
// вхождения запроса в соответствующем поле.
type completionHit struct {
	itemID string
	group  int
	pos    int
}

// ItemCompletionsService владеет логикой автодополнения поверх item_registry (read-only).
type ItemCompletionsService struct {
	repo *repo.ItemRegistryRepository
}

// New возвращает новый ItemCompletionsService поверх предоставленного репозитория реестра предметов.
func New(r *repo.ItemRegistryRepository) *ItemCompletionsService {
	return &ItemCompletionsService{repo: r}
}

// Completions возвращает не более limit канонических item_id по правилам
// ранжирования: группа 1 — совпадение подстроки в item_name, группа 2 —
// совпадение в item_id; внутри группы префикс (позиция 0) раньше подстроки,
// дальше по item_id по возрастанию; один предмет — одна строка в ответе
// (лучшее совпадение по предмету сохраняется). Пустой результат — пустой
// не-nil слайс и nil-ошибка. Валидация входа выполняется до обращения к
// репозиторию (дешёвое раньше дорогого полного сканирования).
func (s *ItemCompletionsService) Completions(query string, limit int) ([]string, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, fmt.Errorf("%w: query is required", ErrInvalidInput)
	}
	if limit < 1 || limit > 100 {
		return nil, fmt.Errorf("%w: limit out of range 1..100", ErrInvalidInput)
	}

	candidates, err := s.repo.AllLocalizations()
	if err != nil {
		return nil, fmt.Errorf("list candidates: %w", err)
	}

	ql := strings.ToLower(q)
	best := make(map[string]completionHit)
	for _, c := range candidates {
		nameL := strings.ToLower(c.ItemName)
		idL := strings.ToLower(c.ItemID)
		var h completionHit
		switch {
		case strings.Contains(nameL, ql):
			h = completionHit{itemID: c.ItemID, group: 1, pos: strings.Index(nameL, ql)}
		case strings.Contains(idL, ql):
			h = completionHit{itemID: c.ItemID, group: 2, pos: strings.Index(idL, ql)}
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
		if out[i].group != out[j].group {
			return out[i].group < out[j].group
		}
		if out[i].pos != out[j].pos {
			return out[i].pos < out[j].pos
		}
		return out[i].itemID < out[j].itemID
	})
	if len(out) > limit {
		out = out[:limit]
	}

	ids := make([]string, len(out))
	for i, h := range out {
		ids[i] = h.itemID
	}
	return ids, nil
}

// better сообщает, является ли a более приоритетным совпадением, чем b:
// раньше группа, затем меньше позиция вхождения, затем меньше item_id.
func better(a, b completionHit) bool {
	if a.group != b.group {
		return a.group < b.group
	}
	if a.pos != b.pos {
		return a.pos < b.pos
	}
	return a.itemID < b.itemID
}
