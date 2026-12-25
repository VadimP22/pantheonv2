package tasks

import (
	"errors"
	"strings"
	"testing"

	"backend/internal/testdb"
	projmodel "backend/model/projects"
	model "backend/model/tasks"
	regrepo "backend/repository/item_registry"
	tasksrepo "backend/repository/tasks"
)

func TestEnsureItemExistsErrors(t *testing.T) {
	t.Run("неизвестный предмет", func(t *testing.T) {
		db := testdb.New(t)
		reg := regrepo.New(db)
		svc := New(tasksrepo.New(db), nil, reg, nil)
		err := svc.ensureItemExists("minecraft:unknown")
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("err = %v, ожидается ErrInvalidInput", err)
		}
		if errors.Is(err, ErrConflict) {
			t.Fatalf("err = %v не должен быть ErrConflict", err)
		}
	})

	t.Run("отсутствующий реестр", func(t *testing.T) {
		db := testdb.New(t)
		svc := New(tasksrepo.New(db), nil, nil, nil)
		err := svc.ensureItemExists("minecraft:stick")
		if err == nil {
			t.Fatal("ожидалась ошибка отсутствующего реестра")
		}
		if err.Error() != "item registry unavailable" {
			t.Fatalf("err = %q, ожидается \"item registry unavailable\"", err.Error())
		}
		if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrConflict) {
			t.Fatalf("err = %v не должен маппиться в sentinel", err)
		}
	})

	t.Run("ошибка реестра", func(t *testing.T) {
		db := testdb.New(t)
		reg := regrepo.New(db)
		svc := New(tasksrepo.New(db), nil, reg, nil)
		if _, err := db.Exec("DROP TABLE item_localizations"); err != nil {
			t.Fatalf("удалить item_localizations: %v", err)
		}
		err := svc.ensureItemExists("minecraft:stick")
		if err == nil {
			t.Fatal("ожидалась ошибка реестра")
		}
		if !strings.Contains(err.Error(), `check item "minecraft:stick"`) {
			t.Fatalf("err = %v, ожидается обёртка check item", err)
		}
		if !strings.Contains(err.Error(), "item_localizations") {
			t.Fatalf("err = %v, ожидается причина про item_localizations", err)
		}
		if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrConflict) {
			t.Fatalf("err = %v не должен маппиться в sentinel", err)
		}

		_, createErr := svc.Create(model.CreateTaskInput{
			Name:         "чек",
			IsCheckbox:   true,
			IconItemName: "minecraft:stick",
		})
		if createErr == nil {
			t.Fatal("Create ожидал ошибку реестра")
		}
		if !strings.Contains(createErr.Error(), "item_localizations") {
			t.Fatalf("Create err = %v, ожидается причина ошибки реестра", createErr)
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&count); err != nil {
			t.Fatalf("посчитать задачи: %v", err)
		}
		if count != 0 {
			t.Fatalf("задач = %d, ожидается 0", count)
		}
	})
}

func TestGetByIDGenericErrorViaClosedDB(t *testing.T) {
	db := testdb.New(t)
	svc := New(tasksrepo.New(db), nil, nil, nil)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}

	got, err := svc.GetByID(1)
	if err == nil {
		t.Fatal("ожидалась generic-ошибка репозитория")
	}
	if errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v не должен быть ErrNotFound", err)
	}
	if errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v не должен быть ErrConflict", err)
	}
	if got.ID != 0 || got.Name != "" {
		t.Fatalf("got = %+v, ожидается нулевая задача", got)
	}
}

func TestUpdateGenericReadErrorViaClosedDB(t *testing.T) {
	db := testdb.New(t)
	svc := New(tasksrepo.New(db), nil, nil, nil)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}

	got, err := svc.Update(1, model.UpdateTaskInput{Name: ptr("x")})
	if err == nil {
		t.Fatal("ожидалась generic-ошибка чтения репозитория")
	}
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict) || errors.Is(err, ErrInvalidInput) {
		t.Fatalf("err = %v не должен маппиться в sentinel", err)
	}
	if got.ID != 0 || got.Name != "" {
		t.Fatalf("got = %+v, ожидается нулевая задача", got)
	}
}

