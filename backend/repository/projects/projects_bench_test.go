package projects

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"backend/internal/benchdb"
	model "backend/model/projects"
)

var (
	benchProjectsSink      []*model.Project
	benchProjectsCountSink int64
)

func benchNewProjectsRepo(b *testing.B) (*ProjectsRepository, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(db), db
}

func benchSeedProjects(b *testing.B, db *sql.DB) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида проектов: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	projectIDs := make([]int64, 0, 300)
	for i := 0; i < 300; i++ {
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

	for i := 0; i < 600; i++ {
		projectID := projectIDs[i%len(projectIDs)]
		res, err := tx.Exec(
			`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, deleted)
			 VALUES (?, ?, ?, 0, 0, ?, ?, ?, 0)`,
			fmt.Sprintf("Задача %d", i+1), fmt.Sprintf("Описание задачи %d", i+1), "minecraft:stone",
			"minecraft:oak_log", int64(i%10), int64(100),
		)
		if err != nil {
			b.Fatalf("вставить активную задачу %d: %v", i, err)
		}
		taskID, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id активной задачи %d: %v", i, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
			projectID, taskID,
		); err != nil {
			b.Fatalf("связать активную задачу %d: %v", i, err)
		}
	}

	for i := 0; i < 100; i++ {
		projectID := projectIDs[i%len(projectIDs)]
		res, err := tx.Exec(
			`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, deleted)
			 VALUES (?, ?, ?, 0, 0, ?, ?, ?, 1)`,
			fmt.Sprintf("Удалённая задача %d", i+1), fmt.Sprintf("Описание удалённой задачи %d", i+1), "minecraft:stone",
			"minecraft:oak_log", int64(i%10), int64(100),
		)
		if err != nil {
			b.Fatalf("вставить удалённую задачу %d: %v", i, err)
		}
		taskID, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id удалённой задачи %d: %v", i, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
			projectID, taskID,
		); err != nil {
			b.Fatalf("связать удалённую задачу %d: %v", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид проектов: %v", err)
	}
}

func BenchmarkProjectsListPaged(b *testing.B) {
	repo, db := benchNewProjectsRepo(b)
	benchSeedProjects(b, db)
	cases := []struct {
		name  string
		query string
	}{
		{name: "без фильтра", query: ""},
		{name: "с фильтром", query: "проект 1"},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				items, err := repo.ListPaged(50, 0, tc.query)
				if err != nil {
					b.Fatalf("ListPaged: %v", err)
				}
				benchProjectsSink = items
			}
		})
	}
}

func BenchmarkProjectsCount(b *testing.B) {
	repo, db := benchNewProjectsRepo(b)
	benchSeedProjects(b, db)
	cases := []struct {
		name  string
		query string
	}{
		{name: "без фильтра", query: ""},
		{name: "с фильтром", query: "проект 1"},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				n, err := repo.Count(tc.query)
				if err != nil {
					b.Fatalf("Count: %v", err)
				}
				benchProjectsCountSink = n
			}
		})
	}
}

func BenchmarkProjectsSearch(b *testing.B) {
	repo, db := benchNewProjectsRepo(b)
	benchSeedProjects(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := repo.Search("проект 1")
		if err != nil {
			b.Fatalf("Search: %v", err)
		}
		benchProjectsSink = items
	}
}
