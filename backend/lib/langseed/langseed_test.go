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

func TestPrepareEntries(t *testing.T) {
	original := ruJSON
	t.Cleanup(func() {
		ruJSON = original
	})

	tests := []struct {
		name      string
		rawJSON   string
		want      map[string]string
		wantError bool
	}{
		{
			name:      "некорректный JSON",
			rawJSON:   `{"item.minecraft.stick":`,
			wantError: true,
		},
		{
			name:    "пустой JSON-объект",
			rawJSON: `{}`,
			want:    map[string]string{},
		},
		{
			name:    "ключи не из item и block игнорируются",
			rawJSON: `{"entity.minecraft.zombie":"Зомби","gui.done":"Готово"}`,
			want:    map[string]string{},
		},
		{
			name: "некорректные идентификаторы пропускаются",
			rawJSON: `{
				"item.minecraft.Stick":"Заглавная",
				"item.minecraft.stick-extra":"Дефис",
				"item.minecraft.":"Пустой ID",
				"item.other.stick":"Чужое пространство",
				"item.minecraft.stick":"Палка",
				"block.minecraft.stone":"Камень"
			}`,
			want: map[string]string{
				"minecraft:stick": "Палка",
				"minecraft:stone": "Камень",
			},
		},
		{
			name: "пустые названия пропускаются",
			rawJSON: `{
				"item.minecraft.stick":"",
				"item.minecraft.dirt":"Земля",
				"block.minecraft.stone":""
			}`,
			want: map[string]string{
				"minecraft:dirt": "Земля",
			},
		},
		{
			name: "корректные item и block сохраняются",
			rawJSON: `{
				"item.minecraft.stick":"Палка",
				"block.minecraft.stone":"Камень",
				"block.minecraft.redstone_wire":"Красная пыль"
			}`,
			want: map[string]string{
				"minecraft:stick":         "Палка",
				"minecraft:stone":         "Камень",
				"minecraft:redstone_wire": "Красная пыль",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ruJSON = []byte(tc.rawJSON)
			entries, err := prepareEntries()
			if tc.wantError {
				if err == nil {
					t.Fatal("prepareEntries: ожидалась ошибка")
				}
				if len(entries) != 0 {
					t.Fatalf("записей = %d, ожидается 0", len(entries))
				}
				return
			}
			if err != nil {
				t.Fatalf("prepareEntries: %v", err)
			}
			got := make(map[string]string, len(entries))
			for _, entry := range entries {
				got[entry.itemID] = entry.name
			}
			if len(entries) != len(tc.want) {
				t.Fatalf("записей = %d, ожидается %d: %v", len(entries), len(tc.want), entries)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("уникальных itemID = %d, ожидается %d: %v", len(got), len(tc.want), got)
			}
			for itemID, wantName := range tc.want {
				if gotName, ok := got[itemID]; !ok || gotName != wantName {
					t.Fatalf("itemID %q: получено %q (ok=%v), ожидается %q", itemID, gotName, ok, wantName)
				}
			}
		})
	}
}

func TestRunRollsBackOnInsertError(t *testing.T) {
	db := testdb.New(t)

	if _, err := db.Exec(`CREATE TRIGGER fail_seed_marker BEFORE INSERT ON seeded_languages BEGIN SELECT RAISE(ABORT, 'fail seed'); END`); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}

	t.Run("ошибка откатывает транзакцию", func(t *testing.T) {
		if err := Run(db); err == nil {
			t.Fatal("Run: ожидалась ошибка вставки")
		}

		var localizationCount int
		if err := db.QueryRow("SELECT COUNT(*) FROM item_localizations").Scan(&localizationCount); err != nil {
			t.Fatalf("посчитать локализации: %v", err)
		}
		if localizationCount != 0 {
			t.Fatalf("локализаций = %d, ожидается 0", localizationCount)
		}

		var seededCount int
		if err := db.QueryRow("SELECT COUNT(*) FROM seeded_languages").Scan(&seededCount); err != nil {
			t.Fatalf("посчитать seeded_languages: %v", err)
		}
		if seededCount != 0 {
			t.Fatalf("записей в seeded_languages = %d, ожидается 0", seededCount)
		}
	})

	if _, err := db.Exec("DROP TRIGGER fail_seed_marker"); err != nil {
		t.Fatalf("удалить триггер: %v", err)
	}

	t.Run("повторный запуск после устранения ошибки успешен", func(t *testing.T) {
		if err := Run(db); err != nil {
			t.Fatalf("Run после удаления триггера: %v", err)
		}

		var localizationCount int
		if err := db.QueryRow(
			"SELECT COUNT(*) FROM item_localizations WHERE lang = 'ru'",
		).Scan(&localizationCount); err != nil {
			t.Fatalf("посчитать локализации: %v", err)
		}
		if localizationCount <= 1000 {
			t.Fatalf("локализаций = %d, ожидается больше 1000", localizationCount)
		}

		var seededCount int
		if err := db.QueryRow(
			"SELECT COUNT(*) FROM seeded_languages WHERE lang = 'ru'",
		).Scan(&seededCount); err != nil {
			t.Fatalf("посчитать seeded_languages: %v", err)
		}
		if seededCount != 1 {
			t.Fatalf("записей в seeded_languages = %d, ожидается 1", seededCount)
		}
	})
}
