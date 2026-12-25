package tasks

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"backend/internal/testdb"
	projmodel "backend/model/projects"
	model "backend/model/tasks"
	regrepo "backend/repository/item_registry"
	resrepo "backend/repository/stockpile_resources"
	sprepo "backend/repository/stockpiles"
	tasksrepo "backend/repository/tasks"
	svcresources "backend/services/stockpile_resources"
)

func insertRawTask(t *testing.T, db *sql.DB, itemID string, stockpileID *int64) int64 {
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

func TestCreateProjectAtomicAndNilProjects(t *testing.T) {
	db := testdb.New(t)
	reg := regrepo.New(db)
	spRepo := sprepo.New(db)
	svcRes := svcresources.New(resrepo.New(db), spRepo, reg)
	svcTasks := New(tasksrepo.New(db), svcRes, reg, nil)
	seedItem(t, db, "minecraft:stick")

	const old = "2000-01-01T00:00:00Z"
	res, err := db.Exec(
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

	created, err := svcTasks.Create(model.CreateTaskInput{
		Name:         "задача",
		IsCheckbox:   true,
		IconItemName: "minecraft:stick",
		ProjectID:    ptr(projectID),
	})
	if err != nil {
		t.Fatalf("Create без ProjectsService: %v", err)
	}
	id := created.ID

	var links int
	if err := db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE project_id = ? AND task_id = ?", projectID, id).Scan(&links); err != nil {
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

	got, err := svcTasks.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ProjectID == nil || *got.ProjectID != projectID {
		t.Fatalf("ProjectID = %v, ожидается %d", got.ProjectID, projectID)
	}

	if _, err := svcTasks.Create(model.CreateTaskInput{
		Name:         "задача",
		IsCheckbox:   true,
		IconItemName: "minecraft:stick",
		ProjectID:    ptr(int64(999)),
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("неизвестный проект без ProjectsService: ожидалась ErrInvalidInput, получено %v", err)
	}
}

func TestCreateStockpileValidation(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)

	created, err := e.svc.Create(model.CreateTaskInput{
		Name:         "чек",
		IsCheckbox:   true,
		IconItemName: "minecraft:stick",
		StockpileID:  ptr(sp),
	})
	if err != nil {
		t.Fatalf("checkbox с существующим складом: %v", err)
	}
	got, err := e.svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.StockpileID == nil || *got.StockpileID != sp {
		t.Fatalf("StockpileID = %v, ожидается %d", got.StockpileID, sp)
	}

	if _, err := e.svc.Create(model.CreateTaskInput{
		Name:         "чек",
		IsCheckbox:   true,
		IconItemName: "minecraft:stick",
		StockpileID:  ptr(int64(999)),
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("checkbox с неизвестным складом: ожидалась ErrInvalidInput, получено %v", err)
	}

	created, err = e.svc.Create(model.CreateTaskInput{
		Name:         "чек",
		IsCheckbox:   true,
		IconItemName: "minecraft:stick",
	})
	if err != nil {
		t.Fatalf("checkbox без склада: %v", err)
	}
	got, err = e.svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID без склада: %v", err)
	}
	if got.StockpileID != nil {
		t.Fatalf("StockpileID = %v, ожидается nil", got.StockpileID)
	}

	if _, err := e.svc.Create(model.CreateTaskInput{
		Name:        "задача",
		ItemID:      "minecraft:stick",
		StockpileID: ptr(int64(999)),
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("ресурсная задача с неизвестным складом: ожидалась ErrInvalidInput, получено %v", err)
	}
}

func TestUpdateAtomicFinalInvariantsAndPartial(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	seedItem(t, e.db, "minecraft:stone")
	sp := seedStockpile(t, e.db)
	id := createResource(t, e, sp)

	if _, err := e.svc.Deposit(id, 5); err != nil {
		t.Fatalf("подготовить Deposit: %v", err)
	}
	updated, err := e.svc.Update(id, model.UpdateTaskInput{Name: ptr("новое имя"), Description: ptr("d")})
	if err != nil {
		t.Fatalf("Update без ItemCount: %v", err)
	}
	if updated.Name != "новое имя" || updated.Description != "d" || updated.ItemCount != 5 {
		t.Fatalf("Update = %+v, ожидается новое имя, d и item_count=5", updated)
	}
	updated, err = e.svc.Update(id, model.UpdateTaskInput{ItemCount: ptr(int64(11))})
	if err != nil {
		t.Fatalf("Update с ItemCount: %v", err)
	}
	if updated.ItemCount != 11 {
		t.Fatalf("ItemCount = %d, ожидается 11", updated.ItemCount)
	}

	partial, err := e.svc.Update(id, model.UpdateTaskInput{IsCheckbox: ptr(false)})
	if err != nil {
		t.Fatalf("частичное обновление типа resource: %v", err)
	}
	if partial.IsCheckbox || partial.ItemID != "minecraft:stick" || partial.StockpileID == nil || *partial.StockpileID != sp {
		t.Fatalf("после частичного обновления = %+v", partial)
	}

	synced, err := e.svc.Update(id, model.UpdateTaskInput{ItemID: ptr("  minecraft:stone  ")})
	if err != nil {
		t.Fatalf("Update item_id с пробелами: %v", err)
	}
	if synced.ItemID != "minecraft:stone" || synced.IconItemName != "minecraft:stone" {
		t.Fatalf("после смены item_id = %+v, ожидаются обрезанные item_id и иконка", synced)
	}
	explicit, err := e.svc.Update(id, model.UpdateTaskInput{
		ItemID:       ptr("  minecraft:stick  "),
		IconItemName: ptr("  minecraft:stone  "),
	})
	if err != nil {
		t.Fatalf("Update с явной иконкой: %v", err)
	}
	if explicit.ItemID != "minecraft:stick" || explicit.IconItemName != "minecraft:stone" {
		t.Fatalf("после явной иконки = %+v", explicit)
	}

	if _, err := e.svc.Update(id, model.UpdateTaskInput{StockpileID: ptr(int64(999))}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Update с неизвестным складом: ожидалась ErrInvalidInput, получено %v", err)
	}
	if _, err := e.svc.Update(id, model.UpdateTaskInput{ItemID: ptr("   ")}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Update с пустым item_id: ожидалась ErrInvalidInput, получено %v", err)
	}
	if _, err := e.svc.Update(999, model.UpdateTaskInput{Name: ptr("x")}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Update отсутствующей задачи: ожидалась ErrNotFound, получено %v", err)
	}

	cbCreated, err := e.svc.Create(model.CreateTaskInput{Name: "чек", IsCheckbox: true, IconItemName: "minecraft:stick"})
	if err != nil {
		t.Fatalf("Create checkbox: %v", err)
	}
	cbID := cbCreated.ID
	if _, err := e.svc.Update(cbID, model.UpdateTaskInput{IconItemName: ptr("   ")}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Update checkbox с пустой иконкой: ожидалась ErrInvalidInput, получено %v", err)
	}
	sameType, err := e.svc.Update(cbID, model.UpdateTaskInput{IsCheckbox: ptr(true)})
	if err != nil {
		t.Fatalf("частичное обновление типа checkbox: %v", err)
	}
	if !sameType.IsCheckbox || sameType.IconItemName != "minecraft:stick" {
		t.Fatalf("после частичного обновления checkbox = %+v", sameType)
	}
	if _, err := e.svc.Update(cbID, model.UpdateTaskInput{
		IsCheckbox: ptr(false),
		ItemID:     ptr("minecraft:stick"),
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("переход в ресурсную без склада: ожидалась ErrInvalidInput, получено %v", err)
	}
	converted, err := e.svc.Update(cbID, model.UpdateTaskInput{
		IsCheckbox:  ptr(false),
		ItemID:      ptr("  minecraft:stick  "),
		StockpileID: ptr(sp),
	})
	if err != nil {
		t.Fatalf("переход checkbox в ресурсную: %v", err)
	}
	if converted.IsCheckbox || converted.StockpileID == nil || *converted.StockpileID != sp ||
		converted.ItemID != "minecraft:stick" || converted.IconItemName != "minecraft:stick" {
		t.Fatalf("состояние после перехода = %+v", converted)
	}
}

func TestDepositTrimmedLegacyAndAtomic(t *testing.T) {
	t.Run("legacy item_id с пробелами", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")
		sp := seedStockpile(t, e.db)
		taskID := insertRawTask(t, e.db, "  minecraft:stick  ", ptr(sp))
		const old = "2000-01-01T00:00:00Z"
		if _, err := e.db.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
			t.Fatalf("обновить updated_at: %v", err)
		}

		got, err := e.svc.Deposit(taskID, 4)
		if err != nil {
			t.Fatalf("Deposit: %v", err)
		}
		if got.ItemCount != 4 {
			t.Fatalf("ItemCount = %d, ожидается 4", got.ItemCount)
		}
		var resourceItem string
		var resourceCount int64
		if err := e.db.QueryRow(
			"SELECT item_id, item_count FROM stockpile_resources WHERE stockpile_id = ?", sp,
		).Scan(&resourceItem, &resourceCount); err != nil {
			t.Fatalf("прочитать ресурс: %v", err)
		}
		if resourceItem != "minecraft:stick" || resourceCount != 4 {
			t.Fatalf("ресурс = (%q,%d), ожидается (minecraft:stick,4)", resourceItem, resourceCount)
		}
		var rawItem string
		if err := e.db.QueryRow("SELECT item_id FROM tasks WHERE id = ?", taskID).Scan(&rawItem); err != nil {
			t.Fatalf("прочитать item_id: %v", err)
		}
		if rawItem != "  minecraft:stick  " {
			t.Fatalf("tasks.item_id = %q, ожидается исходное значение", rawItem)
		}
		var updatedAt string
		if err := e.db.QueryRow("SELECT updated_at FROM stockpiles WHERE id = ?", sp).Scan(&updatedAt); err != nil {
			t.Fatalf("прочитать updated_at: %v", err)
		}
		if updatedAt == old {
			t.Fatal("updated_at склада не обновлён")
		}

		got, err = e.svc.Deposit(taskID, 3)
		if err != nil {
			t.Fatalf("второй Deposit: %v", err)
		}
		if got.ItemCount != 7 {
			t.Fatalf("ItemCount = %d, ожидается 7", got.ItemCount)
		}
	})

	t.Run("legacy задачи", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")
		sp := seedStockpile(t, e.db)
		missingStockpileID := insertRawTask(t, e.db, "minecraft:stick", ptr(int64(999)))
		if _, err := e.svc.Deposit(missingStockpileID, 1); !errors.Is(err, ErrNotFound) {
			t.Fatalf("положительный отсутствующий склад: ожидалась ErrNotFound, получено %v", err)
		}
		noStockpileID := insertRawTask(t, e.db, "minecraft:stick", nil)
		if _, err := e.svc.Deposit(noStockpileID, 1); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("без склада: ожидалась ErrInvalidInput, получено %v", err)
		}
		unknownItemID := insertRawTask(t, e.db, "minecraft:unknown", ptr(sp))
		if _, err := e.svc.Deposit(unknownItemID, 1); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("неизвестный предмет: ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("откат при ошибке обновления склада", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")
		sp := seedStockpile(t, e.db)
		taskID := insertRawTask(t, e.db, "minecraft:stick", ptr(sp))
		const old = "2000-01-01T00:00:00Z"
		if _, err := e.db.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
			t.Fatalf("обновить updated_at: %v", err)
		}
		if _, err := e.db.Exec(
			`CREATE TRIGGER fail_stockpile_update BEFORE UPDATE ON stockpiles
			 BEGIN SELECT RAISE(ABORT, 'boom'); END`,
		); err != nil {
			t.Fatalf("создать триггер: %v", err)
		}

		_, err := e.svc.Deposit(taskID, 4)
		if err == nil {
			t.Fatal("ожидалась ошибка транзакции")
		}
		if !strings.Contains(err.Error(), "tasks: deposit") {
			t.Fatalf("err = %v, ожидается контекст tasks: deposit", err)
		}
		if !strings.Contains(err.Error(), "boom") {
			t.Fatalf("err = %v, ожидается причина boom", err)
		}
		if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict) {
			t.Fatalf("err = %v не должен маппиться в sentinel", err)
		}
		var resources int
		var count int64
		var updatedAt string
		if err := e.db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ?", sp).Scan(&resources); err != nil {
			t.Fatalf("посчитать ресурсы: %v", err)
		}
		if err := e.db.QueryRow("SELECT item_count FROM tasks WHERE id = ?", taskID).Scan(&count); err != nil {
			t.Fatalf("прочитать item_count: %v", err)
		}
		if err := e.db.QueryRow("SELECT updated_at FROM stockpiles WHERE id = ?", sp).Scan(&updatedAt); err != nil {
			t.Fatalf("прочитать updated_at: %v", err)
		}
		if resources != 0 || count != 0 || updatedAt != old {
			t.Fatalf("после отката resources=%d count=%d updatedAt=%q", resources, count, updatedAt)
		}
	})
}

