package tasks

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	model "backend/model/tasks"
)

func TestCreateAtomicWithProject(t *testing.T) {
	t.Run("создаёт связь и обновляет проект", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := seedProject(t, db, "проект")
		const old = "2000-01-01T00:00:00Z"
		if _, err := db.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, projectID); err != nil {
			t.Fatalf("обновить updated_at: %v", err)
		}

		id, err := r.CreateAtomic("задача", "", "minecraft:stick", true, false, "", 0, 0, nil, &projectID)
		if err != nil {
			t.Fatalf("CreateAtomic: %v", err)
		}

		var links int
		if err := db.QueryRow(
			"SELECT COUNT(*) FROM project_tasks WHERE project_id = ? AND task_id = ?", projectID, id,
		).Scan(&links); err != nil {
			t.Fatalf("проверить связь: %v", err)
		}
		if links != 1 {
			t.Fatalf("связей = %d, ожидается 1", links)
		}

		var updatedAt string
		if err := db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", projectID).Scan(&updatedAt); err != nil {
			t.Fatalf("прочитать updated_at проекта: %v", err)
		}
		if updatedAt == old {
			t.Fatal("updated_at проекта не обновлён")
		}
		if _, err := time.Parse(time.RFC3339, updatedAt); err != nil {
			t.Fatalf("updated_at = %q не RFC3339: %v", updatedAt, err)
		}

		got, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.ProjectID == nil || *got.ProjectID != projectID {
			t.Fatalf("ProjectID = %v, ожидается %d", got.ProjectID, projectID)
		}
	})

	t.Run("неизвестный проект", func(t *testing.T) {
		r, db := newRepo(t)
		_, err := r.CreateAtomic("задача", "", "minecraft:stick", true, false, "", 0, 0, nil, ptr(int64(999)))
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&n); err != nil {
			t.Fatalf("посчитать задачи: %v", err)
		}
		if n != 0 {
			t.Fatalf("задач = %d, ожидается 0", n)
		}
	})

	t.Run("откат при ошибке обновления проекта", func(t *testing.T) {
		r, db := newRepo(t)
		projectID := seedProject(t, db, "проект")
		if _, err := db.Exec(
			`CREATE TRIGGER fail_project_update BEFORE UPDATE ON projects
			 BEGIN SELECT RAISE(ABORT, 'boom'); END`,
		); err != nil {
			t.Fatalf("создать триггер: %v", err)
		}

		if _, err := r.CreateAtomic("задача", "", "minecraft:stick", true, false, "", 0, 0, nil, &projectID); err == nil {
			t.Fatal("ожидалась ошибка транзакции")
		}

		var tasksCount, linksCount int
		if err := db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&tasksCount); err != nil {
			t.Fatalf("посчитать задачи: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks").Scan(&linksCount); err != nil {
			t.Fatalf("посчитать связи: %v", err)
		}
		if tasksCount != 0 || linksCount != 0 {
			t.Fatalf("после отката tasks=%d links=%d, ожидается 0/0", tasksCount, linksCount)
		}
	})
}

func TestCreateAtomicStockpileValidation(t *testing.T) {
	r, db := newRepo(t)
	sp := seedStockpile(t, db, "склад")

	id, err := r.CreateAtomic("чек", "", "minecraft:stick", true, false, "", 0, 0, &sp, nil)
	if err != nil {
		t.Fatalf("checkbox с существующим складом: %v", err)
	}
	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.StockpileID == nil || *got.StockpileID != sp {
		t.Fatalf("StockpileID = %v, ожидается %d", got.StockpileID, sp)
	}

	if _, err := r.CreateAtomic("чек", "", "minecraft:stick", true, false, "", 0, 0, ptr(int64(999)), nil); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("checkbox с неизвестным складом: ожидалась ErrInvalidInput, получено %v", err)
	}

	id, err = r.CreateAtomic("чек", "", "minecraft:stick", true, false, "", 0, 0, nil, nil)
	if err != nil {
		t.Fatalf("checkbox без склада: %v", err)
	}
	got, err = r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID без склада: %v", err)
	}
	if got.StockpileID != nil {
		t.Fatalf("StockpileID = %v, ожидается nil", got.StockpileID)
	}
}

