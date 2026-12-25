package tasks

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"backend/internal/benchdb"
	model "backend/model/tasks"
)

var (
	benchTasksSink        []model.Task
	benchTasksCountSink   int64
	benchTasksIDSink      int64
	benchTasksTaskSink    model.Task
	benchTasksDeletedSink bool
)

type benchTasksSeed struct {
	stockpileID           int64
	activeTaskID          int64
	resourceTaskID        int64
	userID                int64
	projectID             int64
	secondProjectID       int64
	projectResourceTaskID int64
}

func benchNewTasksRepo(b *testing.B) (*TasksRepository, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(db), db
}

func benchSeedTasks(b *testing.B, db *sql.DB) benchTasksSeed {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида задач: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	projectIDs := make([]int64, 0, 50)
	for i := 0; i < 50; i++ {
		res, err := tx.Exec(
			"INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES (?, ?, ?, ?, ?)",
			fmt.Sprintf("Проект %d", i+1), "Описание", "minecraft:chest", 1, now,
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
	stockpileIDs := make([]int64, 0, 20)
	for i := 0; i < 20; i++ {
		res, err := tx.Exec(
			"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
			fmt.Sprintf("Склад %d", i+1), dimensions[i%len(dimensions)], "minecraft:chest", i, i, i, now,
		)
		if err != nil {
			b.Fatalf("вставить склад %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id склада %d: %v", i, err)
		}
		stockpileIDs = append(stockpileIDs, id)
	}

	res, err := tx.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		"Ресурсный склад", "overworld", "minecraft:chest", 0, 0, 0, now,
	)
	if err != nil {
		b.Fatalf("вставить ресурсный склад: %v", err)
	}
	resourceStockpileID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id ресурсного склада: %v", err)
	}

	userIDs := make([]int64, 0, 20)
	for i := 0; i < 20; i++ {
		res, err := tx.Exec(
			"INSERT INTO users (nickname, password_hash, created_at) VALUES (?, 'x', ?)",
			fmt.Sprintf("user%d", i+1), now,
		)
		if err != nil {
			b.Fatalf("вставить пользователя %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id пользователя %d: %v", i, err)
		}
		userIDs = append(userIDs, id)
	}

	activeIDs := make([]int64, 0, 900)
	var activeTaskID int64
	for i := 0; i < 1000; i++ {
		name := fmt.Sprintf("Задача %d", i+1)
		description := fmt.Sprintf("Описание задачи %d", i+1)
		if i%10 == 0 {
			description += " брёвно"
		}
		doneFlag := 0
		if i%3 == 0 {
			doneFlag = 1
		}
		deletedFlag := 0
		if i%10 == 9 {
			deletedFlag = 1
		}
		var stockpileValue any
		if i%10 < 6 {
			stockpileValue = stockpileIDs[i%len(stockpileIDs)]
		}
		res, err := tx.Exec(
			`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, stockpile_id, deleted)
			 VALUES (?, ?, ?, 0, ?, ?, ?, ?, ?, ?)`,
			name, description, "minecraft:stone", doneFlag, "minecraft:oak_log", int64(i%5), int64(10), stockpileValue, deletedFlag,
		)
		if err != nil {
			b.Fatalf("вставить задачу %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id задачи %d: %v", i, err)
		}
		if deletedFlag == 0 {
			activeIDs = append(activeIDs, id)
			if activeTaskID == 0 {
				activeTaskID = id
			}
		}
	}

	for i := 0; i < 800; i++ {
		if _, err := tx.Exec(
			"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
			projectIDs[i%len(projectIDs)], activeIDs[i],
		); err != nil {
			b.Fatalf("связать задачу %d с проектом: %v", activeIDs[i], err)
		}
	}

	for i := 0; i < 300; i++ {
		for j := 0; j < 2; j++ {
			if _, err := tx.Exec(
				"INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)",
				activeIDs[i], userIDs[(i+j)%len(userIDs)],
			); err != nil {
				b.Fatalf("добавить участника к задаче %d: %v", activeIDs[i], err)
			}
		}
	}

	res, err = tx.Exec(
		`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, stockpile_id, deleted)
		 VALUES (?, ?, ?, 0, 0, ?, 0, 10, ?, 0)`,
		"Ресурсная задача", "Внести ресурс на склад", "minecraft:oak_log", "minecraft:oak_log", resourceStockpileID,
	)
	if err != nil {
		b.Fatalf("вставить ресурсную задачу: %v", err)
	}
	resourceTaskID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id ресурсной задачи: %v", err)
	}

	res, err = tx.Exec(
		`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, stockpile_id, deleted)
		 VALUES (?, ?, ?, 0, 0, ?, 0, 10, ?, 0)`,
		"Проектная ресурсная задача", "Внести ресурс в проект", "minecraft:oak_log", "minecraft:oak_log", resourceStockpileID,
	)
	if err != nil {
		b.Fatalf("вставить проектную ресурсную задачу: %v", err)
	}
	projectResourceTaskID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id проектной ресурсной задачи: %v", err)
	}

	if _, err := tx.Exec(
		"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
		projectIDs[0], projectResourceTaskID,
	); err != nil {
		b.Fatalf("связать проектную ресурсную задачу с проектом: %v", err)
	}

	if _, err := tx.Exec(
		"INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', 'minecraft:oak_log', 'Дубовое бревно')",
	); err != nil {
		b.Fatalf("вставить локализацию ресурса: %v", err)
	}

	if _, err := tx.Exec(
		"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, 'minecraft:oak_log', 5)",
		resourceStockpileID,
	); err != nil {
		b.Fatalf("вставить запас ресурса на складе: %v", err)
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид задач: %v", err)
	}

	return benchTasksSeed{
		stockpileID:           resourceStockpileID,
		activeTaskID:          activeTaskID,
		resourceTaskID:        resourceTaskID,
		userID:                userIDs[0],
		projectID:             projectIDs[0],
		secondProjectID:       projectIDs[1],
		projectResourceTaskID: projectResourceTaskID,
	}
}