func TestDeleteCleansProjectAndParticipants(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)
	id := createResource(t, e, sp)
	p, err := e.projects.Create(projmodel.CreateProjectInput{Name: "проект", Priority: 1})
	if err != nil {
		t.Fatalf("Create проекта: %v", err)
	}
	if err := e.projects.LinkTask(p.ID, id); err != nil {
		t.Fatalf("LinkTask: %v", err)
	}
	if _, err := e.db.Exec("INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", id, int64(7)); err != nil {
		t.Fatalf("добавить участника: %v", err)
	}
	const old = "2000-01-01T00:00:00Z"
	if _, err := e.db.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, p.ID); err != nil {
		t.Fatalf("обновить updated_at: %v", err)
	}

	if err := e.svc.Delete(id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	var links, participants int
	var updatedAt string
	if err := e.db.QueryRow("SELECT COUNT(*) FROM project_tasks WHERE task_id = ? AND deleted = 0", id).Scan(&links); err != nil {
		t.Fatalf("посчитать связи: %v", err)
	}
	if err := e.db.QueryRow("SELECT COUNT(*) FROM task_participants WHERE task_id = ? AND deleted = 0", id).Scan(&participants); err != nil {
		t.Fatalf("посчитать участников: %v", err)
	}
	if err := e.db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", p.ID).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at: %v", err)
	}
	if links != 0 || participants != 0 || updatedAt == old {
		t.Fatalf("links=%d participants=%d updatedAt=%q", links, participants, updatedAt)
	}
	if err := e.svc.Delete(id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("повторный Delete: ожидалась ErrNotFound, получено %v", err)
	}
}

