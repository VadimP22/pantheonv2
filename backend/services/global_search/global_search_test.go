package global_search

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"backend/internal/testdb"
	repoprojects "backend/repository/projects"
	repostockpiles "backend/repository/stockpiles"
	repotasks "backend/repository/tasks"
	svcprojects "backend/services/projects"
	svcstockpiles "backend/services/stockpiles"
	svctasks "backend/services/tasks"
)

func newService(t *testing.T) (*GlobalSearchService, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	projects := svcprojects.New(repoprojects.New(db))
	tasks := svctasks.New(repotasks.New(db), nil, nil, projects)
	stockpiles := svcstockpiles.New(repostockpiles.New(db))
	return New(projects, tasks, stockpiles), db
}

func seedProject(t *testing.T, db *sql.DB, name, description, icon string, priority int) int64 {
	t.Helper()

	res, err := db.Exec(
		"INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES (?, ?, ?, ?, '')",
		name, description, icon, priority,
	)
	if err != nil {
		t.Fatalf("вставить проект %q: %v", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id проекта %q: %v", name, err)
	}
	return id
}

func seedTask(t *testing.T, db *sql.DB, name, description, icon string, deleted int) int64 {
	t.Helper()

	res, err := db.Exec(
		`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, deleted)
		 VALUES (?, ?, ?, 1, 0, '', 0, 0, ?)`,
		name, description, icon, deleted,
	)
	if err != nil {
		t.Fatalf("вставить задачу %q: %v", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id задачи %q: %v", name, err)
	}
	return id
}

func seedStockpile(t *testing.T, db *sql.DB, name, dimension, icon string) int64 {
	t.Helper()

	res, err := db.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, 0, 0, 0, '')",
		name, dimension, icon,
	)
	if err != nil {
		t.Fatalf("вставить склад %q: %v", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id склада %q: %v", name, err)
	}
	return id
}

func seedAll(t *testing.T, db *sql.DB, suffix string) (int64, int64, int64) {
	t.Helper()

	projectID := seedProject(t, db, "Маркер проект "+suffix, "описание", "minecraft:chest", 2)
	taskID := seedTask(t, db, "Маркер задача "+suffix, "текст задачи", "minecraft:pickaxe", 0)
	stockpileID := seedStockpile(t, db, "Маркер склад "+suffix, "minecraft:overworld", "minecraft:barrel")
	return projectID, taskID, stockpileID
}

func TestSearchValidation(t *testing.T) {
	svc, _ := newService(t)

	cases := []struct {
		name       string
		query      string
		categories []string
	}{
		{"пустой запрос", "", nil},
		{"запрос из пробелов", "   ", nil},
		{"неизвестная категория", "маркер", []string{"unknown"}},
		{"неизвестная категория среди известных", "маркер", []string{"projects", "unknown"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := svc.Search(tc.query, tc.categories)
			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Search: ожидалась ErrInvalidInput, получено %v", err)
			}
			if res.Sections != nil || len(res.Sections) != 0 {
				t.Fatalf("результат = %+v, ожидается пустой", res)
			}
		})
	}
}

func TestSearchAllCategories(t *testing.T) {
	svc, db := newService(t)

	projectID, taskID, stockpileID := seedAll(t, db, "1")
	seedProject(t, db, "Посторонний проект", "", "minecraft:chest", 1)
	seedTask(t, db, "Посторонняя задача", "", "minecraft:stick", 0)
	seedStockpile(t, db, "Посторонний склад", "overworld", "minecraft:chest")

	res, err := svc.Search("  маркер  ", nil)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Sections) != 3 {
		t.Fatalf("секций = %d, ожидается 3", len(res.Sections))
	}

	projects := res.Sections[0]
	if projects.ID != "projects" || projects.Title != "Проекты" || len(projects.Results) != 1 {
		t.Fatalf("секция проектов = %+v", projects)
	}
	got := projects.Results[0]
	if got.ID != projectID || got.Kind != "project" || got.Glyph != "minecraft:chest" ||
		got.Title != "Маркер проект 1" || got.Description != "описание" ||
		got.Badge != "Средний" || got.Meta != "" {
		t.Fatalf("результат проекта = %+v", got)
	}

	tasks := res.Sections[1]
	if tasks.ID != "tasks" || tasks.Title != "Задачи" || len(tasks.Results) != 1 {
		t.Fatalf("секция задач = %+v", tasks)
	}
	got = tasks.Results[0]
	if got.ID != taskID || got.Kind != "task" || got.Glyph != "minecraft:pickaxe" ||
		got.Title != "Маркер задача 1" || got.Description != "текст задачи" ||
		got.Badge != "" || got.Meta != "" {
		t.Fatalf("результат задачи = %+v", got)
	}

	stockpiles := res.Sections[2]
	if stockpiles.ID != "stockpiles" || stockpiles.Title != "Склады" || len(stockpiles.Results) != 1 {
		t.Fatalf("секция складов = %+v", stockpiles)
	}
	got = stockpiles.Results[0]
	if got.ID != stockpileID || got.Kind != "stockpile" || got.Glyph != "minecraft:barrel" ||
		got.Title != "Маркер склад 1" || got.Description != "" ||
		got.Badge != "" || got.Meta != "minecraft:overworld" {
		t.Fatalf("результат склада = %+v", got)
	}
}