func benchTasksSeedDeletePool(b *testing.B, db *sql.DB, seed benchTasksSeed, count int) []int64 {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида удаляемых задач: %v", err)
	}
	defer tx.Rollback()

	ids := make([]int64, 0, count)
	for i := 0; i < count; i++ {
		res, err := tx.Exec(
			`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, stockpile_id, deleted)
			 VALUES (?, '', 'minecraft:stone', 1, 0, '', 0, 0, NULL, 0)`,
			fmt.Sprintf("Удаляемая задача %d", i+1),
		)
		if err != nil {
			b.Fatalf("вставить удаляемую задачу %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id удаляемой задачи %d: %v", i, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
			seed.projectID, id,
		); err != nil {
			b.Fatalf("связать удаляемую задачу %d с проектом: %v", id, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)",
			id, seed.userID,
		); err != nil {
			b.Fatalf("добавить участника к удаляемой задаче %d: %v", id, err)
		}
		ids = append(ids, id)
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид удаляемых задач: %v", err)
	}
	return ids
}

func benchTasksSeedFirstInsertPool(b *testing.B, db *sql.DB, count int) []int64 {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида первых пополнений: %v", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := tx.Exec(
		"INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', 'minecraft:oak_log', 'Дубовое бревно')",
	); err != nil {
		b.Fatalf("вставить локализацию ресурса: %v", err)
	}

	ids := make([]int64, 0, count)
	for i := 0; i < count; i++ {
		res, err := tx.Exec(
			"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, 'overworld', 'minecraft:chest', ?, ?, ?, ?)",
			fmt.Sprintf("Склад бенчмарка %d", i+1), i, i, i, now,
		)
		if err != nil {
			b.Fatalf("вставить склад бенчмарка %d: %v", i, err)
		}
		stockpileID, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id склада бенчмарка %d: %v", i, err)
		}
		res, err = tx.Exec(
			`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, stockpile_id, deleted)
			 VALUES (?, '', 'minecraft:oak_log', 0, 0, 'minecraft:oak_log', 0, 10, ?, 0)`,
			fmt.Sprintf("Задача первого пополнения %d", i+1), stockpileID,
		)
		if err != nil {
			b.Fatalf("вставить задачу первого пополнения %d: %v", i, err)
		}
		taskID, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id задачи первого пополнения %d: %v", i, err)
		}
		ids = append(ids, taskID)
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид первых пополнений: %v", err)
	}
	return ids
}

func BenchmarkTasksList(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	benchSeedTasks(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := repo.List()
		if err != nil {
			b.Fatalf("List: %v", err)
		}
		benchTasksSink = items
	}
}

func BenchmarkTasksListPaged(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	benchSeedTasks(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		page, err := repo.ListPage(50, 0, 0, false, nil, nil)
		if err != nil {
			b.Fatalf("ListPage: %v", err)
		}
		benchTasksSink = page.Items
	}
}

func BenchmarkTasksCount(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	benchSeedTasks(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		page, err := repo.ListPage(1, 0, 0, false, nil, nil)
		if err != nil {
			b.Fatalf("ListPage: %v", err)
		}
		benchTasksCountSink = page.Total
	}
}

func BenchmarkTasksSearch(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	benchSeedTasks(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := repo.Search("брёвно")
		if err != nil {
			b.Fatalf("Search: %v", err)
		}
		benchTasksSink = items
	}
}

func BenchmarkTasksCreate(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	seed := benchSeedTasks(b, db)
	stockpileID := seed.stockpileID

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		created, err := repo.CreateAtomic("Бенчмарк задача", "Описание", "minecraft:stone", false, false, "minecraft:stone", 0, 10, &stockpileID, nil)
		if err != nil {
			b.Fatalf("CreateAtomic: %v", err)
		}
		benchTasksIDSink = created.ID
	}
}

func BenchmarkTasksUpdate(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	seed := benchSeedTasks(b, db)
	name := "Обновлённая задача"
	itemCount := int64(42)
	in := model.UpdateTaskInput{Name: &name, ItemCount: &itemCount}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		updated, err := repo.UpdateAtomic(seed.activeTaskID, in)
		if err != nil {
			b.Fatalf("UpdateAtomic: %v", err)
		}
		benchTasksTaskSink = updated
	}
}

