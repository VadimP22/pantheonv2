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
		name   string
		err    error
		detail string
	}
	results := make(chan result, 8)
	start := make(chan struct{})
	var wg sync.WaitGroup
	run := func(name string, call func() (string, error)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			detail, err := call()
			results <- result{name: name, err: err, detail: detail}
		}()
	}
	run("Create", func() (string, error) {
		got, err := svc.Create(validStockpile())
		if got != (model.Stockpile{}) {
			return fmt.Sprintf("Create = %+v, ожидается нулевая структура", got), err
		}
		return "", err
	})
	run("GetByID", func() (string, error) {
		got, err := svc.GetByID(spID)
		if got != (model.Stockpile{}) {
			return fmt.Sprintf("GetByID = %+v, ожидается нулевая структура", got), err
		}
		return "", err
	})
	run("List", func() (string, error) {
		items, err := svc.List()
		if items != nil {
			return fmt.Sprintf("List = %+v, ожидается nil", items), err
		}
		return "", err
	})
	run("ListPaged", func() (string, error) {
		items, err := svc.ListPaged(10, 0)
		if items != nil {
			return fmt.Sprintf("ListPaged = %+v, ожидается nil", items), err
		}
		return "", err
	})
	run("Count", func() (string, error) {
		n, err := svc.Count()
		if n != 0 {
			return fmt.Sprintf("Count = %d, ожидается 0", n), err
		}
		return "", err
	})
	run("Search", func() (string, error) {
		items, err := svc.Search("склад")
		if items != nil {
			return fmt.Sprintf("Search = %+v, ожидается nil", items), err
		}
		return "", err
	})
	run("Update", func() (string, error) {
		got, err := svc.Update(spID, model.UpdateStockpileInput{Name: ptr("новое имя")})
		if got != (model.Stockpile{}) {
			return fmt.Sprintf("Update = %+v, ожидается нулевая структура", got), err
		}
		return "", err
	})
	run("Delete", func() (string, error) {
		return "", svc.Delete(spID)
	})
	close(start)
	wg.Wait()
	close(results)

	if _, err := lockConn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("снять блокировку: %v", err)
	}
	released = true

	for res := range results {
		if res.detail != "" {
			t.Errorf("%s: %s", res.name, res.detail)
		}
		if !errors.Is(res.err, ErrConflict) {
			t.Errorf("%s: err = %v, ожидается ErrConflict", res.name, res.err)
		}
	}

	var count int
	if err := admin.QueryRow("SELECT COUNT(*) FROM stockpiles").Scan(&count); err != nil {
		t.Fatalf("посчитать склады: %v", err)
	}
	if count != 1 {
		t.Fatalf("count = %d, ожидается 1", count)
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
	if updated.ID != spID || updated.Name != "после блокировки" {
		t.Fatalf("Update = %+v, ожидается id=%d и name=%q", updated, spID, "после блокировки")
	}

	if err := svc.Delete(spID); err != nil {
		t.Fatalf("Delete после снятия блокировки: %v", err)
	}
	if _, err := svc.GetByID(spID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetByID после Delete: err = %v, ожидается ErrNotFound", err)
	}
}