func TestSearchPriorityBadges(t *testing.T) {
	svc, db := newService(t)

	for priority, label := range map[int]string{1: "Низкий", 2: "Средний", 3: "Высокий"} {
		seedProject(t, db, fmt.Sprintf("Приоритет %d", priority), "", "i", priority)
		res, err := svc.Search(fmt.Sprintf("приоритет %d", priority), []string{"projects"})
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if len(res.Sections) != 1 || len(res.Sections[0].Results) != 1 ||
			res.Sections[0].Results[0].Badge != label {
			t.Fatalf("Search(priority=%d) = %+v, ожидается badge %q", priority, res, label)
		}
	}
}

func TestSearchCategoryFiltering(t *testing.T) {
	svc, db := newService(t)
	seedAll(t, db, "1")

	cases := []struct {
		name       string
		categories []string
		want       []string
	}{
		{"все категории при пустом массиве", []string{}, []string{"projects", "tasks", "stockpiles"}},
		{"только задачи", []string{"tasks"}, []string{"tasks"}},
		{"проекты и склады", []string{"projects", "stockpiles"}, []string{"projects", "stockpiles"}},
		{"дубликаты категорий", []string{"tasks", "tasks", "projects"}, []string{"projects", "tasks"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := svc.Search("маркер", tc.categories)
			if err != nil {
				t.Fatalf("Search: %v", err)
			}
			got := make([]string, 0, len(res.Sections))
			for _, section := range res.Sections {
				got = append(got, section.ID)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("секции = %v, ожидается %v", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("секции = %v, ожидается %v", got, tc.want)
				}
			}
		})
	}
}

func TestSearchOmitsEmptySections(t *testing.T) {
	svc, db := newService(t)
	seedAll(t, db, "1")

	t.Run("совпадения только в задачах", func(t *testing.T) {
		seedTask(t, db, "Уникальная задача", "", "minecraft:stick", 0)
		res, err := svc.Search("уникальная", nil)
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if len(res.Sections) != 1 || res.Sections[0].ID != "tasks" {
			t.Fatalf("секции = %+v, ожидается только tasks", res.Sections)
		}
	})

	t.Run("нет совпадений", func(t *testing.T) {
		res, err := svc.Search("нет-такого", nil)
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if res.Sections == nil || len(res.Sections) != 0 {
			t.Fatalf("секции = %+v, ожидается пустой не-nil слайс", res.Sections)
		}
	})

	t.Run("непустые секции", func(t *testing.T) {
		res, err := svc.Search("маркер", nil)
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		for _, section := range res.Sections {
			if section.Results == nil || len(section.Results) == 0 {
				t.Fatalf("секция %q пустая", section.ID)
			}
		}
	})
}

func TestSearchSortedByIDAndLiteral(t *testing.T) {
	svc, db := newService(t)

	first := seedProject(t, db, "Alpha_Beta", "", "i", 1)
	seedProject(t, db, "AlphaXBeta", "", "i", 1)
	second := seedProject(t, db, "Alpha_Beta", "", "i", 1)

	res, err := svc.Search("a_b", []string{"projects"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Sections) != 1 || len(res.Sections[0].Results) != 2 {
		t.Fatalf("результаты = %+v", res)
	}
	results := res.Sections[0].Results
	if results[0].ID != first || results[1].ID != second {
		t.Fatalf("id = %d, %d, ожидается %d, %d", results[0].ID, results[1].ID, first, second)
	}

	res, err = svc.Search("Alpha Beta", []string{"projects"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Sections) != 0 {
		t.Fatalf("результаты = %+v, ожидается пустой (пробелы не нормализуются)", res.Sections)
	}
}

func TestSearchNoLimit(t *testing.T) {
	svc, db := newService(t)

	for i := 0; i < 150; i++ {
		seedProject(t, db, fmt.Sprintf("Массовый %03d", i), "", "i", 1)
		seedTask(t, db, fmt.Sprintf("Массовый %03d", i), "", "i", 0)
		seedStockpile(t, db, fmt.Sprintf("Массовый %03d", i), "overworld", "i")
	}

	res, err := svc.Search("массовый", nil)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Sections) != 3 {
		t.Fatalf("секций = %d, ожидается 3", len(res.Sections))
	}
	for _, section := range res.Sections {
		if len(section.Results) != 150 {
			t.Fatalf("секция %q: результатов = %d, ожидается 150", section.ID, len(section.Results))
		}
		for i := 1; i < len(section.Results); i++ {
			if section.Results[i-1].ID >= section.Results[i].ID {
				t.Fatalf("секция %q не отсортирована по ID", section.ID)
			}
		}
	}
}

func TestSearchPropagatesRepositoryError(t *testing.T) {
	db := testdb.New(t)
	svc := New(
		svcprojects.New(repoprojects.New(db)),
		svctasks.New(repotasks.New(db), nil, nil, nil),
		svcstockpiles.New(repostockpiles.New(db)),
	)
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	res, err := svc.Search("маркер", []string{"projects"})
	if err == nil || errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Search: err = %v, ожидается ошибка репозитория", err)
	}
	if res.Sections != nil || len(res.Sections) != 0 {
		t.Fatalf("результат = %+v, ожидается пустой", res)
	}
}