func TestUpdateProjectAtomic(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")

	created, err := e.svc.Create(model.CreateTaskInput{
		Name:         "задача",
		IsCheckbox:   true,
		IconItemName: "minecraft:stick",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	id := created.ID
	p1, err := e.projects.Create(projmodel.CreateProjectInput{Name: "первый", Priority: 1})
	if err != nil {
		t.Fatalf("Create проекта 1: %v", err)
	}
	p2, err := e.projects.Create(projmodel.CreateProjectInput{Name: "второй", Priority: 1})
	if err != nil {
		t.Fatalf("Create проекта 2: %v", err)
	}

	got, err := e.svc.Update(id, model.UpdateTaskInput{ProjectID: ptr(p1.ID)})
	if err != nil {
		t.Fatalf("Update привязка: %v", err)
	}
	if got.ProjectID == nil || *got.ProjectID != p1.ID {
		t.Fatalf("ProjectID = %v, ожидается %d", got.ProjectID, p1.ID)
	}

	got, err = e.svc.Update(id, model.UpdateTaskInput{ProjectID: ptr(p2.ID)})
	if err != nil {
		t.Fatalf("Update перенос: %v", err)
	}
	if got.ProjectID == nil || *got.ProjectID != p2.ID {
		t.Fatalf("ProjectID = %v, ожидается %d", got.ProjectID, p2.ID)
	}

	got, err = e.svc.Update(id, model.UpdateTaskInput{ProjectID: ptr(int64(0))})
	if err != nil {
		t.Fatalf("Update отвязка: %v", err)
	}
	if got.ProjectID != nil {
		t.Fatalf("ProjectID = %v, ожидается nil", got.ProjectID)
	}

	if _, err := e.svc.Update(id, model.UpdateTaskInput{ProjectID: ptr(int64(999))}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("неизвестный проект: ожидалась ErrInvalidInput, получено %v", err)
	}
	if _, err := e.svc.Update(id, model.UpdateTaskInput{ProjectID: ptr(int64(-1))}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("отрицательный проект: ожидалась ErrInvalidInput, получено %v", err)
	}
}

func TestUpdateLegacyOrphanAndClearStockpile(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")

	insertRaw := func(isCheckbox int, iconItemName, itemID string, stockpileID any, itemCount int64) int64 {
		t.Helper()
		res, err := e.db.Exec(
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

	resourceID := insertRaw(0, "minecraft:stick", "minecraft:stick", int64(999), 5)
	got, err := e.svc.Update(resourceID, model.UpdateTaskInput{Name: ptr("новое"), Done: ptr(true)})
	if err != nil {
		t.Fatalf("Update resource legacy orphan: %v", err)
	}
	if got.Name != "новое" || !got.Done || got.ItemCount != 5 {
		t.Fatalf("снимок = %+v, ожидаются name=новое done=true item_count=5", got)
	}
	if got.StockpileID == nil || *got.StockpileID != 999 {
		t.Fatalf("StockpileID = %v, ожидается 999", got.StockpileID)
	}

	checkboxID := insertRaw(1, "minecraft:stick", "", int64(999), 7)
	got, err = e.svc.Update(checkboxID, model.UpdateTaskInput{Name: ptr("чек"), Done: ptr(true)})
	if err != nil {
		t.Fatalf("Update checkbox legacy orphan: %v", err)
	}
	if got.Name != "чек" || !got.Done || got.ItemCount != 7 {
		t.Fatalf("снимок checkbox = %+v", got)
	}
	if got.StockpileID == nil || *got.StockpileID != 999 {
		t.Fatalf("StockpileID checkbox = %v, ожидается 999", got.StockpileID)
	}

	got, err = e.svc.Update(checkboxID, model.UpdateTaskInput{StockpileID: ptr(int64(0))})
	if err != nil {
		t.Fatalf("очистка checkbox-склада: %v", err)
	}
	if got.StockpileID != nil {
		t.Fatalf("StockpileID после очистки = %v, ожидается nil", *got.StockpileID)
	}
	var stored sql.NullInt64
	if err := e.db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", checkboxID).Scan(&stored); err != nil {
		t.Fatalf("прочитать stockpile_id: %v", err)
	}
	if stored.Valid {
		t.Fatalf("stockpile_id в БД = %d, ожидается NULL", stored.Int64)
	}

	if _, err := e.svc.Update(checkboxID, model.UpdateTaskInput{StockpileID: ptr(int64(999))}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("явный отсутствующий склад checkbox: ожидалась ErrInvalidInput, получено %v", err)
	}

	sp := seedStockpile(t, e.db)
	validResourceID := createResource(t, e, sp)
	if _, err := e.svc.Update(validResourceID, model.UpdateTaskInput{StockpileID: ptr(int64(0))}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("очистка resource-склада: ожидалась ErrInvalidInput, получено %v", err)
	}
}

func TestCreateCheckboxStockpileNormalization(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")

	for _, tc := range []struct {
		name string
		val  int64
	}{
		{"ноль", 0},
		{"отрицательный", -5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			created, err := e.svc.Create(model.CreateTaskInput{
				Name:         "чек",
				IsCheckbox:   true,
				IconItemName: "minecraft:stick",
				StockpileID:  ptr(tc.val),
			})
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			got, err := e.svc.GetByID(created.ID)
			if err != nil {
				t.Fatalf("GetByID: %v", err)
			}
			if got.StockpileID != nil {
				t.Fatalf("StockpileID = %v, ожидается nil", *got.StockpileID)
			}
			var stored sql.NullInt64
			if err := e.db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", created.ID).Scan(&stored); err != nil {
				t.Fatalf("прочитать stockpile_id: %v", err)
			}
			if stored.Valid {
				t.Fatalf("stockpile_id в БД = %d, ожидается NULL", stored.Int64)
			}
		})
	}

	if _, err := e.svc.Create(model.CreateTaskInput{
		Name:         "чек",
		IsCheckbox:   true,
		IconItemName: "minecraft:stick",
		StockpileID:  ptr(int64(999)),
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("checkbox с отсутствующим складом: ожидалась ErrInvalidInput, получено %v", err)
	}
	if _, err := e.svc.Create(model.CreateTaskInput{
		Name:        "задача",
		ItemID:      "minecraft:stick",
		StockpileID: ptr(int64(0)),
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("resource ptr(0): ожидалась ErrInvalidInput, получено %v", err)
	}
	if _, err := e.svc.Create(model.CreateTaskInput{
		Name:        "задача",
		ItemID:      "minecraft:stick",
		StockpileID: ptr(int64(999)),
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("resource с отсутствующим складом: ожидалась ErrInvalidInput, получено %v", err)
	}
}

func TestDepositStoredOverflowConflict(t *testing.T) {
	t.Run("переполнение задачи", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")
		sp := seedStockpile(t, e.db)
		id := insertRawTask(t, e.db, "minecraft:stick", ptr(sp))
		if _, err := e.db.Exec("UPDATE tasks SET item_count = ? WHERE id = ?", model.MaxItemCount, id); err != nil {
			t.Fatalf("выставить счётчик: %v", err)
		}
		if _, err := e.svc.Deposit(id, 1); !errors.Is(err, ErrConflict) {
			t.Fatalf("ожидалась ErrConflict, получено %v", err)
		}
		var taskCount, resourceRows int64
		if err := e.db.QueryRow("SELECT item_count FROM tasks WHERE id = ?", id).Scan(&taskCount); err != nil {
			t.Fatalf("прочитать задачу: %v", err)
		}
		if err := e.db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ?", sp).Scan(&resourceRows); err != nil {
			t.Fatalf("посчитать ресурсы: %v", err)
		}
		if taskCount != model.MaxItemCount || resourceRows != 0 {
			t.Fatalf("taskCount=%d resourceRows=%d", taskCount, resourceRows)
		}
	})

	t.Run("переполнение ресурса склада", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")
		sp := seedStockpile(t, e.db)
		id := insertRawTask(t, e.db, "minecraft:stick", ptr(sp))
		if _, err := e.db.Exec("INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)", sp, "minecraft:stick", model.MaxItemCount); err != nil {
			t.Fatalf("вставить ресурс: %v", err)
		}
		if _, err := e.svc.Deposit(id, 1); !errors.Is(err, ErrConflict) {
			t.Fatalf("ожидалась ErrConflict, получено %v", err)
		}
		var taskCount, resourceCount int64
		if err := e.db.QueryRow("SELECT item_count FROM tasks WHERE id = ?", id).Scan(&taskCount); err != nil {
			t.Fatalf("прочитать задачу: %v", err)
		}
		if err := e.db.QueryRow("SELECT item_count FROM stockpile_resources WHERE stockpile_id = ?", sp).Scan(&resourceCount); err != nil {
			t.Fatalf("прочитать ресурс: %v", err)
		}
		if taskCount != 0 || resourceCount != model.MaxItemCount {
			t.Fatalf("taskCount=%d resourceCount=%d", taskCount, resourceCount)
		}
	})
}

func TestDepositDeletedTask(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)
	id := insertRawTask(t, e.db, "minecraft:stick", ptr(sp))
	if _, err := e.db.Exec("UPDATE tasks SET deleted = 1 WHERE id = ?", id); err != nil {
		t.Fatalf("пометить удалённой: %v", err)
	}
	if _, err := e.svc.Deposit(id, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ожидалась ErrNotFound, получено %v", err)
	}
}