func TestDeleteAtomicCleanup(t *testing.T) {
	r, db := newRepo(t)
	taskID := seedTask(t, db, "задача", false, 0)
	projectID := seedProject(t, db, "проект")
	linkTaskToProject(t, db, projectID, taskID)
	userID := seedUser(t, db, "neo")
	addParticipant(t, db, taskID, userID)

	const old = "2000-01-01T00:00:00Z"
	if _, err := db.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, projectID); err != nil {
		t.Fatalf("обновить updated_at: %v", err)
	}

	ok, err := r.Delete(taskID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !ok {
		t.Fatal("Delete вернул false")
	}

	var deleted int
	if err := db.QueryRow("SELECT deleted FROM tasks WHERE id = ?", taskID).Scan(&deleted); err != nil {
		t.Fatalf("прочитать deleted: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("deleted = %d, ожидается 1", deleted)
	}
	var links, participants int
	if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ?", taskID).Scan(&links); err != nil {
		t.Fatalf("посчитать связи: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM task_participants WHERE task_id = ?", taskID).Scan(&participants); err != nil {
		t.Fatalf("посчитать участников: %v", err)
	}
	if links != 0 || participants != 0 {
		t.Fatalf("links=%d participants=%d, ожидается 0/0", links, participants)
	}
	var updatedAt string
	if err := db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", projectID).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at проекта: %v", err)
	}
	if updatedAt == old {
		t.Fatal("updated_at проекта не обновлён")
	}

	if _, err := db.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, projectID); err != nil {
		t.Fatalf("сбросить updated_at: %v", err)
	}
	ok, err = r.Delete(taskID)
	if err != nil {
		t.Fatalf("повторный Delete: %v", err)
	}
	if ok {
		t.Fatal("повторный Delete вернул true")
	}
	if err := db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", projectID).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at после повторного Delete: %v", err)
	}
	if updatedAt != old {
		t.Fatalf("повторный Delete изменил updated_at: %q", updatedAt)
	}
}

func TestDeleteAtomicRollbackOnParticipantError(t *testing.T) {
	r, db := newRepo(t)
	taskID := seedTask(t, db, "задача", false, 0)
	projectID := seedProject(t, db, "проект")
	linkTaskToProject(t, db, projectID, taskID)
	userID := seedUser(t, db, "neo")
	addParticipant(t, db, taskID, userID)

	const old = "2000-01-01T00:00:00Z"
	if _, err := db.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, projectID); err != nil {
		t.Fatalf("обновить updated_at: %v", err)
	}
	if _, err := db.Exec(
		`CREATE TRIGGER fail_participant_delete BEFORE DELETE ON task_participants
		 BEGIN SELECT RAISE(ABORT, 'boom'); END`,
	); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}

	ok, err := r.Delete(taskID)
	if err == nil {
		t.Fatal("ожидалась ошибка удаления участника")
	}
	if ok {
		t.Fatal("Delete вернул true при ошибке")
	}

	var deleted, links, participants int
	var updatedAt string
	if err := db.QueryRow("SELECT deleted FROM tasks WHERE id = ?", taskID).Scan(&deleted); err != nil {
		t.Fatalf("прочитать deleted: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ?", taskID).Scan(&links); err != nil {
		t.Fatalf("посчитать связи: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM task_participants WHERE task_id = ?", taskID).Scan(&participants); err != nil {
		t.Fatalf("посчитать участников: %v", err)
	}
	if err := db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", projectID).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at: %v", err)
	}
	if deleted != 0 || links != 1 || participants != 1 || updatedAt != old {
		t.Fatalf("после отката deleted=%d links=%d participants=%d updated_at=%q", deleted, links, participants, updatedAt)
	}
}

func seedLocalization(t *testing.T, db *sql.DB, itemID, name string) {
	t.Helper()
	if _, err := db.Exec(
		"INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', ?, ?)", itemID, name,
	); err != nil {
		t.Fatalf("засеять предмет %q: %v", itemID, err)
	}
}

func seedRawResourceTask(t *testing.T, db *sql.DB, itemID string, stockpileID int64) int64 {
	t.Helper()
	res, err := db.Exec(
		`INSERT INTO tasks (name, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, stockpile_id, deleted)
		 VALUES ('t', 'minecraft:stick', 0, 0, ?, 0, 0, ?, 0)`,
		itemID, stockpileID,
	)
	if err != nil {
		t.Fatalf("засеять задачу: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id задачи: %v", err)
	}
	return id
}

