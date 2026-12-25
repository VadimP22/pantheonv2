package tasks

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	model "backend/model/tasks"
	regrepo "backend/repository/item_registry"
	resrepo "backend/repository/stockpile_resources"
	sprepo "backend/repository/stockpiles"
	tasksrepo "backend/repository/tasks"
	svcresources "backend/services/stockpile_resources"
	svcstockpiles "backend/services/stockpiles"
)

func concurrentTasksMigrationsDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("не удалось определить путь к тесту")
	}
	dir := filepath.Join(filepath.Dir(file), "..", "..", "migrations")
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatalf("вычислить путь миграций: %v", err)
	}
	return abs
}

func applyConcurrentTasksMigrations(t *testing.T, db *sql.DB) {
	t.Helper()
	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		t.Fatalf("драйвер миграций: %v", err)
	}
	sourceURL := "file://" + filepath.ToSlash(concurrentTasksMigrationsDir(t))
	m, err := migrate.NewWithDatabaseInstance(sourceURL, "sqlite", driver)
	if err != nil {
		t.Fatalf("инициализация миграций: %v", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("применить миграции: %v", err)
	}
}

func sqliteTestDSN(path string, busyTimeoutMS int, wal bool) string {
	values := url.Values{}
	values.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", busyTimeoutMS))
	values.Add("_pragma", "foreign_keys(ON)")
	if wal {
		values.Add("_pragma", "journal_mode(WAL)")
	}
	values.Set("_txlock", "immediate")
	return path + "?" + values.Encode()
}

func openConcurrentTasksDB(t *testing.T, busyTimeoutMS int, wal bool) (string, *sql.DB) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "concurrent.db")
	db, err := sql.Open("sqlite", sqliteTestDSN(path, busyTimeoutMS, wal))
	if err != nil {
		t.Fatalf("открыть БД: %v", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	t.Cleanup(func() { _ = db.Close() })
	applyConcurrentTasksMigrations(t, db)
	return path, db
}

func openConcurrentTasksHandle(t *testing.T, path string, busyTimeoutMS int, wal bool) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", sqliteTestDSN(path, busyTimeoutMS, wal))
	if err != nil {
		t.Fatalf("открыть дополнительную БД: %v", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func newConcurrentTasksService(db *sql.DB) *TasksService {
	reg := regrepo.New(db)
	resources := svcresources.New(resrepo.New(db), sprepo.New(db), reg)
	return New(tasksrepo.New(db), resources, reg, nil)
}

func TestConcurrentTaskDepositAndUpdateFileDB(t *testing.T) {
	path, admin := openConcurrentTasksDB(t, 5000, true)
	seedItem(t, admin, "minecraft:stick")
	sp := seedStockpile(t, admin)
	taskID := insertTaskRaw(t, admin, 0, "minecraft:stick", &sp, 0)
	const old = "2000-01-01T00:00:00Z"
	if _, err := admin.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
		t.Fatalf("обновить updated_at: %v", err)
	}

	const handles = 4
	svcs := make([]*TasksService, handles)
	for i := 0; i < handles; i++ {
		svcs[i] = newConcurrentTasksService(openConcurrentTasksHandle(t, path, 5000, true))
	}

	const goroutines = 20
	const perDeposit = 5
	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	start := make(chan struct{})
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			if i%2 == 0 {
				if _, err := svcs[i%handles].Deposit(taskID, perDeposit); err != nil {
					errs <- err
				}
				return
			}
			if _, err := svcs[i%handles].Update(taskID, model.UpdateTaskInput{
				Name:        ptr("новое имя"),
				Description: ptr("новое описание"),
			}); err != nil {
				errs <- err
			}
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("конкурентный Deposit/Update: %v", err)
	}

	var taskCount, resourceCount int64
	var taskName, taskDescription string
	if err := admin.QueryRow(
		"SELECT item_count, name, description FROM tasks WHERE id = ?", taskID,
	).Scan(&taskCount, &taskName, &taskDescription); err != nil {
		t.Fatalf("прочитать задачу: %v", err)
	}
	wantCount := int64((goroutines / 2) * perDeposit)
	if taskCount != wantCount {
		t.Fatalf("tasks.item_count = %d, ожидается %d", taskCount, wantCount)
	}
	if taskName != "новое имя" || taskDescription != "новое описание" {
		t.Fatalf("name=%q description=%q", taskName, taskDescription)
	}
	var rows int
	if err := admin.QueryRow(
		"SELECT COUNT(*), COALESCE(SUM(item_count), 0) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?",
		sp, "minecraft:stick",
	).Scan(&rows, &resourceCount); err != nil {
		t.Fatalf("прочитать ресурсы: %v", err)
	}
	if rows != 1 {
		t.Fatalf("строк ресурса = %d, ожидается 1", rows)
	}
	if resourceCount != wantCount {
		t.Fatalf("stockpile_resources.item_count = %d, ожидается %d", resourceCount, wantCount)
	}
	var updatedAt string
	if err := admin.QueryRow("SELECT updated_at FROM stockpiles WHERE id = ?", sp).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at: %v", err)
	}
	if updatedAt == old {
		t.Fatal("updated_at склада не обновлён")
	}
}

