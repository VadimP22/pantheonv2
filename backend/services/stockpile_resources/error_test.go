package stockpile_resources

import (
	"errors"
	"strings"
	"testing"
)

func TestDepositRegistryError(t *testing.T) {
	svc, _, db := newEnv(t)
	sp := seedStockpile(t, db)
	if _, err := db.Exec("DROP TABLE item_localizations"); err != nil {
		t.Fatalf("удалить item_localizations: %v", err)
	}

	_, err := svc.Deposit(sp, "minecraft:stick", 1)
	if err == nil {
		t.Fatal("ожидалась ошибка реестра")
	}
	if !strings.Contains(err.Error(), `check item "minecraft:stick"`) {
		t.Fatalf("err = %v, ожидается обёртка check item", err)
	}
	if !strings.Contains(err.Error(), "item_localizations") {
		t.Fatalf("err = %v, ожидается причина про item_localizations", err)
	}
	if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrConflict) ||
		errors.Is(err, ErrNotFound) || errors.Is(err, ErrInsufficient) {
		t.Fatalf("err = %v не должен маппиться в sentinel", err)
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources").Scan(&count); err != nil {
		t.Fatalf("посчитать ресурсы: %v", err)
	}
	if count != 0 {
		t.Fatalf("ресурсов = %d, ожидается 0", count)
	}
}

func TestListByStockpileAllLocalizationsError(t *testing.T) {
	svc, _, db := newEnv(t)
	sp := seedStockpile(t, db)
	if _, err := db.Exec(
		"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
		sp, "minecraft:stick", 3,
	); err != nil {
		t.Fatalf("засеять ресурс: %v", err)
	}
	if _, err := db.Exec("DROP TABLE item_localizations"); err != nil {
		t.Fatalf("удалить item_localizations: %v", err)
	}

	items, err := svc.ListByStockpile(sp, "палка")
	if err == nil {
		t.Fatal("ожидалась ошибка AllLocalizations")
	}
	if items != nil {
		t.Fatalf("items = %+v, ожидается nil", items)
	}
	if !strings.Contains(err.Error(), "list candidates:") {
		t.Fatalf("err = %v, ожидается контекст list candidates:", err)
	}
	if !strings.Contains(err.Error(), "item_localizations") {
		t.Fatalf("err = %v, ожидается причина про item_localizations", err)
	}
	if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrConflict) ||
		errors.Is(err, ErrNotFound) || errors.Is(err, ErrInsufficient) {
		t.Fatalf("err = %v не должен маппиться в sentinel", err)
	}

	var rows, count int64
	if err := db.QueryRow(
		"SELECT COUNT(*), COALESCE(SUM(item_count), 0) FROM stockpile_resources WHERE stockpile_id = ?",
		sp,
	).Scan(&rows, &count); err != nil {
		t.Fatalf("прочитать ресурсы: %v", err)
	}
	if rows != 1 || count != 3 {
		t.Fatalf("ресурсы: rows=%d count=%d, ожидается 1 и 3", rows, count)
	}
}

func TestEnsureStockpileGenericError(t *testing.T) {
	svc, _, db := newEnv(t)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}

	items, err := svc.ListByStockpile(1, "")
	if err == nil {
		t.Fatal("ожидалась generic-ошибка ensureStockpile")
	}
	if items != nil {
		t.Fatalf("items = %+v, ожидается nil", items)
	}
	if !strings.Contains(err.Error(), "get stockpile 1") {
		t.Fatalf("err = %v, ожидается контекст get stockpile 1", err)
	}
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v не должен быть ErrNotFound/ErrConflict", err)
	}
}

func TestDepositWithdrawGenericRepositoryErrors(t *testing.T) {
	const old = "2000-01-01T00:00:00Z"

	t.Run("пополнение", func(t *testing.T) {
		svc, _, db := newEnv(t)
		seedItem(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db)
		if _, err := db.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
			t.Fatalf("выставить updated_at: %v", err)
		}
		if _, err := db.Exec(
			`CREATE TRIGGER fail_stockpile_update BEFORE UPDATE ON stockpiles
			 BEGIN SELECT RAISE(ABORT, 'boom'); END`,
		); err != nil {
			t.Fatalf("создать триггер: %v", err)
		}

		_, err := svc.Deposit(sp, "minecraft:stick", 2)
		if err == nil {
			t.Fatal("ожидалась generic-ошибка Deposit")
		}
		if !strings.Contains(err.Error(), "boom") {
			t.Fatalf("err = %v, ожидается причина boom", err)
		}
		if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrNotFound) ||
			errors.Is(err, ErrConflict) || errors.Is(err, ErrInsufficient) {
			t.Fatalf("err = %v не должен маппиться в sentinel", err)
		}

		var resources int
		var updatedAt string
		if err := db.QueryRow("SELECT COUNT(*) FROM stockpile_resources WHERE stockpile_id = ?", sp).Scan(&resources); err != nil {
			t.Fatalf("посчитать ресурсы: %v", err)
		}
		if err := db.QueryRow("SELECT updated_at FROM stockpiles WHERE id = ?", sp).Scan(&updatedAt); err != nil {
			t.Fatalf("прочитать updated_at: %v", err)
		}
		if resources != 0 || updatedAt != old {
			t.Fatalf("после ошибки resources=%d updated_at=%q, ожидается 0 и %q", resources, updatedAt, old)
		}
	})

	t.Run("списание", func(t *testing.T) {
		svc, _, db := newEnv(t)
		seedItem(t, db, "minecraft:stick", "Палка")
		sp := seedStockpile(t, db)
		if _, err := svc.Deposit(sp, "minecraft:stick", 5); err != nil {
			t.Fatalf("подготовить Deposit: %v", err)
		}
		if _, err := db.Exec("UPDATE stockpiles SET updated_at = ? WHERE id = ?", old, sp); err != nil {
			t.Fatalf("выставить updated_at: %v", err)
		}
		if _, err := db.Exec(
			`CREATE TRIGGER fail_stockpile_update BEFORE UPDATE ON stockpiles
			 BEGIN SELECT RAISE(ABORT, 'boom'); END`,
		); err != nil {
			t.Fatalf("создать триггер: %v", err)
		}

		err := svc.Withdraw(sp, "minecraft:stick", 2)
		if err == nil {
			t.Fatal("ожидалась generic-ошибка Withdraw")
		}
		if !strings.Contains(err.Error(), "boom") {
			t.Fatalf("err = %v, ожидается причина boom", err)
		}
		if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrNotFound) ||
			errors.Is(err, ErrConflict) || errors.Is(err, ErrInsufficient) {
			t.Fatalf("err = %v не должен маппиться в sentinel", err)
		}

		var count int64
		var updatedAt string
		if err := db.QueryRow(
			"SELECT item_count FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?",
			sp, "minecraft:stick",
		).Scan(&count); err != nil {
			t.Fatalf("прочитать item_count: %v", err)
		}
		if err := db.QueryRow("SELECT updated_at FROM stockpiles WHERE id = ?", sp).Scan(&updatedAt); err != nil {
			t.Fatalf("прочитать updated_at: %v", err)
		}
		if count != 5 || updatedAt != old {
			t.Fatalf("после ошибки count=%d updated_at=%q, ожидается 5 и %q", count, updatedAt, old)
		}
	})
}
