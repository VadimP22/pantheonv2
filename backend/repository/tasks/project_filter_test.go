package tasks

import (
	"testing"
)

func TestTaskStockpileName(t *testing.T) {
	r, db := newRepo(t)
	stockpileID := seedStockpile(t, db, "Северный склад")

	withStockpile, err := r.Create("со складом", "", "minecraft:stone", false, false, "minecraft:stone", 0, 0, &stockpileID)
	if err != nil {
		t.Fatalf("Create со складом: %v", err)
	}
	withoutStockpile, err := r.Create("без склада", "", "minecraft:stone", false, false, "minecraft:stone", 0, 0, nil)
	if err != nil {
		t.Fatalf("Create без склада: %v", err)
	}

	t.Run("со складом", func(t *testing.T) {
		got, err := r.GetByID(withStockpile)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.StockpileName != "Северный склад" {
			t.Fatalf("StockpileName = %q, ожидается %q", got.StockpileName, "Северный склад")
		}
	})

	t.Run("без склада", func(t *testing.T) {
		got, err := r.GetByID(withoutStockpile)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.StockpileName != "" {
			t.Fatalf("StockpileName = %q, ожидается пустая строка", got.StockpileName)
		}
	})

	t.Run("в списке", func(t *testing.T) {
		items, err := r.ListPaged(10, 0)
		if err != nil {
			t.Fatalf("ListPaged: %v", err)
		}
		names := make(map[int64]string, len(items))
		for _, item := range items {
			names[item.ID] = item.StockpileName
		}
		if names[withStockpile] != "Северный склад" || names[withoutStockpile] != "" {
			t.Fatalf("имена складов = %v", names)
		}
	})

	t.Run("пустое имя склада", func(t *testing.T) {
		emptyStockpileID := seedStockpile(t, db, "")
		id, err := r.Create("пустой склад", "", "minecraft:stone", false, false, "minecraft:stone", 0, 0, &emptyStockpileID)
		if err != nil {
			t.Fatalf("Create с пустым именем склада: %v", err)
		}
		got, err := r.GetByID(id)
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
		items, err := r.ListPagedByProject(firstProject, 10, 0)
		if err != nil {
			t.Fatalf("ListPagedByProject: %v", err)
		}
		if len(items) != 2 || items[0].ID != first || items[1].ID != second {
			t.Fatalf("items = %+v, ожидается [%d %d]", items, first, second)
		}

		page, err := r.ListPagedByProject(firstProject, 1, 1)
		if err != nil {
			t.Fatalf("ListPagedByProject пагинация: %v", err)
		}
		if len(page) != 1 || page[0].ID != second {
			t.Fatalf("вторая страница = %+v, ожидается [%d]", page, second)
		}
	})

	t.Run("подсчёт", func(t *testing.T) {
		count, err := r.CountByProject(firstProject)
		if err != nil {
			t.Fatalf("CountByProject: %v", err)
		}
		if count != 2 {
			t.Fatalf("count = %d, ожидается 2", count)
		}

		otherCount, err := r.CountByProject(secondProject)
		if err != nil {
			t.Fatalf("CountByProject второй проект: %v", err)
		}
		if otherCount != 1 {
			t.Fatalf("count второго проекта = %d, ожидается 1", otherCount)
		}
	})

	t.Run("проект и пользователь", func(t *testing.T) {
		items, err := r.ListPagedByProjectAndUser(firstProject, userID, 10, 0)
		if err != nil {
			t.Fatalf("ListPagedByProjectAndUser: %v", err)
		}
		if len(items) != 1 || items[0].ID != first {
			t.Fatalf("items = %+v, ожидается [%d]", items, first)
		}

		count, err := r.CountByProjectAndUser(firstProject, userID)
		if err != nil {
			t.Fatalf("CountByProjectAndUser: %v", err)
		}
		if count != 1 {
			t.Fatalf("count = %d, ожидается 1", count)
		}
	})

	t.Run("неизвестный проект", func(t *testing.T) {
		items, err := r.ListPagedByProject(999, 10, 0)
		if err != nil {
			t.Fatalf("ListPagedByProject неизвестный: %v", err)
		}
		if items == nil {
			t.Fatal("ListPagedByProject вернул nil")
		}
		if len(items) != 0 {
			t.Fatalf("len(items) = %d, ожидается 0", len(items))
		}
	})
}
