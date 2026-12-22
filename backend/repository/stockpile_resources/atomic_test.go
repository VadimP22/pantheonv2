package stockpile_resources

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	model "backend/model/stockpile_resources"
)

func seedResourceItem(t *testing.T, db *sql.DB, itemID, name string) {
	t.Helper()
	if _, err := db.Exec(
		"INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', ?, ?)", itemID, name,
	); err != nil {
		t.Fatalf("засеять предмет %q: %v", itemID, err)
	}
}

func TestDepositWithdrawAtomic(t *testing.T) {
	r, db := newRepo(t)
	seedResourceItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db, "склад")
	const old = "2000-01-01T00:00:00Z"
	if _, err := db.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
		t.Fatalf("обновить updated_at: %v", err)
	}

	rec, err := r.Deposit(sp, "minecraft:stick", 4)
	if err != nil {
		t.Fatalf("Deposit: %v", err)
	}
	if rec.ID < 1 || rec.StockpileID != sp || rec.ItemID != "minecraft:stick" || rec.ItemCount != 4 {
		t.Fatalf("Deposit = %+v, ожидается count=4", rec)
	}
	rec, err = r.Deposit(sp, "minecraft:stick", 3)
	if err != nil {
		t.Fatalf("второй Deposit: %v", err)
	}
	if rec.ItemCount != 7 {
		t.Fatalf("ItemCount = %d, ожидается 7", rec.ItemCount)
	}
	var rows int
	if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?", sp, "minecraft:stick").Scan(&rows); err != nil {
		t.Fatalf("посчитать строки: %v", err)
	}
	if rows != 1 {
		t.Fatalf("строк = %d, ожидается 1", rows)
	}
	var updatedAt string
	if err := db.QueryRow("SELECT updated_at FROM stockpiles WHERE id = ?", sp).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at: %v", err)
	}
	if updatedAt == old {
		t.Fatal("updated_at склада не обновлён")
	}
	if _, err := time.Parse(time.RFC3339, updatedAt); err != nil {
		t.Fatalf("updated_at = %q не RFC3339: %v", updatedAt, err)
	}

	if err := r.Withdraw(sp, "minecraft:stick", 8); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("Withdraw слишком много: ожидалась ErrInsufficient, получено %v", err)
	}
	if err := r.Withdraw(sp, "minecraft:stick", 5); err != nil {
		t.Fatalf("Withdraw частичный: %v", err)
	}
	if err := r.Withdraw(sp, "minecraft:stick", 2); err != nil {
		t.Fatalf("Withdraw до нуля: %v", err)
	}
	if _, err := r.GetByStockpileAndItem(sp, "minecraft:stick"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("после Withdraw до нуля: err = %v, ожидается sql.ErrNoRows", err)
	}
	if err := r.Withdraw(sp, "minecraft:stick", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Withdraw отсутствующего: ожидалась ErrNotFound, получено %v", err)
	}
	if _, err := r.Deposit(sp, "minecraft:unknown", 1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Deposit неизвестного предмета: ожидалась ErrInvalidInput, получено %v", err)
	}
	if _, err := r.Deposit(999, "minecraft:stick", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Deposit на отсутствующий склад: ожидалась ErrNotFound, получено %v", err)
	}
	if err := r.Withdraw(999, "minecraft:stick", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Withdraw с отсутствующего склада: ожидалась ErrNotFound, получено %v", err)
	}
}

func TestDepositWithdrawRollback(t *testing.T) {
	t.Run("откат Deposit при ошибке обновления склада", func(t *testing.T) {
		r, db := newRepo(t)
		seedResourceItem(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		const old = "2000-01-01T00:00:00Z"
		if _, err := db.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
			t.Fatalf("обновить updated_at: %v", err)
		}
		if _, err := db.Exec(
			`CREATE TRIGGER fail_touch BEFORE UPDATE ON stockpiles
			 BEGIN SELECT RAISE(ABORT, 'boom'); END`,
		); err != nil {
			t.Fatalf("создать триггер: %v", err)
		}

		if _, err := r.Deposit(sp, "minecraft:stick", 4); err == nil {
			t.Fatal("ожидалась ошибка транзакции")
		}
		var rows int
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ?", sp).Scan(&rows); err != nil {
			t.Fatalf("посчитать строки: %v", err)
		}
		if rows != 0 {
			t.Fatalf("строк после отката = %d, ожидается 0", rows)
		}
	})

	t.Run("откат Withdraw при ошибке обновления склада", func(t *testing.T) {
		r, db := newRepo(t)
		seedResourceItem(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db, "склад")
		if _, err := r.Deposit(sp, "minecraft:stick", 5); err != nil {
			t.Fatalf("подготовить Deposit: %v", err)
		}
		if _, err := db.Exec(
			`CREATE TRIGGER fail_touch BEFORE UPDATE ON stockpiles
			 BEGIN SELECT RAISE(ABORT, 'boom'); END`,
		); err != nil {
			t.Fatalf("создать триггер: %v", err)
		}

		if err := r.Withdraw(sp, "minecraft:stick", 2); err == nil {
			t.Fatal("ожидалась ошибка транзакции")
		}
		got, err := r.GetByStockpileAndItem(sp, "minecraft:stick")
		if err != nil {
			t.Fatalf("GetByStockpileAndItem: %v", err)
		}
		if got.ItemCount != 5 {
			t.Fatalf("ItemCount после отката = %d, ожидается 5", got.ItemCount)
		}
	})
}

