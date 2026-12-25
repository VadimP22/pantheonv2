package item_registry

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"backend/internal/benchdb"
	model "backend/model/item_registry"
	repo "backend/repository/item_registry"
)

var (
	benchItemRegistryGetSink model.ItemLocalization
	benchItemRegistryErrSink error
)

func benchNewItemRegistryService(b *testing.B) (*ItemRegistryService, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(repo.New(db)), db
}

func benchSeedItemRegistry(b *testing.B, db *sql.DB) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида item_registry: %v", err)
	}
	defer tx.Rollback()

	for i := 0; i < 200; i++ {
		itemID := fmt.Sprintf("minecraft:item_%03d", i)
		if _, err := tx.Exec(
			"INSERT INTO item_localizations (lang, item_id, item_name) VALUES (?, ?, ?)",
			"ru", itemID, fmt.Sprintf("Русский предмет %03d", i),
		); err != nil {
			b.Fatalf("вставить ru-локализацию %d: %v", i, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO item_localizations (lang, item_id, item_name) VALUES (?, ?, ?)",
			"en", itemID, fmt.Sprintf("English item %03d", i),
		); err != nil {
			b.Fatalf("вставить en-локализацию %d: %v", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид item_registry: %v", err)
	}
}

func BenchmarkItemRegistryGetByItemID(b *testing.B) {
	svc, db := benchNewItemRegistryService(b)
	benchSeedItemRegistry(b, db)

	b.Run("найдено", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			got, err := svc.GetByItemID("ru", "minecraft:item_100")
			if err != nil {
				b.Fatalf("GetByItemID: %v", err)
			}
			benchItemRegistryGetSink = got
		}
	})

	b.Run("не найдено", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := svc.GetByItemID("ru", "minecraft:missing")
			if !errors.Is(err, ErrNotFound) {
				b.Fatalf("GetByItemID: err = %v, ожидается ErrNotFound", err)
			}
			benchItemRegistryErrSink = err
		}
	})

	b.Run("некорректный ввод", func(b *testing.B) {
		cases := []struct {
			lang   string
			itemID string
		}{
			{lang: "", itemID: "minecraft:item_100"},
			{lang: "   ", itemID: "minecraft:item_100"},
			{lang: "ru", itemID: ""},
			{lang: "ru", itemID: "   "},
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			tc := cases[i%len(cases)]
			_, err := svc.GetByItemID(tc.lang, tc.itemID)
			if !errors.Is(err, ErrInvalidInput) {
				b.Fatalf("GetByItemID(%q, %q): err = %v, ожидается ErrInvalidInput", tc.lang, tc.itemID, err)
			}
			benchItemRegistryErrSink = err
		}
	})
}
