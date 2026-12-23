package stockpiles

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	model "backend/model/stockpiles"
	repo "backend/repository/stockpiles"
)

func TestMapConflict(t *testing.T) {
	if mapped := mapConflict(repo.ErrConflict); !errors.Is(mapped, ErrConflict) {
		t.Fatalf("mapConflict(repo.ErrConflict) = %v, ожидается ErrConflict", mapped)
	}
	if mapped := mapConflict(fmt.Errorf("wrap: %w", repo.ErrConflict)); !errors.Is(mapped, ErrConflict) {
		t.Fatalf("mapConflict(wrapped repo.ErrConflict) = %v, ожидается ErrConflict", mapped)
	}
	other := errors.New("boom")
	if got := mapConflict(other); got != other || errors.Is(got, ErrConflict) {
		t.Fatalf("обычная ошибка изменена: %v", got)
	}
}

func TestStockpilesBusyExhaustionReturnsConflict(t *testing.T) {
	path, admin := openConcurrentStockpilesDB(t)
	res, err := admin.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES ('склад', 'overworld', 'minecraft:chest', 0, 0, 0, '')",
	)
	if err != nil {
		t.Fatalf("засеять склад: %v", err)
	}
	spID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id склада: %v", err)
	}

	svcDB := openConcurrentStockpilesHandleTimeout(t, path, 0)
	svcDB.SetMaxOpenConns(16)
	svc := New(repo.New(svcDB))
	lockDB := openConcurrentStockpilesHandleTimeout(t, path, 0)
	lockConn, err := lockDB.Conn(context.Background())
	if err != nil {
		t.Fatalf("соединение для блокировки: %v", err)
	}
	defer lockConn.Close()
	if _, err := lockConn.ExecContext(context.Background(), "BEGIN EXCLUSIVE"); err != nil {
		t.Fatalf("взять эксклюзивную блокировку: %v", err)
	}
	released := false
	defer func() {
		if !released {
			_, _ = lockConn.ExecContext(context.Background(), "ROLLBACK")
		}
	}()

	type result struct {
		name string
		err  error
	}
	results := make(chan result, 3)
	start := make(chan struct{})
	var wg sync.WaitGroup
	run := func(name string, call func() error) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results <- result{name: name, err: call()}
		}()
	}
	run("ListPaged", func() error {
		_, err := svc.ListPaged(10, 0)
		return err
	})
	run("Count", func() error {
		_, err := svc.Count()
		return err
	})
	run("Update", func() error {
		_, err := svc.Update(spID, model.UpdateStockpileInput{Name: ptr("новое имя")})
		return err
	})
	close(start)
	wg.Wait()
	close(results)

	if _, err := lockConn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("снять блокировку: %v", err)
	}
	released = true

	for res := range results {
		if !errors.Is(res.err, ErrConflict) {
			t.Errorf("%s: err = %v, ожидается ErrConflict", res.name, res.err)
		}
	}

	var name string
	if err := admin.QueryRow("SELECT name FROM stockpiles WHERE id = ?", spID).Scan(&name); err != nil {
		t.Fatalf("прочитать склад: %v", err)
	}
	if name != "склад" {
		t.Fatalf("name = %q, ожидается исходное имя", name)
	}

	updated, err := svc.Update(spID, model.UpdateStockpileInput{Name: ptr("после блокировки")})
	if err != nil {
		t.Fatalf("Update после снятия блокировки: %v", err)
	}
	if updated.Name != "после блокировки" {
		t.Fatalf("name = %q, ожидается после блокировки", updated.Name)
	}
}
