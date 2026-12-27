package tasks

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"backend/internal/testdb"
	projmodel "backend/model/projects"
	model "backend/model/tasks"
	regrepo "backend/repository/item_registry"
	projrepo "backend/repository/projects"
	resrepo "backend/repository/stockpile_resources"
	sprepo "backend/repository/stockpiles"
	tasksrepo "backend/repository/tasks"
	svcprojects "backend/services/projects"
	svcresources "backend/services/stockpile_resources"
)

func ptr[T any](v T) *T { return &v }

type env struct {
	db       *sql.DB
	svc      *TasksService
	projects *svcprojects.ProjectsService
}

func newEnv(t *testing.T) *env {
	t.Helper()
	db := testdb.New(t)
	reg := regrepo.New(db)
	spRepo := sprepo.New(db)
	svcRes := svcresources.New(resrepo.New(db), spRepo, reg)
	svcProj := svcprojects.New(projrepo.New(db))
	svc := New(tasksrepo.New(db), svcRes, reg, svcProj)
	return &env{db: db, svc: svc, projects: svcProj}
}

func seedItem(t *testing.T, db *sql.DB, itemID string) {
	t.Helper()
	if _, err := db.Exec(
		"INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', ?, ?)",
		itemID, itemID,
	); err != nil {
		t.Fatalf("засеять предмет %q: %v", itemID, err)
	}
}

func seedStockpile(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	res, err := db.Exec(
		`INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at)
		 VALUES ('склад', 'minecraft:overworld', 'minecraft:chest', 0, 64, 0, ?)`,
		time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		t.Fatalf("засеять склад: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id склада: %v", err)
	}
	return id
}

