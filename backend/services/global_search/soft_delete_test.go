package global_search

import (
	"testing"
)

func TestSoftDeleteGlobalSearchHidden(t *testing.T) {
	svc, db := newService(t)
	activeProject := seedProject(t, db, "Alpha активный", "описание", "", 1)
	deletedProject := seedProject(t, db, "Alpha удалённый", "описание", "", 1)
	if _, err := db.Exec("UPDATE projects SET deleted = 1 WHERE id = ?", deletedProject); err != nil {
		t.Fatalf("мягко удалить проект: %v", err)
	}
	activeTask := seedTask(t, db, "Alpha задача", "описание", "minecraft:stick", 0)
	deletedTask := seedTask(t, db, "Alpha старая задача", "описание", "minecraft:stick", 1)
	activeStockpile := seedStockpile(t, db, "Alpha склад", "overworld", "minecraft:chest")
	deletedStockpile := seedStockpile(t, db, "Alpha старый склад", "overworld", "minecraft:chest")
	if _, err := db.Exec("UPDATE stockpiles SET deleted = 1 WHERE id = ?", deletedStockpile); err != nil {
		t.Fatalf("мягко удалить склад: %v", err)
	}

	res, err := svc.Search("Alpha", nil)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	seen := map[string]map[int64]bool{}
	for _, section := range res.Sections {
		for _, item := range section.Results {
			if seen[item.Kind] == nil {
				seen[item.Kind] = map[int64]bool{}
			}
			seen[item.Kind][item.ID] = true
		}
	}
	if len(seen["project"]) != 1 || !seen["project"][activeProject] || seen["project"][deletedProject] {
		t.Fatalf("проекты в поиске: %+v", seen["project"])
	}
	if len(seen["task"]) != 1 || !seen["task"][activeTask] || seen["task"][deletedTask] {
		t.Fatalf("задачи в поиске: %+v", seen["task"])
	}
	if len(seen["stockpile"]) != 1 || !seen["stockpile"][activeStockpile] || seen["stockpile"][deletedStockpile] {
		t.Fatalf("склады в поиске: %+v", seen["stockpile"])
	}
}
