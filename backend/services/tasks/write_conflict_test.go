package tasks

import (
	"context"
	"errors"
	"sync"
	"testing"

	model "backend/model/tasks"
)

func TestWriteBusyExhaustionReturnsConflict(t *testing.T) {
	path, admin := openConcurrentTasksDB(t, 10, false)
	res, err := admin.Exec(
		"INSERT INTO tasks (name, icon_item_name, is_checkbox) VALUES ('задача', 'minecraft:stick', 1)",
	)
	if err != nil {
		t.Fatalf("засеять задачу: %v", err)
	}
	taskID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id задачи: %v", err)
	}

	svc := newConcurrentTasksService(openConcurrentTasksHandle(t, path, 10, false))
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

	type result struct {
		name string
		err  error
	}
	results := make(chan result, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		results <- result{name: "Delete", err: svc.Delete(taskID)}
	}()
	go func() {
		defer wg.Done()
		<-start
		_, err := svc.Update(taskID, model.UpdateTaskInput{Name: ptr("новое имя")})
		results <- result{name: "Update", err: err}
	}()
	close(start)
	wg.Wait()
	close(results)

	for res := range results {
		if !errors.Is(res.err, ErrConflict) {
			t.Errorf("%s при удерживаемой блокировке: err = %v, ожидается ErrConflict", res.name, res.err)
		}
	}

	var deleted int
	var name string
	if err := lockConn.QueryRowContext(
		context.Background(),
		"SELECT deleted, name FROM tasks WHERE id = ?",
		taskID,
	).Scan(&deleted, &name); err != nil {
		t.Fatalf("прочитать задачу до снятия блокировки: %v", err)
	}
	if deleted != 0 || name != "задача" {
		t.Fatalf("после ErrConflict deleted=%d name=%q, ожидается 0 и исходное имя", deleted, name)
	}

	if _, err := lockConn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("снять блокировку: %v", err)
	}
	released = true

	updated, err := svc.Update(taskID, model.UpdateTaskInput{Name: ptr("новое имя")})
	if err != nil {
		t.Fatalf("Update после снятия блокировки: %v", err)
	}
	if updated.Name != "новое имя" {
		t.Fatalf("name после Update = %q, ожидается новое имя", updated.Name)
	}
	if err := svc.Delete(taskID); err != nil {
		t.Fatalf("Delete после снятия блокировки: %v", err)
	}
	if err := admin.QueryRow("SELECT deleted FROM tasks WHERE id = ?", taskID).Scan(&deleted); err != nil {
		t.Fatalf("прочитать deleted после успешного Delete: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("deleted = %d, ожидается 1", deleted)
	}
}