func insertTaskRaw(t *testing.T, db *sql.DB, isCheckbox int, itemID string, stockpileID *int64, deleted int) int64 {
	t.Helper()
	res, err := db.Exec(
		`INSERT INTO tasks (name, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, stockpile_id, deleted)
		 VALUES ('t', 'minecraft:stick', ?, 0, ?, 0, 0, ?, ?)`,
		isCheckbox, itemID, stockpileID, deleted,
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

func createResource(t *testing.T, e *env, stockpileID int64) int64 {
	t.Helper()
	created, err := e.svc.Create(model.CreateTaskInput{
		Name:        "задача",
		ItemID:      "minecraft:stick",
		StockpileID: ptr(stockpileID),
	})
	if err != nil {
		t.Fatalf("Create ресурсной задачи: %v", err)
	}
	return created.ID
}

func TestCreateValidation(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)

	valid := func() model.CreateTaskInput {
		return model.CreateTaskInput{Name: "задача", ItemID: "minecraft:stick", StockpileID: ptr(sp)}
	}

	tests := []struct {
		name string
		mut  func(in *model.CreateTaskInput)
	}{
		{name: "пустое имя", mut: func(in *model.CreateTaskInput) { in.Name = "" }},
		{name: "имя из пробелов", mut: func(in *model.CreateTaskInput) { in.Name = "   " }},
		{name: "ресурс без item_id", mut: func(in *model.CreateTaskInput) { in.ItemID = "" }},
		{name: "ресурс с неизвестным item_id", mut: func(in *model.CreateTaskInput) { in.ItemID = "minecraft:unknown" }},
		{name: "ресурс без склада (nil)", mut: func(in *model.CreateTaskInput) { in.StockpileID = nil }},
		{name: "ресурс с нулевым складом", mut: func(in *model.CreateTaskInput) { in.StockpileID = ptr(int64(0)) }},
		{name: "чекбокс без icon_item_name", mut: func(in *model.CreateTaskInput) { in.IsCheckbox = true; in.IconItemName = "" }},
		{name: "чекбокс с неизвестным icon_item_name", mut: func(in *model.CreateTaskInput) { in.IsCheckbox = true; in.IconItemName = "minecraft:unknown" }},
		{name: "неизвестный проект", mut: func(in *model.CreateTaskInput) { in.ProjectID = ptr(int64(999)) }},
		{name: "нулевой проект", mut: func(in *model.CreateTaskInput) { in.ProjectID = ptr(int64(0)) }},
		{name: "отрицательный проект", mut: func(in *model.CreateTaskInput) { in.ProjectID = ptr(int64(-1)) }},
		{name: "отрицательный item_count", mut: func(in *model.CreateTaskInput) { in.ItemCount = -1 }},
		{name: "item_count выше максимума", mut: func(in *model.CreateTaskInput) { in.ItemCount = model.MaxItemCount + 1 }},
		{name: "отрицательный target_item_count", mut: func(in *model.CreateTaskInput) { in.TargetItemCount = -1 }},
		{name: "target_item_count выше максимума", mut: func(in *model.CreateTaskInput) { in.TargetItemCount = model.MaxItemCount + 1 }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := valid()
			tc.mut(&in)
			if _, err := e.svc.Create(in); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Create: ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}
}

func TestCreateResource(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)

	in := model.CreateTaskInput{
		Name:            "  собрать палки  ",
		Description:     "описание",
		IconItemName:    "  ignored  ",
		ItemID:          "  minecraft:stick  ",
		ItemCount:       3,
		TargetItemCount: 10,
		StockpileID:     ptr(sp),
	}
	created, err := e.svc.Create(in)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID < 1 {
		t.Fatalf("id = %d, ожидается положительный", created.ID)
	}
	if created.ItemID != "minecraft:stick" || created.IconItemName != "minecraft:stick" {
		t.Fatalf("created = %+v, ожидаются обрезанные item_id и icon_item_name", created)
	}

	got, err := e.svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.IconItemName != "minecraft:stick" {
		t.Fatalf("IconItemName = %q, ожидается minecraft:stick", got.IconItemName)
	}
	if got.ItemID != "minecraft:stick" {
		t.Fatalf("ItemID = %q, ожидается minecraft:stick", got.ItemID)
	}
	if got.IsCheckbox {
		t.Fatal("IsCheckbox = true, ожидается false")
	}
	if got.StockpileID == nil || *got.StockpileID != sp {
		t.Fatalf("StockpileID = %v, ожидается %d", got.StockpileID, sp)
	}
	if got.ItemCount != 3 || got.TargetItemCount != 10 {
		t.Fatalf("счётчики = (%d, %d), ожидается (3, 10)", got.ItemCount, got.TargetItemCount)
	}
	if got.Name != "  собрать палки  " {
		t.Fatalf("Name = %q, ожидается исходное значение без тримминга", got.Name)
	}
}

func TestCreateCheckbox(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")

	created, err := e.svc.Create(model.CreateTaskInput{Name: "чек", IsCheckbox: true, IconItemName: "  minecraft:stick  "})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := e.svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if !got.IsCheckbox {
		t.Fatal("IsCheckbox = false, ожидается true")
	}
	if got.IconItemName != "minecraft:stick" {
		t.Fatalf("IconItemName = %q, ожидается minecraft:stick", got.IconItemName)
	}
}

func TestCreateCheckboxItemID(t *testing.T) {
	t.Run("неизвестный item_id отклонён", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")

		_, err := e.svc.Create(model.CreateTaskInput{
			Name:         "чек",
			IsCheckbox:   true,
			IconItemName: "minecraft:stick",
			ItemID:       "  minecraft:unknown  ",
		})
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
		var count int
		if err := e.db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&count); err != nil {
			t.Fatalf("посчитать задачи: %v", err)
		}
		if count != 0 {
			t.Fatalf("задач = %d, ожидается 0", count)
		}
	})

	t.Run("валидный item_id сохранён", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")

		created, err := e.svc.Create(model.CreateTaskInput{
			Name:         "чек",
			IsCheckbox:   true,
			IconItemName: "minecraft:stick",
			ItemID:       "  minecraft:stick  ",
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if !created.IsCheckbox || created.ItemID != "minecraft:stick" {
			t.Fatalf("created = %+v, ожидаются checkbox и item_id=minecraft:stick", created)
		}
		got, err := e.svc.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.ItemID != "minecraft:stick" || !got.IsCheckbox {
			t.Fatalf("got = %+v, ожидаются сохранённые item_id и checkbox", got)
		}
	})

	t.Run("пробельный item_id допустим", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")

		created, err := e.svc.Create(model.CreateTaskInput{
			Name:         "чек",
			IsCheckbox:   true,
			IconItemName: "minecraft:stick",
			ItemID:       "   ",
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if created.ItemID != "" {
			t.Fatalf("ItemID = %q, ожидается пустая строка", created.ItemID)
		}
	})
}

func TestCreateWithProject(t *testing.T) {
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
		t.Fatalf("Create: %v", err)
	}
	if created.ProjectID == nil || *created.ProjectID != p.ID || created.StockpileName == "" {
		t.Fatalf("снимок Create = %+v, ожидаются project_id и stockpile_name", created)
	}

	got, err := e.svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ProjectID == nil || *got.ProjectID != p.ID {
		t.Fatalf("ProjectID = %v, ожидается %d", got.ProjectID, p.ID)
	}
}