func TestUniqueConflictMapsToErrConflict(t *testing.T) {
	r, db := newRepo(t)
	sp := seedStockpile(t, db, "склад")

	first := model.StockpileResource{StockpileID: sp, ItemID: "minecraft:stone", ItemCount: 2}
	if err := r.Create(&first); err != nil {
		t.Fatalf("первый Create: %v", err)
	}
	dup := model.StockpileResource{StockpileID: sp, ItemID: "minecraft:stone", ItemCount: 1}
	if err := r.Create(&dup); !errors.Is(err, ErrConflict) {
		t.Fatalf("дублирующий Create: ожидалась ErrConflict, получено %v", err)
	}

	second := model.StockpileResource{StockpileID: sp, ItemID: "minecraft:stick", ItemCount: 4}
	if err := r.Create(&second); err != nil {
		t.Fatalf("второй Create: %v", err)
	}
	updated, err := r.Update(second.ID, model.UpdateStockpileResourceInput{ItemID: ptr("minecraft:stone")})
	if updated {
		t.Fatal("Update вернул true при конфликте")
	}
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("конфликтующий Update: ожидалась ErrConflict, получено %v", err)
	}

	var rows int
	if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ?", sp).Scan(&rows); err != nil {
		t.Fatalf("посчитать строки: %v", err)
	}
	if rows != 2 {
		t.Fatalf("строк = %d, ожидается 2", rows)
	}
	var count int64
	if err := db.QueryRow(
		"SELECT item_count FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?", sp, "minecraft:stone",
	).Scan(&count); err != nil {
		t.Fatalf("прочитать item_count: %v", err)
	}
	if count != 2 {
		t.Fatalf("item_count = %d, ожидается 2", count)
	}
}

func TestDepositWithdrawValidation(t *testing.T) {
	r, db := newRepo(t)
	seedResourceItem(t, db, "minecraft:stick", "Палка")
	sp := seedStockpile(t, db, "склад")
	if _, err := r.Deposit(sp, "minecraft:stick", 5); err != nil {
		t.Fatalf("подготовить Deposit: %v", err)
	}
	const old = "2000-01-01T00:00:00Z"
	if _, err := db.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
		t.Fatalf("обновить updated_at: %v", err)
	}

	cases := []struct {
		name string
		call func() error
	}{
		{"Deposit stockpileID=0", func() error { _, err := r.Deposit(0, "minecraft:stick", 1); return err }},
		{"Deposit пустой itemID", func() error { _, err := r.Deposit(sp, "   ", 1); return err }},
		{"Deposit count=0", func() error { _, err := r.Deposit(sp, "minecraft:stick", 0); return err }},
		{"Deposit count=-1", func() error { _, err := r.Deposit(sp, "minecraft:stick", -1); return err }},
		{"Withdraw stockpileID=0", func() error { return r.Withdraw(0, "minecraft:stick", 1) }},
		{"Withdraw пустой itemID", func() error { return r.Withdraw(sp, "   ", 1) }},
		{"Withdraw count=0", func() error { return r.Withdraw(sp, "minecraft:stick", 0) }},
		{"Withdraw count=-1", func() error { return r.Withdraw(sp, "minecraft:stick", -1) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}

	var rows int
	var count int64
	var updatedAt string
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?", sp, "minecraft:stick",
	).Scan(&rows); err != nil {
		t.Fatalf("посчитать строки: %v", err)
	}
	if err := db.QueryRow(
		"SELECT item_count FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?", sp, "minecraft:stick",
	).Scan(&count); err != nil {
		t.Fatalf("прочитать item_count: %v", err)
	}
	if err := db.QueryRow("SELECT updated_at FROM stockpiles WHERE id = ?", sp).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at: %v", err)
	}
	if rows != 1 || count != 5 || updatedAt != old {
		t.Fatalf("после невалидных вызовов rows=%d count=%d updatedAt=%q", rows, count, updatedAt)
	}

	rec, err := r.Deposit(sp, "  minecraft:stick  ", 2)
	if err != nil {
		t.Fatalf("Deposit с пробелами: %v", err)
	}
	if rec.ItemID != "minecraft:stick" || rec.ItemCount != 7 {
		t.Fatalf("rec = %+v, ожидается item_id=minecraft:stick item_count=7", rec)
	}
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?", sp, "minecraft:stick",
	).Scan(&rows); err != nil {
		t.Fatalf("посчитать строки после trimmed Deposit: %v", err)
	}
	if rows != 1 {
		t.Fatalf("строк после trimmed Deposit = %d, ожидается 1", rows)
	}
}