func TestCreateGenericAtomicErrorViaTrigger(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	p, err := e.projects.Create(projmodel.CreateProjectInput{Name: "проект", Priority: 1})
	if err != nil {
		t.Fatalf("создать проект: %v", err)
	}
	const old = "2000-01-01T00:00:00Z"
	if _, err := e.db.Exec("UPDATE projects SET updated_at = ? WHERE id = ?", old, p.ID); err != nil {
		t.Fatalf("выставить updated_at: %v", err)
	}
	if _, err := e.db.Exec(
		`CREATE TRIGGER fail_project_task_link BEFORE INSERT ON project_tasks
		 BEGIN SELECT RAISE(ABORT, 'boom'); END`,
	); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}

	_, err = e.svc.Create(model.CreateTaskInput{
		Name:         "чек",
		IsCheckbox:   true,
		IconItemName: "minecraft:stick",
		ProjectID:    ptr(p.ID),
	})
	if err == nil {
		t.Fatal("ожидалась ошибка привязки задачи к проекту")
	}
	if !strings.Contains(err.Error(), "create task:") {
		t.Fatalf("err = %v, ожидается контекст create task:", err)
	}
	if !strings.Contains(err.Error(), "link task") {
		t.Fatalf("err = %v, ожидается контекст link task", err)
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err = %v, ожидается причина boom", err)
	}
	if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v не должен маппиться в sentinel", err)
	}

	var tasksCount, linksCount int
	var updatedAt string
	if err := e.db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&tasksCount); err != nil {
		t.Fatalf("посчитать задачи: %v", err)
	}
	if err := e.db.QueryRow("SELECT COUNT(*) FROM project_tasks").Scan(&linksCount); err != nil {
		t.Fatalf("посчитать связи: %v", err)
	}
	if err := e.db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", p.ID).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at: %v", err)
	}
	if tasksCount != 0 || linksCount != 0 || updatedAt != old {
		t.Fatalf("после отката tasks=%d links=%d updated_at=%q, ожидается 0/0/%q", tasksCount, linksCount, updatedAt, old)
	}
}

func TestDepositUniqueConflictReturnsServiceConflict(t *testing.T) {
	e := newEnv(t)
	seedItem(t, e.db, "minecraft:stick")
	sp1 := seedStockpile(t, e.db)
	sp2 := seedStockpile(t, e.db)
	id1 := createResource(t, e, sp1)
	id2 := createResource(t, e, sp2)
	if _, err := e.db.Exec(
		"CREATE UNIQUE INDEX ux_test_stockpile_resources_item_id ON stockpile_resources(item_id)",
	); err != nil {
		t.Fatalf("создать уникальный индекс: %v", err)
	}

	if _, err := e.svc.Deposit(id1, 1); err != nil {
		t.Fatalf("первый Deposit: %v", err)
	}
	if _, err := e.svc.Deposit(id2, 1); !errors.Is(err, ErrConflict) {
		t.Fatalf("конфликтный Deposit: err = %v, ожидается ErrConflict", err)
	}

	var task2Count int64
	if err := e.db.QueryRow("SELECT item_count FROM tasks WHERE id = ?", id2).Scan(&task2Count); err != nil {
		t.Fatalf("прочитать item_count второй задачи: %v", err)
	}
	if task2Count != 0 {
		t.Fatalf("item_count второй задачи = %d, ожидается 0", task2Count)
	}
	var rows int
	var stockpileID int64
	if err := e.db.QueryRow(
		"SELECT COUNT(*), COALESCE(MIN(stockpile_id), 0) FROM stockpile_resources",
	).Scan(&rows, &stockpileID); err != nil {
		t.Fatalf("прочитать ресурсы: %v", err)
	}
	if rows != 1 || stockpileID != sp1 {
		t.Fatalf("ресурсы: rows=%d stockpile=%d, ожидается 1 и %d", rows, stockpileID, sp1)
	}
}
