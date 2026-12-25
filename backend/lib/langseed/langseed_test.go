package langseed

import (
	"encoding/json"
	"slices"
	"sort"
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

func TestPrepareEntriesMatchesRUJSON(t *testing.T) {
	entries, err := prepareEntries()
	if err != nil {
		t.Fatalf("prepareEntries: %v", err)
	}
	if len(entries) != 1877 {
		t.Fatalf("len(entries) = %d, ожидается 1877", len(entries))
	}

	var raw map[string]string
	if err := json.Unmarshal(ruJSON, &raw); err != nil {
		t.Fatalf("разобрать ruJSON: %v", err)
	}
	itemCount, blockCount := 0, 0
	for key, name := range raw {
		if name == "" || !itemKeyRe.MatchString(key) {
			continue
		}
		switch {
		case strings.HasPrefix(key, "item."):
			itemCount++
		case strings.HasPrefix(key, "block."):
			blockCount++
		}
	}
	if itemCount != 577 || blockCount != 1300 {
		t.Fatalf("item=%d block=%d, ожидается 577 и 1300", itemCount, blockCount)
	}
	if len(entries) != itemCount+blockCount {
		t.Fatalf("len(entries) = %d, ожидается %d", len(entries), itemCount+blockCount)
	}
	if !sort.SliceIsSorted(entries[:itemCount], func(i, j int) bool {
		return entries[i].itemID < entries[j].itemID
	}) {
		t.Fatal("item-записи не отсортированы по itemID")
	}
	blocks := entries[itemCount:]
	if !sort.SliceIsSorted(blocks, func(i, j int) bool {
		return blocks[i].itemID < blocks[j].itemID
	}) {
		t.Fatal("block-записи не отсортированы по itemID")
	}
	repeated, err := prepareEntries()
	if err != nil {
		t.Fatalf("повторный prepareEntries: %v", err)
	}
	if !slices.Equal(entries, repeated) {
		t.Fatal("повторный prepareEntries вернул другой порядок")
	}
	var wheatNames []string
	for _, entry := range entries {
		if entry.itemID == "minecraft:wheat" {
			wheatNames = append(wheatNames, entry.name)
		}
	}
	if len(wheatNames) != 2 || wheatNames[0] != "Пшеница" || wheatNames[1] != "Ростки пшеницы" {
		t.Fatalf("записи minecraft:wheat = %v, ожидается [Пшеница Ростки пшеницы]", wheatNames)
	}

	expected := make(map[string]string, len(entries))
	for _, entry := range entries {
		if _, exists := expected[entry.itemID]; !exists {
			expected[entry.itemID] = entry.name
		}
	}
	if len(expected) != 1869 {
		t.Fatalf("уникальных item_id = %d, ожидается 1869", len(expected))
	}

	db := testdb.New(t)
	if err := Run(db); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM item_localizations WHERE lang = 'ru'").Scan(&count); err != nil {
		t.Fatalf("посчитать локализации: %v", err)
	}
	if count != 1869 {
		t.Fatalf("локализаций = %d, ожидается 1869", count)
	}

	rows, err := db.Query("SELECT item_id, item_name FROM item_localizations WHERE lang = 'ru'")
	if err != nil {
		t.Fatalf("выбрать локализации: %v", err)
	}
	got := make(map[string]string, count)
	for rows.Next() {
		var itemID, name string
		if err := rows.Scan(&itemID, &name); err != nil {
			_ = rows.Close()
			t.Fatalf("scan локализации: %v", err)
		}
		got[itemID] = name
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatalf("итерация локализаций: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("закрыть rows: %v", err)
	}
	if len(got) != len(expected) {
		t.Fatalf("получено строк = %d, ожидается %d", len(got), len(expected))
	}
	for itemID, wantName := range expected {
		gotName, ok := got[itemID]
		if !ok {
			t.Fatalf("отсутствует item_id %q", itemID)
		}
		if gotName != wantName {
			t.Fatalf("item_id %q: name = %q, ожидается %q", itemID, gotName, wantName)
		}
	}

	representatives := map[string]string{
		"minecraft:stick":         "Палка",
		"minecraft:stone":         "Камень",
		"minecraft:diamond_sword": "Алмазный меч",
		"minecraft:oak_planks":    "Дубовые доски",
		"minecraft:wheat":         "Пшеница",
	}
	for itemID, wantName := range representatives {
		if got[itemID] != wantName {
			t.Fatalf("item_id %q = %q, ожидается %q", itemID, got[itemID], wantName)
		}
	}
	for itemID, name := range got {
		if !strings.HasPrefix(itemID, "minecraft:") {
			t.Fatalf("item_id без префикса minecraft: %q", itemID)
		}
		if strings.TrimSpace(name) == "" {
			t.Fatalf("пустое имя для %q", itemID)
		}
	}
	var seededCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM seeded_languages WHERE lang = 'ru'").Scan(&seededCount); err != nil {
		t.Fatalf("посчитать seeded_languages: %v", err)
	}
	if seededCount != 1 {
		t.Fatalf("seeded_languages = %d, ожидается 1", seededCount)
	}
	var seededAt string
	if err := db.QueryRow("SELECT seeded_at FROM seeded_languages WHERE lang = 'ru'").Scan(&seededAt); err != nil {
		t.Fatalf("прочитать seeded_at: %v", err)
	}
	if strings.TrimSpace(seededAt) == "" {
		t.Fatal("seeded_at пустой")
	}
}

