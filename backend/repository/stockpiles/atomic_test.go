package stockpiles

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	model "backend/model/stockpiles"
)

func seedTaskWithStockpile(t *testing.T, db *sql.DB, stockpileID int64, isCheckbox, deleted int) int64 {
	t.Helper()
	res, err := db.Exec(
		"INSERT INTO tasks (name, icon_item_name, is_checkbox, stockpile_id, deleted) VALUES ('задача', 'minecraft:stick', ?, ?, ?)",
		isCheckbox, stockpileID, deleted,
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

func TestDeleteAtomicCleanup(t *testing.T) {
	cases := []struct {
		name        string
		foreignKeys bool
	}{
		{name: "внешние ключи выключены", foreignKeys: false},
		{name: "внешние ключи включены", foreignKeys: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, db := newRepo(t)
			if tc.foreignKeys {
				if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
					t.Fatalf("включить внешние ключи: %v", err)
				}
				var fk int
				if err := db.QueryRow("PRAGMA foreign_keys").Scan(&fk); err != nil {
					t.Fatalf("проверить внешние ключи: %v", err)
				}
				if fk != 1 {
					t.Fatalf("foreign_keys = %d, ожидается 1", fk)
				}
			}

			sp := seedStockpile(t, db, "склад")
			seedResource(t, db, sp, "minecraft:stone", 5)
			checkboxTaskID := seedTaskWithStockpile(t, db, sp, 1, 0)
			deletedResourceTaskID := seedTaskWithStockpile(t, db, sp, 0, 1)

			if err := r.Delete(sp); err != nil {
				t.Fatalf("Delete: %v", err)
			}
			if _, err := r.GetByID(sp); !errors.Is(err, sql.ErrNoRows) {
				t.Fatalf("GetByID удалённого склада: err = %v, ожидается sql.ErrNoRows", err)
			}

			var resources int
			if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ? AND deleted = 1", sp).Scan(&resources); err != nil {
				t.Fatalf("посчитать ресурсы: %v", err)
			}
			if resources != 1 {
				t.Fatalf("удалённых ресурсов = %d, ожидается 1", resources)
			}
			var activeResources int
			if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ? AND deleted = 0", sp).Scan(&activeResources); err != nil {
				t.Fatalf("посчитать активные ресурсы: %v", err)
			}
			if activeResources != 0 {
				t.Fatalf("активных ресурсов = %d, ожидается 0", activeResources)
			}
			var stockpileDeleted int
			if err := db.QueryRow("SELECT deleted FROM stockpiles WHERE id = ?", sp).Scan(&stockpileDeleted); err != nil {
				t.Fatalf("прочитать deleted склада: %v", err)
			}
			if stockpileDeleted != 1 {
				t.Fatalf("deleted склада = %d, ожидается 1", stockpileDeleted)
			}
			for _, taskID := range []int64{checkboxTaskID, deletedResourceTaskID} {
				var stockpileID sql.NullInt64
				if err := db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", taskID).Scan(&stockpileID); err != nil {
					t.Fatalf("прочитать задачу: %v", err)
				}
				if stockpileID.Valid {
					t.Fatalf("tasks.stockpile_id задачи %d = %d, ожидается NULL", taskID, stockpileID.Int64)
				}
			}
		})
	}
}

func TestDeleteAtomicRollback(t *testing.T) {
	r, db := newRepo(t)
	sp := seedStockpile(t, db, "склад")
	seedResource(t, db, sp, "minecraft:stone", 5)
	taskID := seedTaskWithStockpile(t, db, sp, 1, 0)

	if _, err := db.Exec(
		`CREATE TRIGGER fail_task_clear BEFORE UPDATE OF stockpile_id ON tasks
		 BEGIN SELECT RAISE(ABORT, 'boom'); END`,
	); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}

	if err := r.Delete(sp); err == nil {
		t.Fatal("ожидалась ошибка транзакции")
	}

	if _, err := r.GetByID(sp); err != nil {
		t.Fatalf("склад должен остаться: %v", err)
	}
	var resources int
	if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ?", sp).Scan(&resources); err != nil {
		t.Fatalf("посчитать ресурсы: %v", err)
	}
	if resources != 1 {
		t.Fatalf("ресурсов = %d, ожидается 1", resources)
	}
	var stockpileID sql.NullInt64
	if err := db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", taskID).Scan(&stockpileID); err != nil {
		t.Fatalf("прочитать задачу: %v", err)
	}
	if !stockpileID.Valid || stockpileID.Int64 != sp {
		t.Fatalf("tasks.stockpile_id = %v, ожидается %d", stockpileID, sp)
	}
}

func TestUpdateReturning(t *testing.T) {
	r, db := newRepo(t)
	id := seedStockpile(t, db, "склад")
	setOldUpdatedAt(t, db, id)

	updated, err := r.UpdateReturning(id, model.UpdateStockpileInput{Name: ptr("новое"), X: ptr(9.5)})
	if err != nil {
		t.Fatalf("UpdateReturning: %v", err)
	}
	if updated.ID != id || updated.Name != "новое" || updated.X != 9.5 {
		t.Fatalf("снимок = %+v, ожидаются id=%d name=новое X=9.5", updated, id)
	}
	if updated.Dimension != "overworld" || updated.IconName != "minecraft:chest" {
		t.Fatalf("неизменённые поля потеряны: %+v", updated)
	}
	if !updated.UpdatedAt.After(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("UpdatedAt = %v, ожидается позже 2000-01-01", updated.UpdatedAt)
	}

	if _, err := r.UpdateReturning(999, model.UpdateStockpileInput{Name: ptr("x")}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("отсутствующий id: ожидалась ErrNotFound, получено %v", err)
	}
	if _, err := r.UpdateReturning(id, model.UpdateStockpileInput{}); !errors.Is(err, ErrNoUpdateFields) {
		t.Fatalf("пустой ввод: ожидалась ErrNoUpdateFields, получено %v", err)
	}
}