func TestDepositAtomicTrimmedKeyAndRollback(t *testing.T) {
	t.Run("trimmed item_id и снимок", func(t *testing.T) {
		r, db := newRepo(t)
		seedLocalization(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		taskID := seedRawResourceTask(t, db, "  minecraft:stick  ", sp)
		projectID := seedProject(t, db, "проект")
		linkTaskToProject(t, db, projectID, taskID)

		const old = "2000-01-01T00:00:00Z"
		if _, err := db.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
			t.Fatalf("обновить updated_at склада: %v", err)
		}

		got, err := r.Deposit(taskID, 4)
		if err != nil {
			t.Fatalf("Deposit: %v", err)
		}
		if got.ItemCount != 4 {
			t.Fatalf("ItemCount = %d, ожидается 4", got.ItemCount)
		}
		if got.ProjectID == nil || *got.ProjectID != projectID {
			t.Fatalf("ProjectID = %v, ожидается %d", got.ProjectID, projectID)
		}

		var resourceItem string
		var resourceCount int64
		if err := db.QueryRow(
			"SELECT item_id, item_count FROM stockpile_resources WHERE stockpile_id = ?", sp,
		).Scan(&resourceItem, &resourceCount); err != nil {
			t.Fatalf("прочитать ресурс: %v", err)
		}
		if resourceItem != "minecraft:stick" || resourceCount != 4 {
			t.Fatalf("ресурс = (%q,%d), ожидается (minecraft:stick,4)", resourceItem, resourceCount)
		}
		var rows int
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ?", sp).Scan(&rows); err != nil {
			t.Fatalf("посчитать ресурсы: %v", err)
		}
		if rows != 1 {
			t.Fatalf("строк ресурса = %d, ожидается 1", rows)
		}

		var rawItem string
		if err := db.QueryRow("SELECT item_id FROM tasks WHERE id = ?", taskID).Scan(&rawItem); err != nil {
			t.Fatalf("прочитать item_id задачи: %v", err)
		}
		if rawItem != "  minecraft:stick  " {
			t.Fatalf("item_id задачи = %q, ожидается исходное значение", rawItem)
		}

		var updatedAt string
		if err := db.QueryRow("SELECT updated_at FROM stockpiles WHERE id = ?", sp).Scan(&updatedAt); err != nil {
			t.Fatalf("прочитать updated_at склада: %v", err)
		}
		if updatedAt == old {
			t.Fatal("updated_at склада не обновлён")
		}
		if _, err := time.Parse(time.RFC3339, updatedAt); err != nil {
			t.Fatalf("updated_at = %q не RFC3339: %v", updatedAt, err)
		}

		got, err = r.Deposit(taskID, 3)
		if err != nil {
			t.Fatalf("второй Deposit: %v", err)
		}
		if got.ItemCount != 7 {
			t.Fatalf("ItemCount = %d, ожидается 7", got.ItemCount)
		}
		if err := db.QueryRow("SELECT item_count FROM stockpile_resources WHERE stockpile_id = ?", sp).Scan(&resourceCount); err != nil {
			t.Fatalf("прочитать ресурс после второго Deposit: %v", err)
		}
		if resourceCount != 7 {
			t.Fatalf("ресурс = %d, ожидается 7", resourceCount)
		}
	})

	t.Run("откат при ошибке обновления склада", func(t *testing.T) {
		r, db := newRepo(t)
		seedLocalization(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		taskID := seedRawResourceTask(t, db, "minecraft:stick", sp)
		const old = "2000-01-01T00:00:00Z"
		if _, err := db.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
			t.Fatalf("обновить updated_at склада: %v", err)
		}
		if _, err := db.Exec(
			`CREATE TRIGGER fail_stockpile_touch BEFORE UPDATE ON stockpiles
			 BEGIN SELECT RAISE(ABORT, 'boom'); END`,
		); err != nil {
			t.Fatalf("создать триггер: %v", err)
		}

		if _, err := r.Deposit(taskID, 4); err == nil {
			t.Fatal("ожидалась ошибка транзакции")
		}

		var resources int
		var taskCount int64
		var updatedAt string
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ?", sp).Scan(&resources); err != nil {
			t.Fatalf("посчитать ресурсы: %v", err)
		}
		if err := db.QueryRow("SELECT item_count FROM tasks WHERE id = ?", taskID).Scan(&taskCount); err != nil {
			t.Fatalf("прочитать item_count задачи: %v", err)
		}
		if err := db.QueryRow("SELECT updated_at FROM stockpiles WHERE id = ?", sp).Scan(&updatedAt); err != nil {
			t.Fatalf("прочитать updated_at склада: %v", err)
		}
		if resources != 0 || taskCount != 0 || updatedAt != old {
			t.Fatalf("после отката resources=%d taskCount=%d updatedAt=%q", resources, taskCount, updatedAt)
		}
	})
}

func TestDepositAtomicValidationErrors(t *testing.T) {
	r, db := newRepo(t)
	seedLocalization(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db, "склад")

	checkboxID := seedTask(t, db, "чек", false, 0)
	if _, err := db.Exec(
		"UPDATE tasks SET is_checkbox = 1, icon_item_name = 'minecraft:stick', item_id = '' WHERE id = ?", checkboxID,
	); err != nil {
		t.Fatalf("сделать checkbox: %v", err)
	}
	if _, err := r.Deposit(checkboxID, 1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("checkbox: ожидалась ErrInvalidInput, получено %v", err)
	}

	noStockpileID := seedRawResourceTask(t, db, "minecraft:stick", 0)
	if _, err := db.Exec("UPDATE tasks SET stockpile_id = NULL WHERE id = ?", noStockpileID); err != nil {
		t.Fatalf("очистить склад: %v", err)
	}
	if _, err := r.Deposit(noStockpileID, 1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("без склада: ожидалась ErrInvalidInput, получено %v", err)
	}

	missingStockpileID := seedRawResourceTask(t, db, "minecraft:stick", 999)
	if _, err := r.Deposit(missingStockpileID, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("отсутствующий склад: ожидалась ErrNotFound, получено %v", err)
	}

	emptyItemID := seedRawResourceTask(t, db, "   ", sp)
	if _, err := r.Deposit(emptyItemID, 1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("пустой item: ожидалась ErrInvalidInput, получено %v", err)
	}

	unknownItemID := seedRawResourceTask(t, db, "minecraft:unknown", sp)
	if _, err := r.Deposit(unknownItemID, 1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("неизвестный item: ожидалась ErrInvalidInput, получено %v", err)
	}

	if _, err := r.Deposit(999, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("нет задачи: ожидалась ErrNotFound, получено %v", err)
	}

	var resources int
	if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources").Scan(&resources); err != nil {
		t.Fatalf("посчитать ресурсы: %v", err)
	}
	if resources != 0 {
		t.Fatalf("ресурсов = %d, ожидается 0", resources)
	}
}

