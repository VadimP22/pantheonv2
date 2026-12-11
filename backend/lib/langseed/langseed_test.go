package langseed

import (
	"strings"
	"testing"

	"backend/internal/testdb"
)

func TestRunSeedsItemLocalizations(t *testing.T) {
	db := testdb.New(t)

	if err := Run(db); err != nil {
		t.Fatalf("Run: %v", err)
	}

	var count int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM item_localizations WHERE lang = 'ru'").Scan(&count); err != nil {
		t.Fatalf("посчитать локализации: %v", err)
	}
	if count <= 1000 {
		t.Fatalf("локализаций ru = %d, ожидается больше 1000", count)
	}

	var seededCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM seeded_languages").Scan(&seededCount); err != nil {
		t.Fatalf("посчитать seeded_languages: %v", err)
	}
	if seededCount != 1 {
		t.Fatalf("записей в seeded_languages = %d, ожидается 1", seededCount)
	}

	var seededAt string
	if err := db.QueryRow(
		"SELECT seeded_at FROM seeded_languages WHERE lang = 'ru'").Scan(&seededAt); err != nil {
		t.Fatalf("прочитать seeded_at: %v", err)
	}
	if strings.TrimSpace(seededAt) == "" {
		t.Fatal("seeded_at пустой")
	}

	var stickName string
	if err := db.QueryRow(
		"SELECT item_name FROM item_localizations WHERE lang = 'ru' AND item_id = 'minecraft:stick'",
	).Scan(&stickName); err != nil {
		t.Fatalf("прочитать локализацию minecraft:stick: %v", err)
	}
	if strings.TrimSpace(stickName) == "" {
		t.Fatal("название minecraft:stick пустое")
	}

	var foreign int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM item_localizations WHERE item_id NOT LIKE 'minecraft:%'").Scan(&foreign); err != nil {
		t.Fatalf("посчитать чужие item_id: %v", err)
	}
	if foreign != 0 {
		t.Fatalf("item_id без префикса minecraft: %d", foreign)
	}
}

func TestRunIdempotent(t *testing.T) {
	db := testdb.New(t)

	if err := Run(db); err != nil {
		t.Fatalf("первый Run: %v", err)
	}

	var totalBefore int
	if err := db.QueryRow("SELECT COUNT(*) FROM item_localizations").Scan(&totalBefore); err != nil {
		t.Fatalf("посчитать локализации до повторного запуска: %v", err)
	}
	var seededAtBefore string
	if err := db.QueryRow(
		"SELECT seeded_at FROM seeded_languages WHERE lang = 'ru'").Scan(&seededAtBefore); err != nil {
		t.Fatalf("прочитать seeded_at до повторного запуска: %v", err)
	}

	if err := Run(db); err != nil {
		t.Fatalf("второй Run: %v", err)
	}

	var totalAfter int
	if err := db.QueryRow("SELECT COUNT(*) FROM item_localizations").Scan(&totalAfter); err != nil {
		t.Fatalf("посчитать локализации после повторного запуска: %v", err)
	}
	if totalAfter != totalBefore {
		t.Fatalf("количество локализаций изменилось: %d -> %d", totalBefore, totalAfter)
	}

	var seededAtAfter string
	if err := db.QueryRow(
		"SELECT seeded_at FROM seeded_languages WHERE lang = 'ru'").Scan(&seededAtAfter); err != nil {
		t.Fatalf("прочитать seeded_at после повторного запуска: %v", err)
	}
	if seededAtAfter != seededAtBefore {
		t.Fatalf("seeded_at изменился: %q -> %q", seededAtBefore, seededAtAfter)
	}

	var seededCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM seeded_languages").Scan(&seededCount); err != nil {
		t.Fatalf("посчитать seeded_languages: %v", err)
	}
	if seededCount != 1 {
		t.Fatalf("записей в seeded_languages = %d, ожидается 1", seededCount)
	}
}
