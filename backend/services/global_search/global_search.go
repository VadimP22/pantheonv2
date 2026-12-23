package global_search

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	model "backend/model/global_search"
	svcprojects "backend/services/projects"
	svcstockpiles "backend/services/stockpiles"
	svctasks "backend/services/tasks"
)

var ErrInvalidInput = errors.New("global_search: invalid input")

const (
	categoryProjects   = "projects"
	categoryTasks      = "tasks"
	categoryStockpiles = "stockpiles"

	titleProjects   = "Проекты"
	titleTasks      = "Задачи"
	titleStockpiles = "Склады"

	kindProject   = "project"
	kindTask      = "task"
	kindStockpile = "stockpile"

	maxSectionResults = 50
)

type GlobalSearchService struct {
	projects   *svcprojects.ProjectsService
	tasks      *svctasks.TasksService
	stockpiles *svcstockpiles.StockpilesService
}

func New(projects *svcprojects.ProjectsService, tasks *svctasks.TasksService, stockpiles *svcstockpiles.StockpilesService) *GlobalSearchService {
	return &GlobalSearchService{projects: projects, tasks: tasks, stockpiles: stockpiles}
}

func (s *GlobalSearchService) Search(query string, categories []string) (model.SearchResponse, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return model.SearchResponse{}, fmt.Errorf("%w: query is required", ErrInvalidInput)
	}
	selected, err := normalizeCategories(categories)
	if err != nil {
		return model.SearchResponse{}, err
	}
	needle := strings.ToLower(query)

	sections := make([]model.SearchSection, 0, 3)

	if selected[categoryProjects] {
		items, err := s.projects.Search(query)
		if err != nil {
			return model.SearchResponse{}, fmt.Errorf("search projects: %w", err)
		}
		if len(items) > 0 {
			results := make([]model.SearchResult, 0, len(items))
			for _, p := range items {
				results = append(results, model.SearchResult{
					ID:          p.ID,
					Kind:        kindProject,
					Glyph:       p.IconID,
					Title:       p.Name,
					Description: p.Description,
					Badge:       priorityLabel(p.Priority),
				})
			}
			results = finalizeSection(needle, results)
			sections = append(sections, model.SearchSection{
				ID: categoryProjects, Title: titleProjects, Results: results,
			})
		}
	}

	if selected[categoryTasks] {
		items, err := s.tasks.Search(query)
		if err != nil {
			return model.SearchResponse{}, fmt.Errorf("search tasks: %w", err)
		}
		if len(items) > 0 {
			results := make([]model.SearchResult, 0, len(items))
			for _, t := range items {
				results = append(results, model.SearchResult{
					ID:          t.ID,
					Kind:        kindTask,
					Glyph:       t.IconItemName,
					Title:       t.Name,
					Description: t.Description,
				})
			}
			results = finalizeSection(needle, results)
			sections = append(sections, model.SearchSection{
				ID: categoryTasks, Title: titleTasks, Results: results,
			})
		}
	}

	if selected[categoryStockpiles] {
		items, err := s.stockpiles.Search(query)
		if err != nil {
			return model.SearchResponse{}, fmt.Errorf("search stockpiles: %w", err)
		}
		if len(items) > 0 {
			results := make([]model.SearchResult, 0, len(items))
			for _, s := range items {
				results = append(results, model.SearchResult{
					ID:    s.ID,
					Kind:  kindStockpile,
					Glyph: s.IconName,
					Title: s.Name,
					Meta:  s.Dimension,
				})
			}
			results = finalizeSection(needle, results)
			sections = append(sections, model.SearchSection{
				ID: categoryStockpiles, Title: titleStockpiles, Results: results,
			})
		}
	}

	return model.SearchResponse{Sections: sections}, nil
}

type rankedResult struct {
	result model.SearchResult
	rank   int
}

func rankResult(needle string, r model.SearchResult) int {
	title := strings.ToLower(r.Title)
	switch {
	case title == needle:
		return 0
	case strings.HasPrefix(title, needle):
		return 1
	case strings.Contains(title, needle):
		return 2
	case strings.Contains(strings.ToLower(r.Description), needle):
		return 3
	default:
		return 4
	}
}

func finalizeSection(needle string, results []model.SearchResult) []model.SearchResult {
	ranked := make([]rankedResult, 0, len(results))
	for _, r := range results {
		ranked = append(ranked, rankedResult{
			result: r,
			rank:   rankResult(needle, r),
		})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].rank != ranked[j].rank {
			return ranked[i].rank < ranked[j].rank
		}
		return ranked[i].result.ID < ranked[j].result.ID
	})
	limit := len(ranked)
	if limit > maxSectionResults {
		limit = maxSectionResults
	}
	out := make([]model.SearchResult, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, ranked[i].result)
	}
	return out
}

func normalizeCategories(categories []string) (map[string]bool, error) {
	selected := make(map[string]bool, 3)
	if len(categories) == 0 {
		selected[categoryProjects] = true
		selected[categoryTasks] = true
		selected[categoryStockpiles] = true
		return selected, nil
	}
	for _, c := range categories {
		switch c {
		case categoryProjects, categoryTasks, categoryStockpiles:
			selected[c] = true
		default:
			return nil, fmt.Errorf("%w: unknown category %q", ErrInvalidInput, c)
		}
	}
	return selected, nil
}

func priorityLabel(priority int) string {
	switch priority {
	case 1:
		return "Низкий"
	case 2:
		return "Средний"
	case 3:
		return "Высокий"
	default:
		return ""
	}
}
