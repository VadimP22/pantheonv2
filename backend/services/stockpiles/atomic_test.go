package stockpiles

import (
	"errors"
	"sync"
	"testing"

	"backend/internal/testdb"
	model "backend/model/stockpiles"
	repo "backend/repository/stockpiles"
)

func TestUpdateReturnsSnapshot(t *testing.T) {
	db := testdb.New(t)
	svc := New(repo.New(db))

	created, err := svc.Create(model.Stockpile{
		Name:      "склад",
		Dimension: "overworld",
		IconName:  "minecraft:chest",
		X:         1,
		Y:         2,
		Z:         3,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	updated, err := svc.Update(created.ID, model.UpdateStockpileInput{
		Name: ptr("новое имя"),
		X:    ptr(9.0),
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.ID != created.ID || updated.Name != "новое имя" || updated.X != 9.0 {
		t.Fatalf("снимок = %+v", updated)
	}
	if updated.Dimension != "overworld" || updated.IconName != "minecraft:chest" || updated.Y != 2 || updated.Z != 3 {
		t.Fatalf("неизменённые поля потеряны: %+v", updated)
	}
	if updated.UpdatedAt.IsZero() {
		t.Fatal("UpdatedAt нулевой")
	}
}

func TestUpdateAtomicUnderConcurrentDelete(t *testing.T) {
	path, admin := openConcurrentStockpilesDB(t)
	updateSvc := New(repo.New(openConcurrentStockpilesHandle(t, path)))
	deleteSvc := New(repo.New(openConcurrentStockpilesHandle(t, path)))

	const iterations = 25
	for i := 0; i < iterations; i++ {
		res, err := admin.Exec(
			"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES ('склад', 'overworld', 'minecraft:chest', 0, 0, 0, '')",
		)
		if err != nil {
			t.Fatalf("засеять склад: %v", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("id склада: %v", err)
		}

		var (
			wg        sync.WaitGroup
			updateErr error
			deleteErr error
			snapshot  model.Stockpile
		)
		start := make(chan struct{})
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			snapshot, updateErr = updateSvc.Update(id, model.UpdateStockpileInput{Name: ptr("новое имя")})
		}()
		go func() {
			defer wg.Done()
			<-start
			deleteErr = deleteSvc.Delete(id)
		}()
		close(start)
		wg.Wait()

		if deleteErr != nil {
			t.Fatalf("итерация %d: Delete: %v", i, deleteErr)
		}
		switch {
		case updateErr == nil:
			if snapshot.ID != id || snapshot.Name != "новое имя" || snapshot.UpdatedAt.IsZero() {
				t.Fatalf("итерация %d: некорректный снимок %+v", i, snapshot)
			}
		case errors.Is(updateErr, ErrNotFound):
		default:
			t.Fatalf("итерация %d: Update: неожиданная ошибка %v", i, updateErr)
		}

		var count int
		if err := admin.QueryRow("SELECT COUNT(*) FROM stockpiles WHERE id = ?", id).Scan(&count); err != nil {
			t.Fatalf("итерация %d: посчитать склады: %v", i, err)
		}
		if count != 0 {
			t.Fatalf("итерация %d: склад остался после Delete", i)
		}
	}
}
