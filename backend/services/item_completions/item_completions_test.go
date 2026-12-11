package item_completions

import (
	"database/sql"
	"errors"
	"slices"
	"testing"

	"backend/internal/testdb"
	repo "backend/repository/item_registry"
)

// seedItem вставляет запись локализации предмета.
func seedItem(t *testing.T, db *sql.DB, lang, itemID, name string) {
	t.Helper()
	if _, err := db.Exec(
		"INSERT INTO item_localizations (lang, item_id, item_name) VALUES (?, ?, ?)",
		lang, itemID, name,
	); err != nil {
		t.Fatalf("засеять предмет %q/%q: %v", lang, itemID, err)
	}
}

// newService собирает сервис автодополнения поверх тестовой БД с засеянным реестром.
func newService(t *testing.T) (*ItemCompletionsService, *sql.DB) {
	t.Helper()
	db := testdb.New(t)
	seedItem(t, db, "en", "minecraft:oak_log", "Oak Log")
	seedItem(t, db, "ru", "minecraft:oak_log", "Дубовое брёвно")
	seedItem(t, db, "en", "minecraft:oak_planks", "Oak Planks")
	seedItem(t, db, "en", "minecraft:stick", "Stick")
	seedItem(t, db, "en", "minecraft:stone", "Stone")
	return New(repo.New(db)), db
}

func TestCompletionsValidation(t *testing.T) {
	svc, _ := newService(t)

	tests := []struct {
		name  string
		query string
		limit int
	}{
		{name: "пустой query", query: "", limit: 10},
		{name: "query из пробелов", query: "   ", limit: 10},
		{name: "limit = 0", query: "oak", limit: 0},
		{name: "limit < 0", query: "oak", limit: -1},
		{name: "limit > 100", query: "oak", limit: 101},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.Completions(tc.query, tc.limit); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}
}

func TestCompletionsRanking(t *testing.T) {
	svc, _ := newService(t)

	t.Run("совпадение по имени раньше и сортировка", func(t *testing.T) {
		got, err := svc.Completions("oak", 10)
		if err != nil {
			t.Fatalf("Completions: %v", err)
		}
		want := []string{"minecraft:oak_log", "minecraft:oak_planks"}
		if !slices.Equal(got, want) {
			t.Fatalf("Completions(oak) = %v, ожидается %v", got, want)
		}
	})

	t.Run("префикс и сортировка по item_id", func(t *testing.T) {
		got, err := svc.Completions("st", 10)
		if err != nil {
			t.Fatalf("Completions: %v", err)
		}
		want := []string{"minecraft:stick", "minecraft:stone"}
		if !slices.Equal(got, want) {
			t.Fatalf("Completions(st) = %v, ожидается %v", got, want)
		}
	})
}

func TestCompletionsDedup(t *testing.T) {
	svc, _ := newService(t)

	got, err := svc.Completions("oak", 10)
	if err != nil {
		t.Fatalf("Completions: %v", err)
	}

	count := 0
	for _, id := range got {
		if id == "minecraft:oak_log" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("minecraft:oak_log встречается %d раз, ожидается 1 (got=%v)", count, got)
	}
}

func TestCompletionsLimit(t *testing.T) {
	svc, _ := newService(t)

	got, err := svc.Completions("st", 1)
	if err != nil {
		t.Fatalf("Completions: %v", err)
	}
	want := []string{"minecraft:stick"}
	if !slices.Equal(got, want) {
		t.Fatalf("Completions(st, 1) = %v, ожидается %v", got, want)
	}
}

func TestCompletionsEmptyResult(t *testing.T) {
	svc, _ := newService(t)

	got, err := svc.Completions("zzzz", 10)
	if err != nil {
		t.Fatalf("Completions: %v", err)
	}
	if got == nil {
		t.Fatal("результат nil, ожидался пустой не-nil слайс")
	}
	if len(got) != 0 {
		t.Fatalf("результат = %v, ожидается пустой", got)
	}
}
