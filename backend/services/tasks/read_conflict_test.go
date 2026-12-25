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
	path, _ := openConcurrentTasksDB(t, 10, false)
	svcDB := openConcurrentTasksHandle(t, path, 10, false)
	svcDB.SetMaxOpenConns(16)
	svc := newConcurrentTasksService(svcDB)
	lockDB := openConcurrentTasksHandle(t, path, 10, false)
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

	projectID := int64(1)
	calls := []struct {
		name string
		call func() error
	}{
		{"ListPage", func() error { _, err := svc.ListPage(10, 0, 1, false, nil, nil); return err }},
		{"ListPage mine", func() error { _, err := svc.ListPage(10, 0, 1, true, nil, nil); return err }},
		{"ListPage project", func() error { _, err := svc.ListPage(10, 0, 1, false, &projectID, nil); return err }},
		{"Search", func() error { _, err := svc.Search("x"); return err }},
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
	if _, err := svc.ListPage(10, 0, 1, false, nil, nil); err != nil {
		t.Fatalf("ListPage после снятия блокировки: %v", err)
	}
}
