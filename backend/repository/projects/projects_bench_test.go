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

var (
	benchProjectsProjectSink  *model.Project
	benchProjectsVersionSink  string
	benchProjectsCreateIDSink int64
	benchProjectsUpdatedSink  bool
	benchProjectsErrSink      error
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

func benchProjectsProjectID(b *testing.B, db *sql.DB) int64 {
	b.Helper()

	var id int64
	if err := db.QueryRow("SELECT id FROM projects ORDER BY id LIMIT 1").Scan(&id); err != nil {
		b.Fatalf("получить id первого проекта: %v", err)
	}
	return id
}

func benchProjectsActiveTaskIDs(b *testing.B, db *sql.DB, projectID int64) []int64 {
	b.Helper()

	rows, err := db.Query(
		"SELECT pt.task_id FROM project_tasks pt JOIN tasks t ON t.id = pt.task_id WHERE pt.project_id = ? AND t.deleted = 0 ORDER BY pt.task_id",
		projectID,
	)
	if err != nil {
		b.Fatalf("прочитать активные задачи проекта: %v", err)
	}
	defer rows.Close()

	ids := make([]int64, 0, 2)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			b.Fatalf("просканировать активную задачу проекта: %v", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		b.Fatalf("итерация активных задач проекта: %v", err)
	}
	if len(ids) < 2 {
		b.Fatalf("активных задач проекта = %d, ожидается не менее 2", len(ids))
	}
	return ids
}

func benchSeedProjectsLink(b *testing.B, db *sql.DB, count int) (int64, []int64) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида привязки задач: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.Exec(
		"INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES (?, ?, ?, ?, ?)",
		"Проект задачи", "Описание проекта задачи", "minecraft:chest", 1, now,
	)
	if err != nil {
		b.Fatalf("вставить проект для привязки задач: %v", err)
	}
	projectID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id проекта для привязки задач: %v", err)
	}

	taskIDs := make([]int64, 0, count)
	for i := 0; i < count; i++ {
		res, err := tx.Exec(
			`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, deleted)
			 VALUES (?, ?, ?, 0, 0, ?, ?, ?, 0)`,
			fmt.Sprintf("Задача для привязки %d", i+1), fmt.Sprintf("Описание задачи для привязки %d", i+1), "minecraft:stone",
			"minecraft:oak_log", int64(i%10), int64(100),
		)
		if err != nil {
			b.Fatalf("вставить задачу для привязки %d: %v", i, err)
		}
		taskID, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id задачи для привязки %d: %v", i, err)
		}
		taskIDs = append(taskIDs, taskID)
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид привязки задач: %v", err)
	}
	return projectID, taskIDs
}

func BenchmarkProjectsListPagedOffset(b *testing.B) {
	repo, db := benchNewProjectsRepo(b)
	benchSeedProjects(b, db)
	cases := []struct {
		name   string
		query  string
		offset int
	}{
		{name: "без фильтра", query: "", offset: 150},
		{name: "с фильтром", query: "проект 1", offset: 50},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				items, err := repo.ListPaged(50, tc.offset, tc.query)
				if err != nil {
					b.Fatalf("ListPaged: %v", err)
				}
				benchProjectsSink = items
			}
		})
	}
}

func BenchmarkProjectsCountNoMatch(b *testing.B) {
	repo, db := benchNewProjectsRepo(b)
	benchSeedProjects(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n, err := repo.Count("нет-такого")
		if err != nil {
			b.Fatalf("Count: %v", err)
		}
		benchProjectsCountSink = n
	}
}

func BenchmarkProjectsSearchDescription(b *testing.B) {
	repo, db := benchNewProjectsRepo(b)
	benchSeedProjects(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := repo.Search("описание")
		if err != nil {
			b.Fatalf("Search: %v", err)
		}
		benchProjectsSink = items
	}
}

func BenchmarkProjectsSearchNoMatch(b *testing.B) {
	repo, db := benchNewProjectsRepo(b)
	benchSeedProjects(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := repo.Search("нет-такого")
		if err != nil {
			b.Fatalf("Search: %v", err)
		}
		benchProjectsSink = items
	}
}

