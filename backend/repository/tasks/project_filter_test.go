package tasks

import (
	"testing"
)

func TestTaskStockpileName(t *testing.T) {
	r, db := newRepo(t)
	stockpileID := seedStockpile(t, db, "Северный склад")

	withStockpileTask, err := r.CreateAtomic("со складом", "", "minecraft:stone", false, false, "minecraft:stone", 0, 0, &stockpileID, nil)
	if err != nil {
		t.Fatalf("CreateAtomic со складом: %v", err)
	}
	withoutStockpileTask, err := r.CreateAtomic("без склада", "", "minecraft:stone", true, false, "", 0, 0, nil, nil)
	if err != nil {
		t.Fatalf("CreateAtomic без склада: %v", err)
	}

	t.Run("со складом", func(t *testing.T) {
		got, err := r.GetByID(withStockpileTask.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.StockpileName != "Северный склад" {
			t.Fatalf("StockpileName = %q, ожидается %q", got.StockpileName, "Северный склад")
		}
	})

	t.Run("без склада", func(t *testing.T) {
		got, err := r.GetByID(withoutStockpileTask.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.StockpileName != "" {
			t.Fatalf("StockpileName = %q, ожидается пустая строка", got.StockpileName)
		}
	})

	t.Run("в списке", func(t *testing.T) {
		page, err := r.ListPage(10, 0, 0, false, nil, nil)
		if err != nil {
			t.Fatalf("ListPage: %v", err)
		}
		names := make(map[int64]string, len(page.Items))
		for _, item := range page.Items {
			names[item.ID] = item.StockpileName
		}
		if names[withStockpileTask.ID] != "Северный склад" || names[withoutStockpileTask.ID] != "" {
			t.Fatalf("имена складов = %v", names)
		}
	})

	t.Run("пустое имя склада", func(t *testing.T) {
		emptyStockpileID := seedStockpile(t, db, "")
		created, err := r.CreateAtomic("пустой склад", "", "minecraft:stone", false, false, "minecraft:stone", 0, 0, &emptyStockpileID, nil)
		if err != nil {
			t.Fatalf("CreateAtomic с пустым именем склада: %v", err)
		}
		got, err := r.GetByID(created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.StockpileName != "" {
			t.Fatalf("StockpileName = %q, ожидается пустая строка", got.StockpileName)
		}
	})
}

func TestTasksByProject(t *testing.T) {
	r, db := newRepo(t)
	firstProject := seedProject(t, db, "Первый")
	secondProject := seedProject(t, db, "Второй")
	first := seedTask(t, db, "первая", false, 0)
	second := seedTask(t, db, "вторая", false, 0)
	foreign := seedTask(t, db, "чужая", false, 0)
	deleted := seedTask(t, db, "удалённая", true, 0)
	linkTaskToProject(t, db, firstProject, first)
	linkTaskToProject(t, db, firstProject, second)
	linkTaskToProject(t, db, firstProject, deleted)
	linkTaskToProject(t, db, secondProject, foreign)
	userID := seedUser(t, db, "neo")
	addParticipant(t, db, first, userID)

	t.Run("список и пагинация", func(t *testing.T) {
		page, err := r.ListPage(10, 0, userID, false, &firstProject, nil)
		if err != nil {
			t.Fatalf("ListPage: %v", err)
		}
		if page.Total != 2 || page.TotalAll != 3 || page.TotalMine != 1 {
			t.Fatalf("итоги = %d/%d/%d, ожидается 2/3/1", page.Total, page.TotalAll, page.TotalMine)
		}
		if len(page.Items) != 2 || page.Items[0].ID != first || page.Items[1].ID != second {
			t.Fatalf("items = %+v, ожидается [%d %d]", page.Items, first, second)
		}

		page, err = r.ListPage(1, 1, userID, false, &firstProject, nil)
		if err != nil {
			t.Fatalf("ListPage пагинация: %v", err)
		}
		if len(page.Items) != 1 || page.Items[0].ID != second {
			t.Fatalf("вторая страница = %+v, ожидается [%d]", page.Items, second)
		}
	})

	t.Run("подсчёт другого проекта", func(t *testing.T) {
		page, err := r.ListPage(10, 0, userID, false, &secondProject, nil)
		if err != nil {
			t.Fatalf("ListPage второй проект: %v", err)
		}
		if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != foreign {
			t.Fatalf("page = %+v, ожидается foreign проект", page)
		}
	})

	t.Run("проект и пользователь", func(t *testing.T) {
		page, err := r.ListPage(10, 0, userID, true, &firstProject, nil)
		if err != nil {
			t.Fatalf("ListPage проект и пользователь: %v", err)
		}
		if page.Total != 1 || page.TotalAll != 3 || page.TotalMine != 1 {
			t.Fatalf("итоги = %d/%d/%d, ожидается 1/3/1", page.Total, page.TotalAll, page.TotalMine)
		}
		if len(page.Items) != 1 || page.Items[0].ID != first {
			t.Fatalf("items = %+v, ожидается [%d]", page.Items, first)
		}
	})

	t.Run("неизвестный проект", func(t *testing.T) {
		missing := int64(999)
		page, err := r.ListPage(10, 0, userID, false, &missing, nil)
		if err != nil {
			t.Fatalf("ListPage неизвестный: %v", err)
		}
		if page.Items == nil {
			t.Fatal("ListPage вернул nil")
		}
		if page.Total != 0 || len(page.Items) != 0 {
			t.Fatalf("page = %+v, ожидается пустая выборка", page)
		}
	})
}