func TestUpdateAtomicPartialAndInvariants(t *testing.T) {
	r, db := newRepo(t)
	seedLocalization(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db, "склад")
	taskID := seedRawResourceTask(t, db, "minecraft:stick", sp)
	if _, err := db.Exec("UPDATE tasks SET item_count = 5, icon_item_name = 'minecraft:stick' WHERE id = ?", taskID); err != nil {
		t.Fatalf("подготовить задачу: %v", err)
	}

	got, err := r.UpdateAtomic(taskID, model.UpdateTaskInput{Name: ptr("новое имя")})
	if err != nil {
		t.Fatalf("UpdateAtomic: %v", err)
	}
	if got.Name != "новое имя" || got.ItemCount != 5 {
		t.Fatalf("состояние = %+v, ожидается имя и item_count=5", got)
	}
	got, err = r.UpdateAtomic(taskID, model.UpdateTaskInput{ItemCount: ptr(int64(9))})
	if err != nil {
		t.Fatalf("UpdateAtomic ItemCount: %v", err)
	}
	if got.ItemCount != 9 {
		t.Fatalf("ItemCount = %d, ожидается 9", got.ItemCount)
	}

	if _, err := r.UpdateAtomic(taskID, model.UpdateTaskInput{StockpileID: ptr(int64(999))}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("неизвестный склад: ожидалась ErrInvalidInput, получено %v", err)
	}
	if _, err := r.UpdateAtomic(taskID, model.UpdateTaskInput{ItemID: ptr("   ")}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("пустой item_id: ожидалась ErrInvalidInput, получено %v", err)
	}

	emptyCheckbox := seedTask(t, db, "пустой чек", false, 0)
	if _, err := db.Exec("UPDATE tasks SET is_checkbox = 1, icon_item_name = '' WHERE id = ?", emptyCheckbox); err != nil {
		t.Fatalf("подготовить checkbox: %v", err)
	}
	if _, err := r.UpdateAtomic(emptyCheckbox, model.UpdateTaskInput{Name: ptr("x")}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("checkbox без иконки: ожидалась ErrInvalidInput, получено %v", err)
	}

	if _, err := r.UpdateAtomic(999, model.UpdateTaskInput{Name: ptr("x")}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("нет задачи: ожидалась ErrNotFound, получено %v", err)
	}
}

