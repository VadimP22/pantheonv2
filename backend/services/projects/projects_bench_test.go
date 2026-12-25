package projects

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"backend/internal/benchdb"
	model "backend/model/projects"
	repo "backend/repository/projects"
)

var (
	benchProjectsServiceProjectSink  model.Project
	benchProjectsServiceVersionSink  string
	benchProjectsServiceProjectsSink []*model.Project
	benchProjectsServiceCountSink    int64
	benchProjectsServiceErrSink      error
)

type benchProjectsServiceSeed struct {
	projectID       int64
	taskIDs         []int64
	unlinkedTaskIDs []int64
}

func benchNewProjectsService(b *testing.B) (*ProjectsService, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(repo.New(db)), db
}

func benchSeedProjectsService(b *testing.B, db *sql.DB, extraUnlinked int) benchProjectsServiceSeed {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида сервиса проектов: %v", err)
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
			b.Fatalf("вставить проект сервиса %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id проекта сервиса %d: %v", i, err)
		}
		projectIDs = append(projectIDs, id)
	}

	targetProjectID := projectIDs[0]
	taskIDs := make([]int64, 0, 2)
	for i := 0; i < 600; i++ {
		projectID := projectIDs[i%len(projectIDs)]
		res, err := tx.Exec(
			`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, deleted)
			 VALUES (?, ?, ?, 0, 0, ?, ?, ?, 0)`,
			fmt.Sprintf("Задача %d", i+1), fmt.Sprintf("Описание задачи %d", i+1), "minecraft:stone",
			"minecraft:oak_log", int64(i%10), int64(100),
		)
		if err != nil {
			b.Fatalf("вставить активную задачу сервиса %d: %v", i, err)
		}
		taskID, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id активной задачи сервиса %d: %v", i, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
			projectID, taskID,
		); err != nil {
			b.Fatalf("связать активную задачу сервиса %d: %v", i, err)
		}
		if projectID == targetProjectID {
			taskIDs = append(taskIDs, taskID)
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
			b.Fatalf("вставить удалённую задачу сервиса %d: %v", i, err)
		}
		taskID, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id удалённой задачи сервиса %d: %v", i, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
			projectID, taskID,
		); err != nil {
			b.Fatalf("связать удалённую задачу сервиса %d: %v", i, err)
		}
	}

	unlinkedTaskIDs := make([]int64, 0, extraUnlinked)
	for i := 0; i < extraUnlinked; i++ {
		res, err := tx.Exec(
			`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, deleted)
			 VALUES (?, ?, ?, 0, 0, ?, ?, ?, 0)`,
			fmt.Sprintf("Свободная задача %d", i+1), fmt.Sprintf("Описание свободной задачи %d", i+1), "minecraft:stone",
			"minecraft:oak_log", int64(i%10), int64(100),
		)
		if err != nil {
			b.Fatalf("вставить свободную задачу сервиса %d: %v", i, err)
		}
		taskID, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id свободной задачи сервиса %d: %v", i, err)
		}
		unlinkedTaskIDs = append(unlinkedTaskIDs, taskID)
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид сервиса проектов: %v", err)
	}
	if len(taskIDs) < 2 {
		b.Fatalf("активных задач целевого проекта = %d, ожидается не менее 2", len(taskIDs))
	}
	return benchProjectsServiceSeed{
		projectID:       targetProjectID,
		taskIDs:         taskIDs,
		unlinkedTaskIDs: unlinkedTaskIDs,
	}
}

func BenchmarkProjectsServiceCreate(b *testing.B) {
	svc, _ := benchNewProjectsService(b)
	in := model.CreateProjectInput{
		Name:        "Бенчмарк проект",
		Description: "Описание",
		IconID:      "minecraft:chest",
		Priority:    2,
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		created, err := svc.Create(in)
		if err != nil {
			b.Fatalf("Create: %v", err)
		}
		benchProjectsServiceProjectSink = created
	}
}

func BenchmarkProjectsServiceCreateWithVersion(b *testing.B) {
	svc, _ := benchNewProjectsService(b)
	in := model.CreateProjectInput{
		Name:        "Бенчмарк проект",
		Description: "Описание",
		IconID:      "minecraft:chest",
		Priority:    2,
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		created, version, err := svc.CreateWithVersion(in)
		if err != nil {
			b.Fatalf("CreateWithVersion: %v", err)
		}
		benchProjectsServiceProjectSink = created
		benchProjectsServiceVersionSink = version
	}
}