func BenchmarkTasksDeposit(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	seed := benchSeedTasks(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		task, err := repo.Deposit(seed.resourceTaskID, 1)
		if err != nil {
			b.Fatalf("Deposit: %v", err)
		}
		benchTasksTaskSink = task
	}
}

func BenchmarkTasksGetByID(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	seed := benchSeedTasks(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		task, err := repo.GetByID(seed.activeTaskID)
		if err != nil {
			b.Fatalf("GetByID: %v", err)
		}
		benchTasksTaskSink = *task
	}
}

func BenchmarkTasksDelete(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	seed := benchSeedTasks(b, db)
	ids := benchTasksSeedDeletePool(b, db, seed, b.N)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		deleted, err := repo.Delete(ids[i])
		if err != nil {
			b.Fatalf("Delete: %v", err)
		}
		if !deleted {
			b.Fatalf("Delete: задача %d не удалена", ids[i])
		}
		benchTasksDeletedSink = deleted
	}
}

func BenchmarkTasksListPageFilters(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	seed := benchSeedTasks(b, db)
	doneTrue := true
	doneFalse := false

	cases := []struct {
		name      string
		limit     int
		offset    int
		mine      bool
		projectID *int64
		done      *bool
	}{
		{name: "мои задачи", limit: 50, offset: 0, mine: true},
		{name: "по проекту", limit: 50, offset: 0, projectID: &seed.projectID},
		{name: "выполненные", limit: 50, offset: 0, done: &doneTrue},
		{name: "невыполненные", limit: 50, offset: 0, done: &doneFalse},
		{name: "проект, мои и статус", limit: 50, offset: 0, mine: true, projectID: &seed.projectID, done: &doneTrue},
		{name: "с ненулевым смещением", limit: 50, offset: 100},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				page, err := repo.ListPage(tc.limit, tc.offset, seed.userID, tc.mine, tc.projectID, tc.done)
				if err != nil {
					b.Fatalf("ListPage: %v", err)
				}
				benchTasksSink = page.Items
			}
		})
	}
}

func BenchmarkTasksCreateCheckbox(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	benchSeedTasks(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		created, err := repo.CreateAtomic("Бенчмарк чекбокс", "Описание", "minecraft:stick", true, false, "", 0, 0, nil, nil)
		if err != nil {
			b.Fatalf("CreateAtomic: %v", err)
		}
		benchTasksIDSink = created.ID
	}
}

func BenchmarkTasksCreateProjectLinked(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	seed := benchSeedTasks(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		created, err := repo.CreateAtomic(
			"Бенчмарк задача проекта",
			"Описание",
			"minecraft:oak_log",
			false,
			false,
			"minecraft:oak_log",
			0,
			10,
			&seed.stockpileID,
			&seed.projectID,
		)
		if err != nil {
			b.Fatalf("CreateAtomic: %v", err)
		}
		benchTasksIDSink = created.ID
	}
}

func BenchmarkTasksUpdateMetadata(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	seed := benchSeedTasks(b, db)
	description := "Обновлённое описание"
	done := true
	targetCount := int64(20)
	in := model.UpdateTaskInput{Description: &description, Done: &done, TargetItemCount: &targetCount}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		updated, err := repo.UpdateAtomic(seed.activeTaskID, in)
		if err != nil {
			b.Fatalf("UpdateAtomic: %v", err)
		}
		benchTasksTaskSink = updated
	}
}

func BenchmarkTasksUpdateItemIcon(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	seed := benchSeedTasks(b, db)
	itemID := "minecraft:stone"
	iconItemName := "minecraft:stick"
	in := model.UpdateTaskInput{ItemID: &itemID, IconItemName: &iconItemName}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		updated, err := repo.UpdateAtomic(seed.resourceTaskID, in)
		if err != nil {
			b.Fatalf("UpdateAtomic: %v", err)
		}
		benchTasksTaskSink = updated
	}
}

func BenchmarkTasksUpdateProject(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	seed := benchSeedTasks(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		target := seed.secondProjectID
		if i%2 == 1 {
			target = seed.projectID
		}
		updated, err := repo.UpdateAtomic(seed.activeTaskID, model.UpdateTaskInput{ProjectID: &target})
		if err != nil {
			b.Fatalf("UpdateAtomic: %v", err)
		}
		benchTasksTaskSink = updated
	}
}

func BenchmarkTasksDepositFirstInsert(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	taskIDs := benchTasksSeedFirstInsertPool(b, db, b.N)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		task, err := repo.Deposit(taskIDs[i], 1)
		if err != nil {
			b.Fatalf("Deposit: %v", err)
		}
		benchTasksTaskSink = task
	}
}

func BenchmarkTasksDepositProjectLinked(b *testing.B) {
	repo, db := benchNewTasksRepo(b)
	seed := benchSeedTasks(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		task, err := repo.Deposit(seed.projectResourceTaskID, 1)
		if err != nil {
			b.Fatalf("Deposit: %v", err)
		}
		benchTasksTaskSink = task
	}
}