func TestGetByIDNotFound(t *testing.T) {
	e := newEnv(t)

	if _, err := e.svc.GetByID(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ожидалась ErrNotFound, получено %v", err)
	}
}

func TestUpdateValidation(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)

	resID := createResource(t, e, sp)
	cbCreated, err := e.svc.Create(model.CreateTaskInput{Name: "чек", IsCheckbox: true, IconItemName: "minecraft:stick"})
	if err != nil {
		t.Fatalf("Create чекбокса: %v", err)
	}
	cbID := cbCreated.ID

	tests := []struct {
		name string
		id   int64
		in   model.UpdateTaskInput
	}{
		{name: "нет полей", id: resID, in: model.UpdateTaskInput{}},
		{name: "имя из пробелов", id: resID, in: model.UpdateTaskInput{Name: ptr("   ")}},
		{name: "ресурс без item_id при смене типа", id: cbID, in: model.UpdateTaskInput{IsCheckbox: ptr(false)}},
		{name: "пустой item_id", id: resID, in: model.UpdateTaskInput{IsCheckbox: ptr(false), ItemID: ptr("")}},
		{name: "неизвестный item", id: resID, in: model.UpdateTaskInput{ItemID: ptr("minecraft:unknown")}},
		{name: "пустая иконка resource", id: resID, in: model.UpdateTaskInput{IconItemName: ptr("   ")}},
		{name: "ресурс без склада при смене типа", id: cbID, in: model.UpdateTaskInput{IsCheckbox: ptr(false), ItemID: ptr("minecraft:stick"), StockpileID: ptr(int64(0))}},
		{name: "отрицательный item_count", id: resID, in: model.UpdateTaskInput{ItemCount: ptr(int64(-1))}},
		{name: "item_count выше максимума", id: resID, in: model.UpdateTaskInput{ItemCount: ptr(model.MaxItemCount + 1)}},
		{name: "отрицательный target_item_count", id: resID, in: model.UpdateTaskInput{TargetItemCount: ptr(int64(-1))}},
		{name: "target_item_count выше максимума", id: resID, in: model.UpdateTaskInput{TargetItemCount: ptr(model.MaxItemCount + 1)}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := e.svc.Update(tc.id, tc.in); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}

	t.Run("не найдено", func(t *testing.T) {
		if _, err := e.svc.Update(999, model.UpdateTaskInput{Name: ptr("x")}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("ожидалась ErrNotFound, получено %v", err)
		}
	})
}