func BenchmarkProjectsGetByID(b *testing.B) {
	repo, db := benchNewProjectsRepo(b)
	benchSeedProjects(b, db)
	projectID := benchProjectsProjectID(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		project, err := repo.GetByID(projectID)
		if err != nil {
			b.Fatalf("GetByID: %v", err)
		}
		benchProjectsProjectSink = project
	}
}

func BenchmarkProjectsGetByIDWithVersion(b *testing.B) {
	repo, db := benchNewProjectsRepo(b)
	benchSeedProjects(b, db)
	projectID := benchProjectsProjectID(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		project, version, err := repo.GetByIDWithVersion(projectID)
		if err != nil {
			b.Fatalf("GetByIDWithVersion: %v", err)
		}
		benchProjectsProjectSink = project
		benchProjectsVersionSink = version
	}
}

func BenchmarkProjectsCreate(b *testing.B) {
	repo, _ := benchNewProjectsRepo(b)
	in := model.CreateProjectInput{
		Name:        "Бенчмарк проект",
		Description: "Описание",
		IconID:      "minecraft:chest",
		Priority:    2,
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := repo.Create(&in); err != nil {
			b.Fatalf("Create: %v", err)
		}
		benchProjectsCreateIDSink = in.ID
	}
}

func BenchmarkProjectsCreateWithVersion(b *testing.B) {
	repo, _ := benchNewProjectsRepo(b)
	in := model.CreateProjectInput{
		Name:        "Бенчмарк проект",
		Description: "Описание",
		IconID:      "minecraft:chest",
		Priority:    2,
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		version, err := repo.CreateWithVersion(&in)
		if err != nil {
			b.Fatalf("CreateWithVersion: %v", err)
		}
		benchProjectsVersionSink = version
		benchProjectsCreateIDSink = in.ID
	}
}

func BenchmarkProjectsUpdate(b *testing.B) {
	repo, db := benchNewProjectsRepo(b)
	benchSeedProjects(b, db)
	projectID := benchProjectsProjectID(b, db)
	description := "обновлённое описание"
	in := model.UpdateProjectInput{Description: &description}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		updated, err := repo.Update(projectID, in)
		if err != nil {
			b.Fatalf("Update: %v", err)
		}
		benchProjectsUpdatedSink = updated
	}
}

func BenchmarkProjectsSave(b *testing.B) {
	repo, db := benchNewProjectsRepo(b)
	benchSeedProjects(b, db)
	projectID := benchProjectsProjectID(b, db)
	taskIDs := benchProjectsActiveTaskIDs(b, db, projectID)
	_, version, err := repo.GetByIDWithVersion(projectID)
	if err != nil {
		b.Fatalf("GetByIDWithVersion: %v", err)
	}
	description := "обновлённое описание"
	fields := model.UpdateProjectInput{Description: &description}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		project, nextVersion, err := repo.Save(projectID, fields, &taskIDs, version)
		if err != nil {
			b.Fatalf("Save: %v", err)
		}
		version = nextVersion
		benchProjectsProjectSink = project
		benchProjectsVersionSink = nextVersion
	}
}

func BenchmarkProjectsReplaceTasks(b *testing.B) {
	repo, db := benchNewProjectsRepo(b)
	benchSeedProjects(b, db)
	projectID := benchProjectsProjectID(b, db)
	taskIDs := benchProjectsActiveTaskIDs(b, db, projectID)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := repo.ReplaceTasks(projectID, taskIDs)
		if err != nil {
			b.Fatalf("ReplaceTasks: %v", err)
		}
		benchProjectsErrSink = err
	}
}

func BenchmarkProjectsLinkTask(b *testing.B) {
	repo, db := benchNewProjectsRepo(b)
	projectID, taskIDs := benchSeedProjectsLink(b, db, b.N)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := repo.LinkTask(projectID, taskIDs[i])
		if err != nil {
			b.Fatalf("LinkTask %d: %v", taskIDs[i], err)
		}
		benchProjectsErrSink = err
	}
}