func TestRunPreservesExistingData(t *testing.T) {
	db := testdb.New(t)
	if err := Run(db); err != nil {
		t.Fatalf("первый Run: %v", err)
	}
	var countBefore int
	if err := db.QueryRow("SELECT COUNT(*) FROM item_localizations WHERE lang = 'ru'").Scan(&countBefore); err != nil {
		t.Fatalf("посчитать строки до: %v", err)
	}
	var seededAtBefore string
	if err := db.QueryRow("SELECT seeded_at FROM seeded_languages WHERE lang = 'ru'").Scan(&seededAtBefore); err != nil {
		t.Fatalf("прочитать seeded_at до: %v", err)
	}
	if _, err := db.Exec(
		"UPDATE item_localizations SET item_name = ? WHERE lang = 'ru' AND item_id = ?",
		"Ручное имя", "minecraft:stick",
	); err != nil {
		t.Fatalf("изменить строку вручную: %v", err)
	}

	if err := Run(db); err != nil {
		t.Fatalf("повторный Run: %v", err)
	}
	var name string
	if err := db.QueryRow(
		"SELECT item_name FROM item_localizations WHERE lang = 'ru' AND item_id = ?", "minecraft:stick",
	).Scan(&name); err != nil {
		t.Fatalf("прочитать изменённую строку: %v", err)
	}
	if name != "Ручное имя" {
		t.Fatalf("изменённое имя перезаписано: %q", name)
	}
	var countAfter int
	if err := db.QueryRow("SELECT COUNT(*) FROM item_localizations WHERE lang = 'ru'").Scan(&countAfter); err != nil {
		t.Fatalf("посчитать строки после: %v", err)
	}
	if countAfter != countBefore {
		t.Fatalf("количество строк изменилось: %d -> %d", countBefore, countAfter)
	}
	var seededAtAfter string
	if err := db.QueryRow("SELECT seeded_at FROM seeded_languages WHERE lang = 'ru'").Scan(&seededAtAfter); err != nil {
		t.Fatalf("прочитать seeded_at после: %v", err)
	}
	if seededAtAfter != seededAtBefore {
		t.Fatalf("seeded_at изменился: %q -> %q", seededAtBefore, seededAtAfter)
	}
	var seededCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM seeded_languages").Scan(&seededCount); err != nil {
		t.Fatalf("посчитать seeded_languages: %v", err)
	}
	if seededCount != 1 {
		t.Fatalf("seeded_languages = %d, ожидается 1", seededCount)
	}
}

