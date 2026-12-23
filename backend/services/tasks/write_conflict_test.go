package tasks

import (
	"context"
	"errors"
	"testing"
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

	if err := svc.Delete(taskID); !errors.Is(err, ErrConflict) {
		t.Fatalf("Delete при удерживаемой блокировке: err = %v, ожидается ErrConflict", err)
	}
	if _, err := lockConn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("снять блокировку: %v", err)
	}
	released = true

	var deleted int
	if err := admin.QueryRow("SELECT deleted FROM tasks WHERE id = ?", taskID).Scan(&deleted); err != nil {
		t.Fatalf("прочитать deleted: %v", err)
	}
	if deleted != 0 {
		t.Fatalf("deleted = %d, ожидается 0 после ErrConflict", deleted)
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
