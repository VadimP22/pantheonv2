package item_registry

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"backend/internal/testdb"
	repo "backend/repository/item_registry"
)

func seedItem(t *testing.T, db *sql.DB, lang, itemID, name string) {
	t.Helper()
	if _, err := db.Exec(
		"INSERT INTO item_localizations (lang, item_id, item_name) VALUES (?, ?, ?)",
		lang, itemID, name,
	); err != nil {
		t.Fatalf("засеять предмет %q/%q: %v", lang, itemID, err)
	}
}

func newService(t *testing.T) (*ItemRegistryService, *sql.DB) {
	t.Helper()
	db := testdb.New(t)
	return New(repo.New(db)), db
}

func TestGetByItemID(t *testing.T) {
	svc, db := newService(t)
	seedItem(t, db, "ru", "minecraft:stick", "Палка")

	got, err := svc.GetByItemID("ru", "minecraft:stick")
	if err != nil {
		t.Fatalf("GetByItemID: %v", err)
	}
	if got.ItemName != "Палка" || got.ItemID != "minecraft:stick" || got.Lang != "ru" {
		t.Fatalf("GetByItemID = %+v, ожидается ru/minecraft:stick/Палка", got)
	}
}

func TestGetByItemIDTrimsInput(t *testing.T) {
	svc, db := newService(t)
	seedItem(t, db, "ru", "minecraft:stick", "Палка")

	got, err := svc.GetByItemID(" ru ", " minecraft:stick ")
	if err != nil {
		t.Fatalf("GetByItemID с пробелами: %v", err)
	}
	if got.ItemName != "Палка" {
		t.Fatalf("ItemName = %q, ожидается Палка", got.ItemName)
	}
}

func TestGetByItemIDInvalidInput(t *testing.T) {
	svc, _ := newService(t)

	tests := []struct {
		name   string
		lang   string
		itemID string
	}{
		{name: "пустой lang", lang: "", itemID: "minecraft:stick"},
		{name: "пустой item", lang: "ru", itemID: ""},
		{name: "lang из пробелов", lang: "   ", itemID: "minecraft:stick"},
		{name: "item из пробелов", lang: "ru", itemID: "   "},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.GetByItemID(tc.lang, tc.itemID); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}
}

func TestGetByItemIDNotFound(t *testing.T) {
	svc, _ := newService(t)

	if _, err := svc.GetByItemID("en", "minecraft:stick"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ожидалась ErrNotFound, получено %v", err)
	}
}

func TestMapRepoError(t *testing.T) {
	wrapped := fmt.Errorf("wrap: %w", repo.ErrConflict)
	if mapped := mapRepoError(wrapped); !errors.Is(mapped, ErrConflict) {
		t.Fatalf("mapRepoError(wrapped conflict) = %v, ожидается ErrConflict", mapped)
	}
	other := errors.New("boom")
	if mapped := mapRepoError(other); mapped != other {
		t.Fatalf("mapRepoError(other) = %v, ожидается исходная ошибка", mapped)
	}
}