func TestConcurrentTaskUpdateAndStockpileDeleteFileDB(t *testing.T) {
	path, admin := openConcurrentTasksDB(t, 5000, true)
	seedItem(t, admin, "minecraft:stick")
	sp := seedStockpile(t, admin)
	resourceTaskID := insertTaskRaw(t, admin, 0, "minecraft:stick", &sp, 0)
	checkboxTaskID := insertTaskRaw(t, admin, 1, "", nil, 0)

	const handles = 4
	taskSvcs := make([]*TasksService, handles)
	spSvcs := make([]*svcstockpiles.StockpilesService, handles)
	for i := 0; i < handles; i++ {
		db := openConcurrentTasksHandle(t, path, 5000, true)
		taskSvcs[i] = newConcurrentTasksService(db)
		spSvcs[i] = svcstockpiles.New(sprepo.New(db))
	}

	const writers = 10
	var wg sync.WaitGroup
	errs := make(chan error, writers*3+handles)
	start := make(chan struct{})
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			for j := 0; j < 3; j++ {
				if i%2 == 0 {
					if _, err := taskSvcs[i%handles].Deposit(resourceTaskID, 1); err != nil {
						errs <- fmt.Errorf("Deposit: %w", err)
					}
					continue
				}
				if _, err := taskSvcs[i%handles].Update(checkboxTaskID, model.UpdateTaskInput{
					Name:        ptr("чек"),
					StockpileID: ptr(sp),
				}); err != nil && !errors.Is(err, ErrInvalidInput) && !errors.Is(err, ErrNotFound) {
					errs <- err
				}
			}
		}(i)
	}
	for i := 0; i < handles; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			if err := spSvcs[i].Delete(sp); !errors.Is(err, svcstockpiles.ErrConflict) {
				errs <- fmt.Errorf("Delete: ожидалась ErrConflict, получено %v", err)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("конкурентный Delete/Update/Deposit: %v", err)
	}

	var spRows, resourceRows int
	var resourceCount, taskItemCount int64
	var resourceStockpile, checkboxStockpile sql.NullInt64
	if err := admin.QueryRow("SELECT COUNT(*) FROM stockpiles WHERE id = ?", sp).Scan(&spRows); err != nil {
		t.Fatalf("посчитать склады: %v", err)
	}
	if err := admin.QueryRow(
		"SELECT COUNT(*), COALESCE(SUM(item_count), 0) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?",
		sp, "minecraft:stick",
	).Scan(&resourceRows, &resourceCount); err != nil {
		t.Fatalf("прочитать ресурсы: %v", err)
	}
	if err := admin.QueryRow("SELECT item_count FROM tasks WHERE id = ?", resourceTaskID).Scan(&taskItemCount); err != nil {
		t.Fatalf("прочитать item_count задачи: %v", err)
	}
	if err := admin.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", resourceTaskID).Scan(&resourceStockpile); err != nil {
		t.Fatalf("прочитать resource-задачу: %v", err)
	}
	if err := admin.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", checkboxTaskID).Scan(&checkboxStockpile); err != nil {
		t.Fatalf("прочитать checkbox-задачу: %v", err)
	}
	if spRows != 1 ||
		resourceRows != 1 || resourceCount != 15 || taskItemCount != 15 ||
		!resourceStockpile.Valid || resourceStockpile.Int64 != sp ||
		!checkboxStockpile.Valid || checkboxStockpile.Int64 != sp {
		t.Fatalf(
			"spRows=%d resourceRows=%d resourceCount=%d taskItemCount=%d resourceTask=%v checkboxTask=%v",
			spRows, resourceRows, resourceCount, taskItemCount, resourceStockpile, checkboxStockpile,
		)
	}
}

