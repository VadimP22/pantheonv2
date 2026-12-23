package tasks

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	tasksrepo "backend/repository/tasks"
)

func TestMapReadErrorConflict(t *testing.T) {
	mapped := mapReadError(fmt.Errorf("wrap: %w", tasksrepo.ErrConflict))
	if !errors.Is(mapped, ErrConflict) {
		t.Fatalf("mapReadError(repo.ErrConflict) = %v, ожидается ErrConflict", mapped)
	}
	other := errors.New("boom")
	if got := mapReadError(other); got != other {
		t.Fatalf("обычная ошибка изменена: %v", got)
	}
	if mapReadError(nil) != nil {
		t.Fatal("mapReadError(nil) должен возвращать nil")
	}
}

func TestTaskReadMethodsMapBusyExhaustionToConflict(t *testing.T) {
	path, _ := openConcurrentTasksDB(t)
	svcDB := openConcurrentTasksHandle(t, path)
	svcDB.SetMaxOpenConns(16)
	svc := newConcurrentTasksService(svcDB)
	lockDB := openConcurrentTasksHandle(t, path)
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

	calls := []struct {
		name string
		call func() error
	}{
		{"ListPaged", func() error { _, err := svc.ListPaged(10, 0); return err }},
		{"Count", func() error { _, err := svc.Count(); return err }},
		{"Search", func() error { _, err := svc.Search("x"); return err }},
		{"ListPagedByUser", func() error { _, err := svc.ListPagedByUser(10, 0, 1); return err }},
		{"CountByUser", func() error { _, err := svc.CountByUser(1); return err }},
		{"ListPagedByProject", func() error { _, err := svc.ListPagedByProject(1, 10, 0); return err }},
		{"ListPagedByProjectAndUser", func() error { _, err := svc.ListPagedByProjectAndUser(1, 1, 10, 0); return err }},
		{"CountByProject", func() error { _, err := svc.CountByProject(1); return err }},
		{"CountByProjectAndUser", func() error { _, err := svc.CountByProjectAndUser(1, 1); return err }},
	}

	type result struct {
		name string
		err  error
	}
	results := make(chan result, len(calls))
	start := make(chan struct{})
	var wg sync.WaitGroup
	for _, tc := range calls {
		wg.Add(1)
		go func(tc struct {
			name string
			call func() error
		}) {
			defer wg.Done()
			<-start
			results <- result{name: tc.name, err: tc.call()}
		}(tc)
	}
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
	if _, err := svc.Count(); err != nil {
		t.Fatalf("Count после снятия блокировки: %v", err)
	}
}