func TestUpdateAtomicProjectSemantics(t *testing.T) {
	const old = "2000-01-01T00:00:00Z"

	t.Run("nil не меняет проект", func(t *testing.T) {
		r, db := newRepo(t)
		seedLocalization(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		taskID := seedRawResourceTask(t, db, "minecraft:stick", sp)
		projectID := seedProject(t, db, "проект")
		linkTaskToProject(t, db, projectID, taskID)
		if _, err := db.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, projectID); err != nil {
			t.Fatalf("обновить updated_at: %v", err)
		}

		got, err := r.UpdateAtomic(taskID, model.UpdateTaskInput{Name: ptr("новое")})
		if err != nil {
			t.Fatalf("UpdateAtomic: %v", err)
		}
		if got.Name != "новое" {
			t.Fatalf("Name = %q, ожидается новое", got.Name)
		}
		if got.ProjectID == nil || *got.ProjectID != projectID {
			t.Fatalf("ProjectID = %v, ожидается %d", got.ProjectID, projectID)
		}
		var links int
		if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ? AND project_id = ?", taskID, projectID).Scan(&links); err != nil {
			t.Fatalf("посчитать связи: %v", err)
		}
		if links != 1 {
			t.Fatalf("связей = %d, ожидается 1", links)
		}
		var updatedAt string
		if err := db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", projectID).Scan(&updatedAt); err != nil {
			t.Fatalf("прочитать updated_at: %v", err)
		}
		if updatedAt != old {
			t.Fatalf("updated_at = %q, ожидается %q", updatedAt, old)
		}
	})

	t.Run("привязка задачи без проекта", func(t *testing.T) {
		r, db := newRepo(t)
		seedLocalization(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		taskID := seedRawResourceTask(t, db, "minecraft:stick", sp)
		projectID := seedProject(t, db, "проект")
		if _, err := db.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, projectID); err != nil {
			t.Fatalf("обновить updated_at: %v", err)
		}

		got, err := r.UpdateAtomic(taskID, model.UpdateTaskInput{ProjectID: ptr(projectID)})
		if err != nil {
			t.Fatalf("UpdateAtomic: %v", err)
		}
		if got.ProjectID == nil || *got.ProjectID != projectID {
			t.Fatalf("ProjectID = %v, ожидается %d", got.ProjectID, projectID)
		}
		var links int
		if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ? AND project_id = ?", taskID, projectID).Scan(&links); err != nil {
			t.Fatalf("посчитать связи: %v", err)
		}
		if links != 1 {
			t.Fatalf("связей = %d, ожидается 1", links)
		}
		var updatedAt string
		if err := db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", projectID).Scan(&updatedAt); err != nil {
			t.Fatalf("прочитать updated_at: %v", err)
		}
		if updatedAt == old {
			t.Fatal("updated_at проекта не обновлён")
		}
		if _, err := time.Parse(time.RFC3339, updatedAt); err != nil {
			t.Fatalf("updated_at = %q не RFC3339: %v", updatedAt, err)
		}
	})

	t.Run("перенос между проектами трогает оба", func(t *testing.T) {
		r, db := newRepo(t)
		seedLocalization(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		taskID := seedRawResourceTask(t, db, "minecraft:stick", sp)
		oldProject := seedProject(t, db, "старый")
		newProject := seedProject(t, db, "новый")
		linkTaskToProject(t, db, oldProject, taskID)
		if _, err := db.Exec("UPDATE projects SET updated_at = ? WHERE id IN (?, ?)", old, oldProject, newProject); err != nil {
			t.Fatalf("обновить updated_at: %v", err)
		}

		got, err := r.UpdateAtomic(taskID, model.UpdateTaskInput{ProjectID: ptr(newProject)})
		if err != nil {
			t.Fatalf("UpdateAtomic: %v", err)
		}
		if got.ProjectID == nil || *got.ProjectID != newProject {
			t.Fatalf("ProjectID = %v, ожидается %d", got.ProjectID, newProject)
		}
		var links int
		if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ?", taskID).Scan(&links); err != nil {
			t.Fatalf("посчитать связи: %v", err)
		}
		if links != 1 {
			t.Fatalf("связей = %d, ожидается 1", links)
		}
		var linkProject int64
		if err := db.QueryRow("SELECT project_id FROM project_tasks WHERE task_id = ?", taskID).Scan(&linkProject); err != nil {
			t.Fatalf("прочитать проект связи: %v", err)
		}
		if linkProject != newProject {
			t.Fatalf("проект связи = %d, ожидается %d", linkProject, newProject)
		}
		for _, pid := range []int64{oldProject, newProject} {
			var updatedAt string
			if err := db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", pid).Scan(&updatedAt); err != nil {
				t.Fatalf("прочитать updated_at проекта %d: %v", pid, err)
			}
			if updatedAt == old {
				t.Fatalf("updated_at проекта %d не обновлён", pid)
			}
			if _, err := time.Parse(time.RFC3339, updatedAt); err != nil {
				t.Fatalf("updated_at проекта %d = %q не RFC3339: %v", pid, updatedAt, err)
			}
		}
	})

	t.Run("отвязка через ноль", func(t *testing.T) {
		r, db := newRepo(t)
		seedLocalization(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		taskID := seedRawResourceTask(t, db, "minecraft:stick", sp)
		projectID := seedProject(t, db, "проект")
		linkTaskToProject(t, db, projectID, taskID)
		if _, err := db.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, projectID); err != nil {
			t.Fatalf("обновить updated_at: %v", err)
		}

		got, err := r.UpdateAtomic(taskID, model.UpdateTaskInput{ProjectID: ptr(int64(0))})
		if err != nil {
			t.Fatalf("UpdateAtomic: %v", err)
		}
		if got.ProjectID != nil {
			t.Fatalf("ProjectID = %v, ожидается nil", got.ProjectID)
		}
		if got.Name != "t" {
			t.Fatalf("Name = %q, ожидается исходное", got.Name)
		}
		var links int
		if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ?", taskID).Scan(&links); err != nil {
			t.Fatalf("посчитать связи: %v", err)
		}
		if links != 0 {
			t.Fatalf("связей = %d, ожидается 0", links)
		}
		var updatedAt string
		if err := db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", projectID).Scan(&updatedAt); err != nil {
			t.Fatalf("прочитать updated_at: %v", err)
		}
		if updatedAt == old {
			t.Fatal("updated_at проекта не обновлён")
		}
	})

	t.Run("повторная отвязка без проекта", func(t *testing.T) {
		r, db := newRepo(t)
		seedLocalization(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		taskID := seedRawResourceTask(t, db, "minecraft:stick", sp)

		got, err := r.UpdateAtomic(taskID, model.UpdateTaskInput{ProjectID: ptr(int64(0))})
		if err != nil {
			t.Fatalf("UpdateAtomic: %v", err)
		}
		if got.ProjectID != nil {
			t.Fatalf("ProjectID = %v, ожидается nil", got.ProjectID)
		}
	})

	t.Run("привязка к тому же проекту не дублирует", func(t *testing.T) {
		r, db := newRepo(t)
		seedLocalization(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		taskID := seedRawResourceTask(t, db, "minecraft:stick", sp)
		projectID := seedProject(t, db, "проект")
		linkTaskToProject(t, db, projectID, taskID)
		if _, err := db.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, projectID); err != nil {
			t.Fatalf("обновить updated_at: %v", err)
		}

		got, err := r.UpdateAtomic(taskID, model.UpdateTaskInput{ProjectID: ptr(projectID)})
		if err != nil {
			t.Fatalf("UpdateAtomic: %v", err)
		}
		if got.ProjectID == nil || *got.ProjectID != projectID {
			t.Fatalf("ProjectID = %v, ожидается %d", got.ProjectID, projectID)
		}
		var links int
		if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ?", taskID).Scan(&links); err != nil {
			t.Fatalf("посчитать связи: %v", err)
		}
		if links != 1 {
			t.Fatalf("связей = %d, ожидается 1", links)
		}
		var updatedAt string
		if err := db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", projectID).Scan(&updatedAt); err != nil {
			t.Fatalf("прочитать updated_at: %v", err)
		}
		if updatedAt == old {
			t.Fatal("updated_at проекта не обновлён")
		}
	})

	t.Run("отрицательный проект", func(t *testing.T) {
		r, db := newRepo(t)
		seedLocalization(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		taskID := seedRawResourceTask(t, db, "minecraft:stick", sp)
		if _, err := r.UpdateAtomic(taskID, model.UpdateTaskInput{
			Name:      ptr("новое"),
			ProjectID: ptr(int64(-1)),
		}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
		var name string
		if err := db.QueryRow("SELECT name FROM tasks WHERE id = ?", taskID).Scan(&name); err != nil {
			t.Fatalf("прочитать имя: %v", err)
		}
		if name != "t" {
			t.Fatalf("Name = %q, ожидается t", name)
		}
		var links int
		if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ?", taskID).Scan(&links); err != nil {
			t.Fatalf("посчитать связи: %v", err)
		}
		if links != 0 {
			t.Fatalf("связей = %d, ожидается 0", links)
		}
	})

	t.Run("неизвестный проект", func(t *testing.T) {
		r, db := newRepo(t)
		seedLocalization(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		taskID := seedRawResourceTask(t, db, "minecraft:stick", sp)
		if _, err := r.UpdateAtomic(taskID, model.UpdateTaskInput{
			Name:      ptr("новое"),
			ProjectID: ptr(int64(999)),
		}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
		var name string
		if err := db.QueryRow("SELECT name FROM tasks WHERE id = ?", taskID).Scan(&name); err != nil {
			t.Fatalf("прочитать имя: %v", err)
		}
		if name != "t" {
			t.Fatalf("Name = %q, ожидается t", name)
		}
		var links int
		if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ?", taskID).Scan(&links); err != nil {
			t.Fatalf("посчитать связи: %v", err)
		}
		if links != 0 {
			t.Fatalf("связей = %d, ожидается 0", links)
		}
	})

	t.Run("откат при ошибке обновления проекта", func(t *testing.T) {
		r, db := newRepo(t)
		seedLocalization(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		taskID := seedRawResourceTask(t, db, "minecraft:stick", sp)
		oldProject := seedProject(t, db, "старый")
		newProject := seedProject(t, db, "новый")
		linkTaskToProject(t, db, oldProject, taskID)
		if _, err := db.Exec("UPDATE projects SET updated_at = ? WHERE id IN (?, ?)", old, oldProject, newProject); err != nil {
			t.Fatalf("обновить updated_at: %v", err)
		}
		if _, err := db.Exec(
			`CREATE TRIGGER fail_project_touch BEFORE UPDATE ON projects
			 BEGIN SELECT RAISE(ABORT, 'boom'); END`,
		); err != nil {
			t.Fatalf("создать триггер: %v", err)
		}

		if _, err := r.UpdateAtomic(taskID, model.UpdateTaskInput{
			Name:      ptr("новое"),
			ProjectID: ptr(newProject),
		}); err == nil {
			t.Fatal("ожидалась ошибка транзакции")
		}
		var name string
		if err := db.QueryRow("SELECT name FROM tasks WHERE id = ?", taskID).Scan(&name); err != nil {
			t.Fatalf("прочитать имя: %v", err)
		}
		if name != "t" {
			t.Fatalf("Name = %q, ожидается t", name)
		}
		var linkProject int64
		if err := db.QueryRow("SELECT project_id FROM project_tasks WHERE task_id = ?", taskID).Scan(&linkProject); err != nil {
			t.Fatalf("прочитать связь: %v", err)
		}
		if linkProject != oldProject {
			t.Fatalf("проект связи = %d, ожидается %d", linkProject, oldProject)
		}
		for _, pid := range []int64{oldProject, newProject} {
			var updatedAt string
			if err := db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", pid).Scan(&updatedAt); err != nil {
				t.Fatalf("прочитать updated_at проекта %d: %v", pid, err)
			}
			if updatedAt != old {
				t.Fatalf("updated_at проекта %d = %q, ожидается %q", pid, updatedAt, old)
			}
		}
	})

	t.Run("откат при ошибке вставки связи", func(t *testing.T) {
		r, db := newRepo(t)
		seedLocalization(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		taskID := seedRawResourceTask(t, db, "minecraft:stick", sp)
		oldProject := seedProject(t, db, "старый")
		newProject := seedProject(t, db, "новый")
		linkTaskToProject(t, db, oldProject, taskID)
		if _, err := db.Exec(
			`CREATE TRIGGER fail_project_link BEFORE INSERT ON project_tasks
			 BEGIN SELECT RAISE(ABORT, 'boom'); END`,
		); err != nil {
			t.Fatalf("создать триггер: %v", err)
		}

		if _, err := r.UpdateAtomic(taskID, model.UpdateTaskInput{
			Name:      ptr("новое"),
			ProjectID: ptr(newProject),
		}); err == nil {
			t.Fatal("ожидалась ошибка транзакции")
		}
		var name string
		if err := db.QueryRow("SELECT name FROM tasks WHERE id = ?", taskID).Scan(&name); err != nil {
			t.Fatalf("прочитать имя: %v", err)
		}
		if name != "t" {
			t.Fatalf("Name = %q, ожидается t", name)
		}
		var linkProject int64
		if err := db.QueryRow("SELECT project_id FROM project_tasks WHERE task_id = ?", taskID).Scan(&linkProject); err != nil {
			t.Fatalf("прочитать связь: %v", err)
		}
		if linkProject != oldProject {
			t.Fatalf("проект связи = %d, ожидается %d", linkProject, oldProject)
		}
	})

	t.Run("отсутствующая задача", func(t *testing.T) {
		r, _ := newRepo(t)
		if _, err := r.UpdateAtomic(999, model.UpdateTaskInput{ProjectID: ptr(int64(1))}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("ожидалась ErrNotFound, получено %v", err)
		}
	})
}

func TestUpdateAtomicLegacyOrphanStockpile(t *testing.T) {
	r, db := newRepo(t)
	insertRaw := func(isCheckbox int, itemID, iconItemName string, stockpileID any, itemCount int64) int64 {
		t.Helper()
		res, err := db.Exec(
			`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, stockpile_id, deleted)
			 VALUES ('t', '', ?, ?, 0, ?, ?, 0, ?, 0)`,
			iconItemName, isCheckbox, itemID, itemCount, stockpileID,
		)
		if err != nil {
			t.Fatalf("засеять задачу: %v", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("id задачи: %v", err)
		}
		return id
	}

	t.Run("resource legacy orphan", func(t *testing.T) {
		id := insertRaw(0, "minecraft:stick", "minecraft:stick", int64(999), 5)
		got, err := r.UpdateAtomic(id, model.UpdateTaskInput{Name: ptr("новое"), Done: ptr(true)})
		if err != nil {
			t.Fatalf("UpdateAtomic несвязанных полей: %v", err)
		}
		if got.Name != "новое" || !got.Done || got.ItemCount != 5 {
			t.Fatalf("снимок = %+v, ожидаются name=новое done=true item_count=5", got)
		}
		if got.StockpileID == nil || *got.StockpileID != 999 {
			t.Fatalf("StockpileID = %v, ожидается 999", got.StockpileID)
		}
		if _, err := r.UpdateAtomic(id, model.UpdateTaskInput{StockpileID: ptr(int64(998))}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("явный отсутствующий склад: ожидалась ErrInvalidInput, получено %v", err)
		}
		if _, err := r.UpdateAtomic(id, model.UpdateTaskInput{StockpileID: ptr(int64(0))}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("очистка resource-склада: ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("checkbox legacy orphan", func(t *testing.T) {
		id := insertRaw(1, "", "minecraft:stick", int64(999), 7)
		got, err := r.UpdateAtomic(id, model.UpdateTaskInput{Name: ptr("чек"), Done: ptr(true)})
		if err != nil {
			t.Fatalf("UpdateAtomic несвязанных полей: %v", err)
		}
		if got.Name != "чек" || !got.Done || got.ItemCount != 7 {
			t.Fatalf("снимок = %+v, ожидаются name=чек done=true item_count=7", got)
		}
		if got.StockpileID == nil || *got.StockpileID != 999 {
			t.Fatalf("StockpileID = %v, ожидается 999", got.StockpileID)
		}
		if _, err := r.UpdateAtomic(id, model.UpdateTaskInput{StockpileID: ptr(int64(999))}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("явный отсутствующий склад checkbox: ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("checkbox очистка склада через 0", func(t *testing.T) {
		id := insertRaw(1, "", "minecraft:stick", int64(999), 0)
		got, err := r.UpdateAtomic(id, model.UpdateTaskInput{StockpileID: ptr(int64(0))})
		if err != nil {
			t.Fatalf("очистка checkbox-склада: %v", err)
		}
		if got.StockpileID != nil {
			t.Fatalf("StockpileID = %v, ожидается nil", *got.StockpileID)
		}
		var stored sql.NullInt64
		if err := db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", id).Scan(&stored); err != nil {
			t.Fatalf("прочитать stockpile_id: %v", err)
		}
		if stored.Valid {
			t.Fatalf("stockpile_id в БД = %d, ожидается NULL", stored.Int64)
		}
	})

	t.Run("checkbox to resource с отсутствующим складом", func(t *testing.T) {
		orphan := insertRaw(1, "", "minecraft:stick", int64(999), 0)
		if _, err := r.UpdateAtomic(orphan, model.UpdateTaskInput{
			IsCheckbox: ptr(false),
			ItemID:     ptr("minecraft:stick"),
		}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("переход с orphan-складом: ожидалась ErrInvalidInput, получено %v", err)
		}
		noStockpile := insertRaw(1, "", "minecraft:stick", nil, 0)
		if _, err := r.UpdateAtomic(noStockpile, model.UpdateTaskInput{
			IsCheckbox: ptr(false),
			ItemID:     ptr("minecraft:stick"),
		}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("переход без склада: ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("resource с валидным складом не очищается", func(t *testing.T) {
		sp := seedStockpile(t, db, "склад")
		id := seedRawResourceTask(t, db, "minecraft:stick", sp)
		if _, err := r.UpdateAtomic(id, model.UpdateTaskInput{StockpileID: ptr(int64(0))}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("очистка resource-склада: ожидалась ErrInvalidInput, получено %v", err)
		}
		var stored sql.NullInt64
		if err := db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", id).Scan(&stored); err != nil {
			t.Fatalf("прочитать stockpile_id: %v", err)
		}
		if !stored.Valid || stored.Int64 != sp {
			t.Fatalf("stockpile_id в БД = %v, ожидается %d", stored, sp)
		}
	})
}

func TestCreateAtomicCheckboxStockpileNormalization(t *testing.T) {
	r, db := newRepo(t)
	for _, tc := range []struct {
		name string
		val  int64
	}{
		{"ноль", 0},
		{"отрицательный", -5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id, err := r.CreateAtomic("чек", "", "minecraft:stick", true, false, "", 0, 0, ptr(tc.val), nil)
			if err != nil {
				t.Fatalf("CreateAtomic: %v", err)
			}
			got, err := r.GetByID(id)
			if err != nil {
				t.Fatalf("GetByID: %v", err)
			}
			if got.StockpileID != nil {
				t.Fatalf("StockpileID = %v, ожидается nil", *got.StockpileID)
			}
			var stored sql.NullInt64
			if err := db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", id).Scan(&stored); err != nil {
				t.Fatalf("прочитать stockpile_id: %v", err)
			}
			if stored.Valid {
				t.Fatalf("stockpile_id в БД = %d, ожидается NULL", stored.Int64)
			}
		})
	}

	if _, err := r.CreateAtomic("чек", "", "minecraft:stick", true, false, "", 0, 0, ptr(int64(999)), nil); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("checkbox с отсутствующим складом: ожидалась ErrInvalidInput, получено %v", err)
	}
	if _, err := r.CreateAtomic("задача", "", "minecraft:stick", false, false, "minecraft:stick", 0, 0, ptr(int64(999)), nil); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("resource с отсутствующим складом: ожидалась ErrInvalidInput, получено %v", err)
	}
}

func TestCreateAtomicResourceRequiresPositiveStockpile(t *testing.T) {
	r, db := newRepo(t)
	cases := []struct {
		name        string
		stockpileID *int64
	}{
		{"nil", nil},
		{"ноль", ptr(int64(0))},
		{"отрицательный", ptr(int64(-5))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := r.CreateAtomic("задача", "", "minecraft:stick", false, false, "minecraft:stick", 0, 0, tc.stockpileID, nil); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&count); err != nil {
		t.Fatalf("посчитать задачи: %v", err)
	}
	if count != 0 {
		t.Fatalf("задач = %d, ожидается 0", count)
	}
}

func TestDepositRejectsNonPositiveCount(t *testing.T) {
	r, db := newRepo(t)
	seedLocalization(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db, "склад")
	taskID := seedRawResourceTask(t, db, "minecraft:stick", sp)
	const old = "2000-01-01T00:00:00Z"
	if _, err := db.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
		t.Fatalf("обновить updated_at: %v", err)
	}

	for _, count := range []int64{0, -1} {
		if _, err := r.Deposit(taskID, count); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("Deposit count=%d: ожидалась ErrInvalidInput, получено %v", count, err)
		}
	}

	var taskCount, resourceCount int
	var itemCount int64
	var updatedAt string
	if err := db.QueryRow("SELECT item_count FROM tasks WHERE id = ?", taskID).Scan(&itemCount); err != nil {
		t.Fatalf("прочитать item_count задачи: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ?", sp).Scan(&resourceCount); err != nil {
		t.Fatalf("посчитать ресурсы: %v", err)
	}
	if err := db.QueryRow("SELECT updated_at FROM stockpiles WHERE id = ?", sp).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources").Scan(&taskCount); err != nil {
		t.Fatalf("посчитать все ресурсы: %v", err)
	}
	if itemCount != 0 || resourceCount != 0 || taskCount != 0 || updatedAt != old {
		t.Fatalf("после невалидного Deposit itemCount=%d resourceCount=%d total=%d updatedAt=%q", itemCount, resourceCount, taskCount, updatedAt)
	}
}
