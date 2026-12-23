package global_search

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"backend/internal/benchdb"
	model "backend/model/global_search"
	repoprojects "backend/repository/projects"
	repostockpiles "backend/repository/stockpiles"
	repotasks "backend/repository/tasks"
	svcprojects "backend/services/projects"
	svcstockpiles "backend/services/stockpiles"
	svctasks "backend/services/tasks"
)

var benchGlobalSearchSink model.SearchResponse

func benchSeedGlobalSearch(b *testing.B, db *sql.DB) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида глобального поиска: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	projectIDs := make([]int64, 0, 200)
	for i := 0; i < 200; i++ {
		res, err := tx.Exec(
			"INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES (?, ?, ?, ?, ?)",
			fmt.Sprintf("Проект %d", i+1), fmt.Sprintf("Описание проекта %d", i+1), "minecraft:chest", i%3+1, now,
		)
		if err != nil {
			b.Fatalf("вставить проект %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id проекта %d: %v", i, err)
		}
		projectIDs = append(projectIDs, id)
	}

	dimensions := []string{"overworld", "nether", "end"}
	stockpileIDs := make([]int64, 0, 100)
	for i := 0; i < 100; i++ {
		res, err := tx.Exec(
			"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
			fmt.Sprintf("Склад %d", i+1), dimensions[i%len(dimensions)], "minecraft:chest", i, i*2, i*3, now,
		)
		if err != nil {
			b.Fatalf("вставить склад %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id склада %d: %v", i, err)
		}
		stockpileIDs = append(stockpileIDs, id)
		for j := 0; j < 5; j++ {
			if _, err := tx.Exec(
				"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
				id, fmt.Sprintf("minecraft:item_%d", j), int64((j+1)*10),
			); err != nil {
				b.Fatalf("вставить ресурс %d склада %d: %v", j, i, err)
			}
		}
	}

	for i := 0; i < 600; i++ {
		deletedFlag := 0
		if i%10 == 9 {
			deletedFlag = 1
		}
		res, err := tx.Exec(
			`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, stockpile_id, deleted)
			 VALUES (?, ?, ?, 0, 0, ?, ?, ?, ?, ?)`,
			fmt.Sprintf("Задача %d", i+1), fmt.Sprintf("Собрать ресурсы для проекта %d", i%200+1), "minecraft:stone",
			"minecraft:oak_log", int64(i%10), int64(100), stockpileIDs[i%len(stockpileIDs)], deletedFlag,
		)
		if err != nil {
			b.Fatalf("вставить задачу %d: %v", i, err)
		}
		taskID, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id задачи %d: %v", i, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
			projectIDs[i%len(projectIDs)], taskID,
		); err != nil {
			b.Fatalf("связать задачу %d: %v", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид глобального поиска: %v", err)
	}
}

func BenchmarkGlobalSearch(b *testing.B) {
	db := benchdb.New(b)
	benchSeedGlobalSearch(b, db)
	projects := svcprojects.New(repoprojects.New(db))
	tasks := svctasks.New(repotasks.New(db), nil, nil, projects)
	stockpiles := svcstockpiles.New(repostockpiles.New(db))
	svc := New(projects, tasks, stockpiles)
	cases := []struct {
		name       string
		query      string
		categories []string
	}{
		{name: "все категории", query: "проект", categories: nil},
		{name: "только склады", query: "склад", categories: []string{"stockpiles"}},
		{name: "нет совпадений", query: "нет-такого-значения", categories: nil},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				res, err := svc.Search(tc.query, tc.categories)
				if err != nil {
					b.Fatalf("Search: %v", err)
				}
				benchGlobalSearchSink = res
			}
		})
	}
}