func TestUpdateHappy(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)
	id := createResource(t, e, sp)

	updated, err := e.svc.Update(id, model.UpdateTaskInput{
		Name:            ptr("новое имя"),
		Description:     ptr("d"),
		ItemCount:       ptr(int64(5)),
		TargetItemCount: ptr(int64(20)),
		StockpileID:     ptr(sp),
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "новое имя" || updated.Description != "d" {
		t.Fatalf("Update = %+v, ожидается Name=новое имя Description=d", updated)
	}
	if updated.ItemCount != 5 || updated.TargetItemCount != 20 {
		t.Fatalf("счётчики = (%d, %d), ожидается (5, 20)", updated.ItemCount, updated.TargetItemCount)
	}
}

func TestUpdateItemIDFinalValidation(t *testing.T) {
	insertCheckbox := func(t *testing.T, db *sql.DB, iconItemName, itemID string) int64 {
		t.Helper()
		res, err := db.Exec(
			`INSERT INTO tasks (name, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, deleted)
			 VALUES ('legacy', ?, 1, 0, ?, 0, 0, 0)`,
			iconItemName, itemID,
		)
		if err != nil {
			t.Fatalf("засеять checkbox: %v", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("id checkbox: %v", err)
		}
		return id
	}

	t.Run("legacy checkbox с неизвестным item_id обновляется", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")
		id := insertCheckbox(t, e.db, "minecraft:stick", "minecraft:unknown")

		got, err := e.svc.Update(id, model.UpdateTaskInput{Name: ptr("чек"), Done: ptr(true)})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if got.Name != "чек" || !got.Done || got.ItemID != "minecraft:unknown" || !got.IsCheckbox {
			t.Fatalf("got = %+v, ожидаются применённые name/done и сохранённый item_id", got)
		}
	})

	t.Run("checkbox с неизвестным item_id не переходит в ресурсную", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")
		sp := seedStockpile(t, e.db)
		id := insertCheckbox(t, e.db, "minecraft:stick", "minecraft:unknown")

		if _, err := e.svc.Update(id, model.UpdateTaskInput{
			IsCheckbox:  ptr(false),
			StockpileID: ptr(sp),
		}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
		var isCheckbox int
		var itemID string
		var stockpileID sql.NullInt64
		if err := e.db.QueryRow(
			"SELECT is_checkbox, item_id, stockpile_id FROM tasks WHERE id = ?", id,
		).Scan(&isCheckbox, &itemID, &stockpileID); err != nil {
			t.Fatalf("прочитать задачу: %v", err)
		}
		if isCheckbox != 1 || itemID != "minecraft:unknown" || stockpileID.Valid {
			t.Fatalf("после ошибки is_checkbox=%d item_id=%q stockpile=%v", isCheckbox, itemID, stockpileID)
		}
	})

	t.Run("checkbox с пустым item_id не переходит в ресурсную", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")
		sp := seedStockpile(t, e.db)
		id := insertCheckbox(t, e.db, "minecraft:stick", "")

		if _, err := e.svc.Update(id, model.UpdateTaskInput{
			IsCheckbox:  ptr(false),
			StockpileID: ptr(sp),
		}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("ресурсная с неизвестным item_id отклоняет обновление", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")
		id := insertRawTask(t, e.db, "minecraft:unknown", nil)

		if _, err := e.svc.Update(id, model.UpdateTaskInput{Name: ptr("новое")}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("checkbox с валидным item_id переходит в ресурсную", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")
		seedItem(t, e.db, "minecraft:stone")
		sp := seedStockpile(t, e.db)
		id := insertCheckbox(t, e.db, "minecraft:stone", "minecraft:stick")

		got, err := e.svc.Update(id, model.UpdateTaskInput{
			IsCheckbox:  ptr(false),
			StockpileID: ptr(sp),
		})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if got.IsCheckbox || got.ItemID != "minecraft:stick" || got.IconItemName != "minecraft:stick" {
			t.Fatalf("got = %+v, ожидаются resource, item_id и синхронизированная иконка", got)
		}
		if got.StockpileID == nil || *got.StockpileID != sp {
			t.Fatalf("StockpileID = %v, ожидается %d", got.StockpileID, sp)
		}
	})

	t.Run("явный неизвестный item_id у checkbox отклонён", func(t *testing.T) {
		e := newEnv(t)
		seedItem(t, e.db, "minecraft:stick")
		created, err := e.svc.Create(model.CreateTaskInput{
			Name:         "чек",
			IsCheckbox:   true,
			IconItemName: "minecraft:stick",
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if _, err := e.svc.Update(created.ID, model.UpdateTaskInput{
			ItemID: ptr("minecraft:unknown"),
		}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
	})
}

func TestDeleteSoftDelete(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)
	id := createResource(t, e, sp)

	if err := e.svc.Delete(id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := e.svc.GetByID(id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("после Delete GetByID: ожидалась ErrNotFound, получено %v", err)
	}

	var deleted int
	if err := e.db.QueryRow("SELECT deleted FROM tasks WHERE id = ?", id).Scan(&deleted); err != nil {
		t.Fatalf("прочитать deleted: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("deleted = %d, ожидается 1 (строка должна остаться)", deleted)
	}

	if err := e.svc.Delete(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Delete отсутствующего: ожидалась ErrNotFound, получено %v", err)
	}
}

func TestDepositValidation(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)

	resID := createResource(t, e, sp)
	cbCreated, err := e.svc.Create(model.CreateTaskInput{Name: "чек", IsCheckbox: true, IconItemName: "minecraft:stick"})
	if err != nil {
		t.Fatalf("Create чекбокса: %v", err)
	}
	cbID := cbCreated.ID

	t.Run("count < 1", func(t *testing.T) {
		if _, err := e.svc.Deposit(resID, 0); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("count=0: ожидалась ErrInvalidInput, получено %v", err)
		}
		if _, err := e.svc.Deposit(resID, -1); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("count=-1: ожидалась ErrInvalidInput, получено %v", err)
		}
		if _, err := e.svc.Deposit(resID, model.MaxItemCount+1); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("count=max+1: ожидалась ErrInvalidInput, получено %v", err)
		}
		if _, err := e.svc.Deposit(resID, int64(9223372036854775807)); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("count=MaxInt64: ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("чекбокс", func(t *testing.T) {
		if _, err := e.svc.Deposit(cbID, 1); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("нет склада", func(t *testing.T) {
		id := insertTaskRaw(t, e.db, 0, "minecraft:stick", nil, 0)
		if _, err := e.svc.Deposit(id, 1); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("пустой item_id", func(t *testing.T) {
		id := insertTaskRaw(t, e.db, 0, "", ptr(sp), 0)
		if _, err := e.svc.Deposit(id, 1); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("неизвестная задача", func(t *testing.T) {
		if _, err := e.svc.Deposit(999, 1); !errors.Is(err, ErrNotFound) {
			t.Fatalf("ожидалась ErrNotFound, получено %v", err)
		}
	})
}

func TestDepositHappy(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)
	id := createResource(t, e, sp)

	got, err := e.svc.Deposit(id, 7)
	if err != nil {
		t.Fatalf("Deposit: %v", err)
	}
	if got.ItemCount != 7 {
		t.Fatalf("ItemCount = %d, ожидается 7", got.ItemCount)
	}

	got, err = e.svc.Deposit(id, 3)
	if err != nil {
		t.Fatalf("второй Deposit: %v", err)
	}
	if got.ItemCount != 10 {
		t.Fatalf("ItemCount = %d, ожидается 10", got.ItemCount)
	}

	var count int64
	if err := e.db.QueryRow(
		"SELECT item_count FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?", sp, "minecraft:stick",
	).Scan(&count); err != nil {
		t.Fatalf("прочитать ресурс склада: %v", err)
	}
	if count != 10 {
		t.Fatalf("ресурс склада = %d, ожидается 10", count)
	}

	task, err := e.svc.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if task.ItemCount != 10 {
		t.Fatalf("item_count задачи = %d, ожидается 10", task.ItemCount)
	}
}

func TestDepositAutoJoinsParticipant(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp := seedStockpile(t, e.db)
	id := createResource(t, e, sp)

	got, err := e.svc.Deposit(id, 7, 5)
	if err != nil {
		t.Fatalf("Deposit: %v", err)
	}
	if got.ItemCount != 7 {
		t.Fatalf("ItemCount = %d, ожидается 7", got.ItemCount)
	}
	if _, err := e.svc.Deposit(id, 3, 5); err != nil {
		t.Fatalf("повторный Deposit: %v", err)
	}
	if _, err := e.svc.Deposit(id, 1, 6); err != nil {
		t.Fatalf("Deposit другим пользователем: %v", err)
	}

	var userFive int
	if err := e.db.QueryRow(
		"SELECT COUNT(*) FROM task_participants WHERE task_id = ? AND user_id = ? AND deleted = 0", id, 5,
	).Scan(&userFive); err != nil {
		t.Fatalf("посчитать участника 5: %v", err)
	}
	if userFive != 1 {
		t.Fatalf("участие пользователя 5 = %d, ожидается 1", userFive)
	}
	var active int
	if err := e.db.QueryRow(
		"SELECT COUNT(*) FROM task_participants WHERE task_id = ? AND deleted = 0", id,
	).Scan(&active); err != nil {
		t.Fatalf("посчитать участников: %v", err)
	}
	if active != 2 {
		t.Fatalf("активных участников = %d, ожидается 2", active)
	}

	if _, err := e.svc.Deposit(id, 1, 0); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Deposit с userID=0: ожидалась ErrInvalidInput, получено %v", err)
	}
}

func TestListPage(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")

	ids := make([]int64, 0, 3)
	for i := 0; i < 3; i++ {
		created, err := e.svc.Create(model.CreateTaskInput{
			Name:         fmt.Sprintf("задача %d", i),
			IsCheckbox:   true,
			IconItemName: "minecraft:stick",
		})
		if err != nil {
			t.Fatalf("Create задачи %d: %v", i, err)
		}
		ids = append(ids, created.ID)
	}

	if err := e.svc.Delete(ids[2]); err != nil {
		t.Fatalf("Delete третьей задачи: %v", err)
	}

	for _, id := range ids {
		if _, err := e.db.Exec("INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", id, int64(7)); err != nil {
			t.Fatalf("вставить участника: %v", err)
		}
	}

	page, err := e.svc.ListPage(10, 0, 7, false, nil, nil)
	if err != nil {
		t.Fatalf("ListPage: %v", err)
	}
	if page.Total != 2 || page.TotalAll != 2 || page.TotalMine != 2 {
		t.Fatalf("итоги = %d/%d/%d, ожидается 2/2/2", page.Total, page.TotalAll, page.TotalMine)
	}
	if len(page.Items) != 2 || page.Items[0].ID != ids[0] || page.Items[1].ID != ids[1] {
		t.Fatalf("items = %+v, ожидаются первые две задачи", page.Items)
	}

	mine, err := e.svc.ListPage(10, 0, 7, true, nil, nil)
	if err != nil {
		t.Fatalf("ListPage mine: %v", err)
	}
	if mine.Total != 2 || mine.TotalMine != 2 || len(mine.Items) != 2 {
		t.Fatalf("mine = %+v, ожидаются две свои задачи", mine)
	}

	other, err := e.svc.ListPage(10, 0, 8, true, nil, nil)
	if err != nil {
		t.Fatalf("ListPage другой пользователь: %v", err)
	}
	if other.Total != 0 || other.TotalMine != 0 || len(other.Items) != 0 {
		t.Fatalf("other = %+v, ожидается пусто", other)
	}

	if _, err := e.db.Exec("UPDATE tasks SET done = 1 WHERE id = ?", ids[1]); err != nil {
		t.Fatalf("пометить задачу выполненной: %v", err)
	}
	doneFalse := false
	openOnly, err := e.svc.ListPage(10, 0, 7, false, nil, &doneFalse)
	if err != nil {
		t.Fatalf("ListPage done=false: %v", err)
	}
	if openOnly.Total != 1 || openOnly.TotalAll != 2 || openOnly.TotalMine != 2 || len(openOnly.Items) != 1 || openOnly.Items[0].ID != ids[0] {
		t.Fatalf("openOnly = %+v, ожидается только открытая задача %d", openOnly, ids[0])
	}
	doneTrue := true
	doneOnly, err := e.svc.ListPage(10, 0, 7, false, nil, &doneTrue)
	if err != nil {
		t.Fatalf("ListPage done=true: %v", err)
	}
	if doneOnly.Total != 1 || doneOnly.TotalAll != 2 || doneOnly.TotalMine != 2 || len(doneOnly.Items) != 1 || doneOnly.Items[0].ID != ids[1] {
		t.Fatalf("doneOnly = %+v, ожидается выполненная задача %d", doneOnly, ids[1])
	}
}

func TestSearchPropagatesResults(t *testing.T) {
	e := newEnv(t)

	res, err := e.db.Exec(
		`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, deleted)
		 VALUES ('Копать', 'описание', 'minecraft:pickaxe', 1, 0, '', 0, 0, 0)`,
	)
	if err != nil {
		t.Fatalf("вставить задачу: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id задачи: %v", err)
	}
	if _, err := e.db.Exec(
		`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, deleted)
		 VALUES ('Другая', '', 'minecraft:stick', 1, 0, '', 0, 0, 0)`,
	); err != nil {
		t.Fatalf("вставить задачу: %v", err)
	}

	items, err := e.svc.Search("копать")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(items) != 1 || items[0].ID != id || items[0].Name != "Копать" ||
		items[0].Description != "описание" || items[0].IconItemName != "minecraft:pickaxe" {
		t.Fatalf("Search = %+v, ожидается задача %d", items, id)
	}

	empty, err := e.svc.Search("нет-такого")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("Search = %+v, ожидается пустой не-nil слайс", empty)
	}
}

func TestSearchPropagatesRepositoryError(t *testing.T) {
	db := testdb.New(t)
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	svc := New(tasksrepo.New(db), nil, nil, nil)

	if items, err := svc.Search("копать"); err == nil || items != nil {
		t.Fatalf("Search = %+v (err=%v), ожидается ошибка репозитория", items, err)
	}
}