func BenchmarkProjectsServiceGetByID(b *testing.B) {
	svc, db := benchNewProjectsService(b)
	seed := benchSeedProjectsService(b, db, 0)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		project, err := svc.GetByID(seed.projectID)
		if err != nil {
			b.Fatalf("GetByID: %v", err)
		}
		benchProjectsServiceProjectSink = project
	}
}

func BenchmarkProjectsServiceGetByIDWithVersion(b *testing.B) {
	svc, db := benchNewProjectsService(b)
	seed := benchSeedProjectsService(b, db, 0)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		project, version, err := svc.GetByIDWithVersion(seed.projectID)
		if err != nil {
			b.Fatalf("GetByIDWithVersion: %v", err)
		}
		benchProjectsServiceProjectSink = project
		benchProjectsServiceVersionSink = version
	}
}

func BenchmarkProjectsServiceListPaged(b *testing.B) {
	svc, db := benchNewProjectsService(b)
	benchSeedProjectsService(b, db, 0)
	cases := []struct {
		name  string
		query string
	}{
		{name: "без фильтра", query: ""},
		{name: "с фильтром и пробелами", query: "  проект 1  "},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				items, err := svc.ListPaged(50, 50, tc.query)
				if err != nil {
					b.Fatalf("ListPaged: %v", err)
				}
				benchProjectsServiceProjectsSink = items
			}
		})
	}
}

func BenchmarkProjectsServiceCount(b *testing.B) {
	svc, db := benchNewProjectsService(b)
	benchSeedProjectsService(b, db, 0)
	cases := []struct {
		name  string
		query string
	}{
		{name: "без фильтра", query: ""},
		{name: "с фильтром и пробелами", query: "  проект 1  "},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				total, err := svc.Count(tc.query)
				if err != nil {
					b.Fatalf("Count: %v", err)
				}
				benchProjectsServiceCountSink = total
			}
		})
	}
}

func BenchmarkProjectsServiceSearch(b *testing.B) {
	svc, db := benchNewProjectsService(b)
	benchSeedProjectsService(b, db, 0)
	cases := []struct {
		name  string
		query string
	}{
		{name: "по имени с пробелами", query: "  проект 1  "},
		{name: "по описанию с пробелами", query: "  описание  "},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				items, err := svc.Search(tc.query)
				if err != nil {
					b.Fatalf("Search: %v", err)
				}
				benchProjectsServiceProjectsSink = items
			}
		})
	}
}

func BenchmarkProjectsServiceUpdate(b *testing.B) {
	svc, db := benchNewProjectsService(b)
	seed := benchSeedProjectsService(b, db, 0)
	description := "обновлённое описание"
	fields := model.UpdateProjectInput{Description: &description}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		updated, err := svc.Update(seed.projectID, fields)
		if err != nil {
			b.Fatalf("Update: %v", err)
		}
		benchProjectsServiceProjectSink = updated
	}
}

func BenchmarkProjectsServiceSave(b *testing.B) {
	svc, db := benchNewProjectsService(b)
	seed := benchSeedProjectsService(b, db, 0)
	taskIDs := []int64{seed.taskIDs[1], seed.taskIDs[0], seed.taskIDs[1]}
	_, version, err := svc.GetByIDWithVersion(seed.projectID)
	if err != nil {
		b.Fatalf("GetByIDWithVersion: %v", err)
	}
	description := "обновлённое описание"
	fields := model.UpdateProjectInput{Description: &description}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		project, nextVersion, err := svc.Save(seed.projectID, fields, &taskIDs, &version)
		if err != nil {
			b.Fatalf("Save: %v", err)
		}
		version = nextVersion
		benchProjectsServiceProjectSink = project
		benchProjectsServiceVersionSink = nextVersion
	}
}

func BenchmarkProjectsServiceReplaceTasks(b *testing.B) {
	svc, db := benchNewProjectsService(b)
	seed := benchSeedProjectsService(b, db, 0)
	taskIDs := []int64{seed.taskIDs[1], seed.taskIDs[0], seed.taskIDs[1]}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		project, err := svc.ReplaceTasks(seed.projectID, taskIDs)
		if err != nil {
			b.Fatalf("ReplaceTasks: %v", err)
		}
		benchProjectsServiceProjectSink = project
	}
}

func BenchmarkProjectsServiceLinkTask(b *testing.B) {
	svc, db := benchNewProjectsService(b)
	seed := benchSeedProjectsService(b, db, b.N)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := svc.LinkTask(seed.projectID, seed.unlinkedTaskIDs[i])
		if err != nil {
			b.Fatalf("LinkTask %d: %v", seed.unlinkedTaskIDs[i], err)
		}
		benchProjectsServiceErrSink = err
	}
}