func TestPrepareEntriesFilteringAndPrecedence(t *testing.T) {
	old := ruJSON
	t.Cleanup(func() {
		ruJSON = old
	})
	fixture := map[string]string{
		"item.minecraft.test_item":          "Предмет",
		"block.minecraft.test_item":         "Блок",
		"block.minecraft.block_only":        "Блок только",
		"item.minecraft.empty":              "",
		"block.minecraft.banner.base.black": "Баннер",
		"minecraft.no_prefix":               "Без префикса",
		"item.minecraft.BadCase":            "Регистр",
		"item.minecraft.with space":         "Пробел",
		"other.key":                         "Другое",
		"item.minecraft.slash/name":         "Слэш",
	}
	raw, err := json.Marshal(fixture)
	if err != nil {
		t.Fatalf("собрать fixture: %v", err)
	}
	ruJSON = raw

	entries, err := prepareEntries()
	if err != nil {
		t.Fatalf("prepareEntries: %v", err)
	}
	if len(entries) != 4 {
		t.Fatalf("len(entries) = %d, ожидается 4: %+v", len(entries), entries)
	}
	wantOrder := []seedEntry{
		{itemID: "minecraft:slash/name", name: "Слэш"},
		{itemID: "minecraft:test_item", name: "Предмет"},
		{itemID: "minecraft:block_only", name: "Блок только"},
		{itemID: "minecraft:test_item", name: "Блок"},
	}
	if !slices.Equal(entries, wantOrder) {
		t.Fatalf("entries = %+v, ожидается %+v", entries, wantOrder)
	}
	repeated, err := prepareEntries()
	if err != nil {
		t.Fatalf("повторный prepareEntries: %v", err)
	}
	if !slices.Equal(entries, repeated) {
		t.Fatalf("повторный prepareEntries = %+v, ожидается %+v", repeated, wantOrder)
	}
	testItemNames := make([]string, 0, 2)
	for _, entry := range entries {
		if entry.itemID == "minecraft:test_item" {
			testItemNames = append(testItemNames, entry.name)
		}
	}
	if len(testItemNames) != 2 || testItemNames[0] != "Предмет" || testItemNames[1] != "Блок" {
		t.Fatalf("записи minecraft:test_item = %v, ожидается [Предмет Блок]", testItemNames)
	}

	db := testdb.New(t)
	if err := seedRU(db); err != nil {
		t.Fatalf("seedRU: %v", err)
	}
	rows, err := db.Query("SELECT item_id, item_name FROM item_localizations WHERE lang = 'ru'")
	if err != nil {
		t.Fatalf("выбрать локализации: %v", err)
	}
	got := make(map[string]string)
	for rows.Next() {
		var itemID, name string
		if err := rows.Scan(&itemID, &name); err != nil {
			_ = rows.Close()
			t.Fatalf("scan: %v", err)
		}
		got[itemID] = name
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatalf("итерация: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("закрыть rows: %v", err)
	}
	expected := map[string]string{
		"minecraft:test_item":  "Предмет",
		"minecraft:block_only": "Блок только",
		"minecraft:slash/name": "Слэш",
	}
	if len(got) != len(expected) {
		t.Fatalf("строк = %d (%v), ожидается %d", len(got), got, len(expected))
	}
	for itemID, wantName := range expected {
		if got[itemID] != wantName {
			t.Fatalf("item_id %q = %q, ожидается %q", itemID, got[itemID], wantName)
		}
	}
	var seededCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM seeded_languages WHERE lang = 'ru'").Scan(&seededCount); err != nil {
		t.Fatalf("посчитать seeded_languages: %v", err)
	}
	if seededCount != 1 {
		t.Fatalf("seeded_languages = %d, ожидается 1", seededCount)
	}
	var seededAt string
	if err := db.QueryRow("SELECT seeded_at FROM seeded_languages WHERE lang = 'ru'").Scan(&seededAt); err != nil {
		t.Fatalf("прочитать seeded_at: %v", err)
	}
	if strings.TrimSpace(seededAt) == "" {
		t.Fatal("seeded_at пустой")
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

func TestPrepareEntriesDeterministicOrder(t *testing.T) {
	original := ruJSON
	t.Cleanup(func() {
		ruJSON = original
	})

	ids := []string{
		"alpha", "beta", "delta", "epsilon", "eta", "gamma",
		"iota", "kappa", "lambda", "shared", "theta", "zeta",
	}
	fixture := make(map[string]string, len(ids)*2+4)
	for _, id := range ids {
		fixture["item.minecraft."+id] = "Предмет " + id
		fixture["block.minecraft."+id] = "Блок " + id
	}
	fixture["item.minecraft.Empty"] = "Регистр"
	fixture["block.minecraft.bad-name"] = "Дефис"
	fixture["item.minecraft.blank"] = ""
	fixture["other.key"] = "Другое"

	raw, err := json.Marshal(fixture)
	if err != nil {
		t.Fatalf("собрать fixture: %v", err)
	}
	ruJSON = raw

	want := make([]seedEntry, 0, len(ids)*2)
	for _, id := range ids {
		want = append(want, seedEntry{itemID: "minecraft:" + id, name: "Предмет " + id})
	}
	for _, id := range ids {
		want = append(want, seedEntry{itemID: "minecraft:" + id, name: "Блок " + id})
	}

	entries, err := prepareEntries()
	if err != nil {
		t.Fatalf("prepareEntries: %v", err)
	}
	if !slices.Equal(entries, want) {
		t.Fatalf("entries = %+v, ожидается %+v", entries, want)
	}
	for i := 0; i < len(ids); i++ {
		if !strings.HasPrefix(entries[i].name, "Предмет ") {
			t.Fatalf("запись %d = %+v, ожидается item-запись", i, entries[i])
		}
	}
	for i := len(ids); i < len(entries); i++ {
		if !strings.HasPrefix(entries[i].name, "Блок ") {
			t.Fatalf("запись %d = %+v, ожидается block-запись", i, entries[i])
		}
	}
	for i := 0; i < 20; i++ {
		repeated, err := prepareEntries()
		if err != nil {
			t.Fatalf("повторный prepareEntries #%d: %v", i+1, err)
		}
		if !slices.Equal(repeated, entries) {
			t.Fatalf("повторный prepareEntries #%d = %+v, ожидается %+v", i+1, repeated, entries)
		}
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
