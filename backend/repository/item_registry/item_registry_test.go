package item_registry

import (
	"database/sql"
	"errors"
	"testing"

	"backend/internal/testdb"
)

// newRepo открывает тестовую БД и возвращает репозиторий реестра предметов
// вместе с соединением.
func newRepo(t *testing.T) (*ItemRegistryRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db), db
}

// seedLocalization вставляет локализацию предмета сырым SQL.
func seedLocalization(t *testing.T, db *sql.DB, lang, itemID, itemName string) {
	t.Helper()

	if _, err := db.Exec(
		"INSERT INTO item_localizations (lang, item_id, item_name) VALUES (?, ?, ?)",
		lang, itemID, itemName,
	); err != nil {
		t.Fatalf("вставить локализацию %s/%s: %v", lang, itemID, err)
	}
}

func TestExistsByItemID(t *testing.T) {
	r, db := newRepo(t)

	exists, err := r.ExistsByItemID("minecraft:stone")
	if err != nil {
		t.Fatalf("ExistsByItemID до сида: %v", err)
	}
	if exists {
		t.Fatal("ExistsByItemID вернул true для неизвестного предмета")
	}

	seedLocalization(t, db, "ru", "minecraft:stone", "Камень")

	exists, err = r.ExistsByItemID("minecraft:stone")
	if err != nil {
		t.Fatalf("ExistsByItemID: %v", err)
	}
	if !exists {
		t.Fatal("ExistsByItemID вернул false для известного предмета")
	}

	exists, err = r.ExistsByItemID("minecraft:dirt")
	if err != nil {
		t.Fatalf("ExistsByItemID чужого предмета: %v", err)
	}
	if exists {
		t.Fatal("ExistsByItemID вернул true для неизвестного предмета")
	}
}

func TestAllLocalizations(t *testing.T) {
	r, db := newRepo(t)

	t.Run("пустая таблица", func(t *testing.T) {
		items, err := r.AllLocalizations()
		if err != nil {
			t.Fatalf("AllLocalizations: %v", err)
		}
		// Известное расхождение doc-vs-code: комментарий AllLocalizations
		// (item_registry.go:40-44) обещает при пустой таблице пустой не-nil
		// слайс, но код (`var out []model.ItemLocalization`) возвращает nil.
		// Здесь фиксируется фактическое поведение; расхождение осознанно
		// не исправляется в этом изменении — не «чините» этот тест.
		if items != nil {
			t.Fatalf("items = %#v, ожидается nil (известное расхождение с doc-комментарием)", items)
		}
		if len(items) != 0 {
			t.Fatalf("len(items) = %d, ожидается 0", len(items))
		}
	})

	t.Run("порядок по item_id и lang", func(t *testing.T) {
		seedLocalization(t, db, "ru", "minecraft:stick", "Палка")
		seedLocalization(t, db, "en", "minecraft:stick", "Stick")
		seedLocalization(t, db, "ru", "minecraft:stone", "Камень")

		items, err := r.AllLocalizations()
		if err != nil {
			t.Fatalf("AllLocalizations: %v", err)
		}
		if len(items) != 3 {
			t.Fatalf("len(items) = %d, ожидается 3", len(items))
		}

		want := []struct{ lang, itemID string }{
			{"en", "minecraft:stick"},
			{"ru", "minecraft:stick"},
			{"ru", "minecraft:stone"},
		}
		for i, w := range want {
			if items[i].ItemID != w.itemID || items[i].Lang != w.lang {
				t.Fatalf("items[%d] = %s/%s, ожидается %s/%s",
					i, items[i].Lang, items[i].ItemID, w.lang, w.itemID)
			}
		}
	})
}

func TestGetByItemID(t *testing.T) {
	r, db := newRepo(t)
	seedLocalization(t, db, "ru", "minecraft:stone", "Камень")

	got, err := r.GetByItemID("ru", "minecraft:stone")
	if err != nil {
		t.Fatalf("GetByItemID: %v", err)
	}
	if got.Lang != "ru" || got.ItemID != "minecraft:stone" || got.ItemName != "Камень" {
		t.Fatalf("получено %+v", *got)
	}
	if got.ID <= 0 {
		t.Fatalf("ID = %d, ожидается > 0", got.ID)
	}

	if _, err := r.GetByItemID("en", "minecraft:stone"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("чужой язык: err = %v, ожидается sql.ErrNoRows", err)
	}
	if _, err := r.GetByItemID("ru", "minecraft:dirt"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("неизвестный предмет: err = %v, ожидается sql.ErrNoRows", err)
	}
}
