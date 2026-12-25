package item_registry

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"backend/internal/benchdb"
	model "backend/model/item_registry"
)

var (
	benchItemRegistryLocalizationsSink []model.ItemLocalization
	benchItemRegistryExistsSink        bool
	benchItemRegistryGetSink           *model.ItemLocalization
	benchItemRegistrySnapshotSink      []model.ItemLocalization
	benchItemRegistryErrSink           error
)

func benchNewItemRegistryRepo(b *testing.B) (*ItemRegistryRepository, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(db), db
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

func BenchmarkItemRegistryExistsByItemID(b *testing.B) {
	repo, db := benchNewItemRegistryRepo(b)
	benchSeedItemRegistry(b, db)

	cases := []struct {
		name   string
		itemID string
		want   bool
	}{
		{name: "найдено", itemID: "minecraft:item_100", want: true},
		{name: "не найдено", itemID: "minecraft:missing", want: false},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				exists, err := repo.ExistsByItemID(tc.itemID)
				if err != nil {
					b.Fatalf("ExistsByItemID: %v", err)
				}
				if exists != tc.want {
					b.Fatalf("ExistsByItemID = %v, ожидается %v", exists, tc.want)
				}
				benchItemRegistryExistsSink = exists
			}
		})
	}
}

func BenchmarkItemRegistryGetByItemID(b *testing.B) {
	repo, db := benchNewItemRegistryRepo(b)
	benchSeedItemRegistry(b, db)

	b.Run("найдено", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			got, err := repo.GetByItemID("ru", "minecraft:item_100")
			if err != nil {
				b.Fatalf("GetByItemID: %v", err)
			}
			if got == nil {
				b.Fatal("GetByItemID вернул nil")
			}
			benchItemRegistryGetSink = got
		}
	})

	b.Run("не найдено", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := repo.GetByItemID("ru", "minecraft:missing")
			if !errors.Is(err, sql.ErrNoRows) {
				b.Fatalf("GetByItemID: err = %v, ожидается sql.ErrNoRows", err)
			}
			benchItemRegistryErrSink = err
		}
	})
}

func BenchmarkItemRegistryAllLocalizations(b *testing.B) {
	repo, db := benchNewItemRegistryRepo(b)
	benchSeedItemRegistry(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := repo.AllLocalizations()
		if err != nil {
			b.Fatalf("AllLocalizations: %v", err)
		}
		if len(items) != 400 {
			b.Fatalf("len(items) = %d, ожидается 400", len(items))
		}
		benchItemRegistryLocalizationsSink = items
	}
}

func BenchmarkItemRegistryLocalizationsSnapshot(b *testing.B) {
	repo, db := benchNewItemRegistryRepo(b)
	benchSeedItemRegistry(b, db)

	b.Run("холодный кэш", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			repo.ResetLocalizationsSnapshot()
			items, err := repo.LocalizationsSnapshot()
			if err != nil {
				b.Fatalf("LocalizationsSnapshot: %v", err)
			}
			if len(items) != 400 {
				b.Fatalf("len(items) = %d, ожидается 400", len(items))
			}
			benchItemRegistrySnapshotSink = items
		}
	})

	b.Run("тёплый кэш", func(b *testing.B) {
		warmed, err := repo.LocalizationsSnapshot()
		if err != nil {
			b.Fatalf("прогрев LocalizationsSnapshot: %v", err)
		}
		if len(warmed) != 400 {
			b.Fatalf("len(warmed) = %d, ожидается 400", len(warmed))
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			items, err := repo.LocalizationsSnapshot()
			if err != nil {
				b.Fatalf("LocalizationsSnapshot: %v", err)
			}
			if len(items) != 400 {
				b.Fatalf("len(items) = %d, ожидается 400", len(items))
			}
			benchItemRegistrySnapshotSink = items
		}
	})
}