func TestProjectVersionTouchedByUpdateAndDeposit(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)
	p, err := e.projects.Create(projmodel.CreateProjectInput{Name: "проект", Priority: 1})
	if err != nil {
		t.Fatalf("Create проекта: %v", err)
	}
	created, err := e.svc.Create(model.CreateTaskInput{
		Name:        "задача",
		ItemID:      "minecraft:stick",
		StockpileID: ptr(sp),
		ProjectID:   ptr(p.ID),
	})
	if err != nil {
		t.Fatalf("Create задачи: %v", err)
	}
	const old = "2000-01-01T00:00:00Z"

	if _, err := e.db.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, p.ID); err != nil {
		t.Fatalf("сбросить updated_at: %v", err)
	}
	_, versionBefore, err := e.projects.GetByIDWithVersion(p.ID)
	if err != nil {
		t.Fatalf("версия до Update: %v", err)
	}
	if _, err := e.svc.Update(created.ID, model.UpdateTaskInput{Name: ptr("новое")}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	_, versionAfterUpdate, err := e.projects.GetByIDWithVersion(p.ID)
	if err != nil {
		t.Fatalf("версия после Update: %v", err)
	}
	if versionAfterUpdate == versionBefore {
		t.Fatal("версия проекта не изменилась после Update задачи")
	}

	if _, err := e.db.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, p.ID); err != nil {
		t.Fatalf("сбросить updated_at перед Deposit: %v", err)
	}
	_, versionBeforeDeposit, err := e.projects.GetByIDWithVersion(p.ID)
	if err != nil {
		t.Fatalf("версия до Deposit: %v", err)
	}
	if _, err := e.svc.Deposit(created.ID, 1); err != nil {
		t.Fatalf("Deposit: %v", err)
	}
	_, versionAfterDeposit, err := e.projects.GetByIDWithVersion(p.ID)
	if err != nil {
		t.Fatalf("версия после Deposit: %v", err)
	}
	if versionAfterDeposit == versionBeforeDeposit {
		t.Fatal("версия проекта не изменилась после Deposit задачи")
	}
}