func TestConcurrentTaskCreateWithProjectAndDeleteFileDB(t *testing.T) {
	path, admin := openConcurrentTasksDB(t, 5000, true)
	seedItem(t, admin, "minecraft:stick")
	const old = "2000-01-01T00:00:00Z"
	res, err := admin.Exec(
		"INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES ('проект', '', '', 1, ?)",
		old,
	)
	if err != nil {
		t.Fatalf("засеять проект: %v", err)
	}
	projectID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id проекта: %v", err)
	}
	userRes, err := admin.Exec(
		"INSERT INTO users (nickname, password_hash, created_at) VALUES ('neo', 'x', '2026-01-01T00:00:00Z')",
	)
	if err != nil {
		t.Fatalf("засеять пользователя: %v", err)
	}
	userID, err := userRes.LastInsertId()
	if err != nil {
		t.Fatalf("id пользователя: %v", err)
	}

	const handles = 4
	svcs := make([]*TasksService, handles)
	for i := 0; i < handles; i++ {
		svcs[i] = newConcurrentTasksService(openConcurrentTasksHandle(t, path, 5000, true))
	}

	const count = 12
	var wg sync.WaitGroup
	ids := make(chan int64, count)
	errs := make(chan error, count)
	start := make(chan struct{})
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			createdTask, err := svcs[i%handles].Create(model.CreateTaskInput{
				Name:         "задача",
				IsCheckbox:   true,
				IconItemName: "minecraft:stick",
				ProjectID:    ptr(projectID),
			})
			if err != nil {
				errs <- err
				return
			}
			ids <- createdTask.ID
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	close(ids)
	for err := range errs {
		t.Errorf("конкурентный Create: %v", err)
	}
	created := make([]int64, 0, count)
	for id := range ids {
		created = append(created, id)
	}
	if len(created) != count {
		t.Fatalf("создано задач = %d, ожидается %d", len(created), count)
	}

	var links int
	if err := admin.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE project_id = ?", projectID).Scan(&links); err != nil {
		t.Fatalf("посчитать связи: %v", err)
	}
	if links != count {
		t.Fatalf("связей = %d, ожидается %d", links, count)
	}
	var updatedAt string
	if err := admin.QueryRow("SELECT updated_at FROM projects WHERE id = ?", projectID).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at: %v", err)
	}
	if updatedAt == old {
		t.Fatal("updated_at проекта не обновлён после Create")
	}

	for _, id := range created {
		if _, err := admin.Exec("INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", id, userID); err != nil {
			t.Fatalf("добавить участника: %v", err)
		}
	}
	if _, err := admin.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, projectID); err != nil {
		t.Fatalf("сбросить updated_at: %v", err)
	}

	var delWg sync.WaitGroup
	delErrs := make(chan error, count)
	delStart := make(chan struct{})
	for i, id := range created {
		delWg.Add(1)
		go func(i int, id int64) {
			defer delWg.Done()
			<-delStart
			if err := svcs[i%handles].Delete(id); err != nil {
				delErrs <- err
			}
		}(i, id)
	}
	close(delStart)
	delWg.Wait()
	close(delErrs)
	for err := range delErrs {
		t.Errorf("конкурентный Delete: %v", err)
	}

	var linksAfter, participantsAfter, deletedTasks int
	if err := admin.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE project_id = ? AND deleted = 0", projectID).Scan(&linksAfter); err != nil {
		t.Fatalf("посчитать связи после Delete: %v", err)
	}
	if err := admin.QueryRow("SELECT COUNT(*) FROM task_participants WHERE deleted = 0").Scan(&participantsAfter); err != nil {
		t.Fatalf("посчитать участников после Delete: %v", err)
	}
	if err := admin.QueryRow("SELECT COUNT(*) FROM tasks WHERE deleted = 1").Scan(&deletedTasks); err != nil {
		t.Fatalf("посчитать удалённые задачи: %v", err)
	}
	if err := admin.QueryRow("SELECT updated_at FROM projects WHERE id = ?", projectID).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at после Delete: %v", err)
	}
	if linksAfter != 0 || participantsAfter != 0 || deletedTasks != count || updatedAt == old {
		t.Fatalf("links=%d participants=%d deleted=%d updatedAt=%q", linksAfter, participantsAfter, deletedTasks, updatedAt)
	}
}
