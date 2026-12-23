package tasks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	model "backend/model/tasks"
)

const (
	colID              = "id"
	colName            = "name"
	colDescription     = "description"
	colIconItemName    = "icon_item_name"
	colIsCheckbox      = "is_checkbox"
	colDone            = "done"
	colItemID          = "item_id"
	colItemCount       = "item_count"
	colTargetItemCount = "target_item_count"
	colStockpileID     = "stockpile_id"
	colStockpileName   = "stockpile_name"
	colDeleted         = "deleted"
	colProjectID       = "project_id"

	colParticipantsTable  = "task_participants"
	colParticipantsTaskID = "task_id"
	colParticipantsUserID = "user_id"
)

var (
	ErrNotFound     = errors.New("tasks: not found")
	ErrInvalidInput = errors.New("tasks: invalid input")
)

var listColumns = []string{
	colID,
	colName,
	colDescription,
	colIconItemName,
	colIsCheckbox,
	colDone,
	colItemID,
	colItemCount,
	colTargetItemCount,
	colStockpileID,
	colDeleted,
	colProjectID,
}

const mineFilter = "EXISTS (SELECT 1 FROM " + colParticipantsTable + " tp" +
	" WHERE tp." + colParticipantsTaskID + " = tasks." + colID +
	" AND tp." + colParticipantsUserID + " = ?)"

const projectFilter = "EXISTS (SELECT 1 FROM project_tasks pt" +
	" WHERE pt.task_id = tasks." + colID +
	" AND pt.project_id = ?)"

type TasksRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *TasksRepository {
	return &TasksRepository{db: db}
}

func insertTask(conn *sql.Conn, name, description, iconItemName string, isCheckbox, done bool, itemID string, itemCount, targetItemCount int64, stockpileID *int64) (int64, error) {
	const query = `INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, stockpile_id, deleted)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0) RETURNING id`

	var id int64
	if err := conn.QueryRowContext(context.Background(), query, name, description, iconItemName, isCheckbox, done, itemID, itemCount, targetItemCount, stockpileID).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert task: %w", err)
	}
	return id, nil
}

func (r *TasksRepository) Create(name, description, iconItemName string, isCheckbox bool, done bool, itemID string, itemCount, targetItemCount int64, stockpileID *int64) (int64, error) {
	var id int64
	err := withTx(r.db, func(conn *sql.Conn) error {
		var err error
		id, err = insertTask(conn, name, description, iconItemName, isCheckbox, done, itemID, itemCount, targetItemCount, stockpileID)
		return err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *TasksRepository) CreateAtomic(name, description, iconItemName string, isCheckbox bool, done bool, itemID string, itemCount, targetItemCount int64, stockpileID, projectID *int64) (int64, error) {
	writeStockpileID := stockpileID
	if isCheckbox {
		if writeStockpileID != nil && *writeStockpileID <= 0 {
			writeStockpileID = nil
		}
	} else if writeStockpileID == nil || *writeStockpileID < 1 {
		return 0, fmt.Errorf("%w: stockpile_id is required for resource tasks", ErrInvalidInput)
	}

	var id int64
	err := withTx(r.db, func(conn *sql.Conn) error {
		if projectID != nil && *projectID != 0 {
			if err := ensureRowExists(conn, "projects", *projectID, "project"); err != nil {
				return err
			}
		}
		if writeStockpileID != nil && *writeStockpileID > 0 {
			if err := ensureRowExists(conn, "stockpiles", *writeStockpileID, "stockpile"); err != nil {
				return err
			}
		}

		var err error
		id, err = insertTask(conn, name, description, iconItemName, isCheckbox, done, itemID, itemCount, targetItemCount, writeStockpileID)
		if err != nil {
			return err
		}

		if projectID != nil && *projectID != 0 {
			if _, err := conn.ExecContext(context.Background(), "INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)", *projectID, id); err != nil {
				return fmt.Errorf("link task %d to project %d: %w", id, *projectID, err)
			}
			now := time.Now().UTC().Format(time.RFC3339)
			res, err := conn.ExecContext(context.Background(), "UPDATE projects SET updated_at = ? WHERE id = ?", now, *projectID)
			if err != nil {
				return fmt.Errorf("touch project %d: %w", *projectID, err)
			}
			n, err := res.RowsAffected()
			if err != nil {
				return fmt.Errorf("touch project %d rows affected: %w", *projectID, err)
			}
			if n == 0 {
				return fmt.Errorf("%w: unknown project %d", ErrInvalidInput, *projectID)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

func ensureRowExists(conn *sql.Conn, table string, id int64, kind string) error {
	query := "SELECT 1 FROM " + table + " WHERE id = ?"
	var one int
	err := conn.QueryRowContext(context.Background(), query, id).Scan(&one)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("%w: unknown %s %d", ErrInvalidInput, kind, id)
	default:
		return fmt.Errorf("check %s %d: %w", kind, id, err)
	}
}

func (r *TasksRepository) GetByID(id int64) (*model.Task, error) {
	query := buildSelect("WHERE " + colDeleted + " = 0 AND " + colID + " = ?")

	var out model.Task
	err := withConn(r.db, func(conn *sql.Conn) error {
		t, err := scanTask(conn.QueryRowContext(context.Background(), query, id))
		if err != nil {
			return fmt.Errorf("get task by id %d: %w", id, err)
		}
		out = t
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *TasksRepository) List() ([]model.Task, error) {
	query := buildSelect("WHERE " + colDeleted + " = 0 ORDER BY " + colID)

	var out []model.Task
	err := withConn(r.db, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(context.Background(), query)
		if err != nil {
			return fmt.Errorf("list tasks: %w", err)
		}
		defer rows.Close()

		items := make([]model.Task, 0)
		for rows.Next() {
			t, err := scanTask(rows)
			if err != nil {
				return err
			}
			items = append(items, t)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate tasks: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *TasksRepository) Count() (int64, error) {
	const query = `SELECT COUNT(*) FROM tasks WHERE ` + colDeleted + ` = 0`

	var n int64
	err := withConn(r.db, func(conn *sql.Conn) error {
		return conn.QueryRowContext(context.Background(), query).Scan(&n)
	})
	if err != nil {
		return 0, fmt.Errorf("count tasks: %w", err)
	}
	return n, nil
}

func (r *TasksRepository) ListPagedByUser(limit, offset int, userID int64) ([]model.Task, error) {
	query := buildSelect("WHERE " + colDeleted + " = 0 AND " + mineFilter +
		" ORDER BY " + colID + " LIMIT ? OFFSET ?")

	var out []model.Task
	err := withConn(r.db, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(context.Background(), query, userID, limit, offset)
		if err != nil {
			return fmt.Errorf("list tasks page by user %d: %w", userID, err)
		}
		defer rows.Close()

		items := make([]model.Task, 0)
		for rows.Next() {
			t, err := scanTask(rows)
			if err != nil {
				return err
			}
			items = append(items, t)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate tasks: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *TasksRepository) CountByUser(userID int64) (int64, error) {
	const query = `SELECT COUNT(*) FROM tasks WHERE ` + colDeleted + ` = 0 AND ` + mineFilter

	var n int64
	err := withConn(r.db, func(conn *sql.Conn) error {
		return conn.QueryRowContext(context.Background(), query, userID).Scan(&n)
	})
	if err != nil {
		return 0, fmt.Errorf("count tasks by user %d: %w", userID, err)
	}
	return n, nil
}

func (r *TasksRepository) listQuery(query string, args ...any) ([]model.Task, error) {
	var out []model.Task
	err := withConn(r.db, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(context.Background(), query, args...)
		if err != nil {
			return fmt.Errorf("list tasks: %w", err)
		}
		defer rows.Close()

		items := make([]model.Task, 0)
		for rows.Next() {
			t, err := scanTask(rows)
			if err != nil {
				return err
			}
			items = append(items, t)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate tasks: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *TasksRepository) ListPagedByProject(projectID int64, limit, offset int) ([]model.Task, error) {
	query := buildSelect("WHERE " + colDeleted + " = 0 AND " + projectFilter +
		" ORDER BY " + colID + " LIMIT ? OFFSET ?")
	return r.listQuery(query, projectID, limit, offset)
}

func (r *TasksRepository) ListPagedByProjectAndUser(projectID, userID int64, limit, offset int) ([]model.Task, error) {
	query := buildSelect("WHERE " + colDeleted + " = 0 AND " + projectFilter +
		" AND " + mineFilter + " ORDER BY " + colID + " LIMIT ? OFFSET ?")
	return r.listQuery(query, projectID, userID, limit, offset)
}

func (r *TasksRepository) CountByProject(projectID int64) (int64, error) {
	const query = `SELECT COUNT(*) FROM tasks WHERE ` + colDeleted + ` = 0 AND ` + projectFilter

	var n int64
	err := withConn(r.db, func(conn *sql.Conn) error {
		return conn.QueryRowContext(context.Background(), query, projectID).Scan(&n)
	})
	if err != nil {
		return 0, fmt.Errorf("count tasks by project %d: %w", projectID, err)
	}
	return n, nil
}

func (r *TasksRepository) CountByProjectAndUser(projectID, userID int64) (int64, error) {
	const query = `SELECT COUNT(*) FROM tasks WHERE ` + colDeleted + ` = 0 AND ` +
		projectFilter + ` AND ` + mineFilter

	var n int64
	err := withConn(r.db, func(conn *sql.Conn) error {
		return conn.QueryRowContext(context.Background(), query, projectID, userID).Scan(&n)
	})
	if err != nil {
		return 0, fmt.Errorf("count tasks by project %d and user %d: %w", projectID, userID, err)
	}
	return n, nil
}

func (r *TasksRepository) Search(query string) ([]model.Task, error) {
	needle := strings.ToLower(query)
	var out []model.Task
	err := withConn(r.db, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(context.Background(), buildSelect("WHERE "+colDeleted+" = 0 ORDER BY "+colID))
		if err != nil {
			return fmt.Errorf("search tasks: %w", err)
		}
		defer rows.Close()

		items := make([]model.Task, 0)
		for rows.Next() {
			t, err := scanTask(rows)
			if err != nil {
				return fmt.Errorf("search tasks: %w", err)
			}
			if strings.Contains(strings.ToLower(t.Name), needle) ||
				strings.Contains(strings.ToLower(t.Description), needle) {
				items = append(items, t)
			}
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate tasks for search: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *TasksRepository) Delete(id int64) (bool, error) {
	var deleted bool
	err := withTx(r.db, func(conn *sql.Conn) error {
		deleted = false
		res, err := conn.ExecContext(context.Background(), "UPDATE tasks SET "+colDeleted+" = 1 WHERE "+colID+" = ? AND "+colDeleted+" = 0", id)
		if err != nil {
			return fmt.Errorf("tasks: delete %d: %w", id, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("tasks: delete %d rows affected: %w", id, err)
		}
		if n == 0 {
			return nil
		}

		now := time.Now().UTC().Format(time.RFC3339)
		if _, err := conn.ExecContext(context.Background(),
			"UPDATE projects SET updated_at = ? WHERE id IN (SELECT project_id FROM project_tasks WHERE task_id = ?)",
			now, id,
		); err != nil {
			return fmt.Errorf("tasks: delete %d touch projects: %w", id, err)
		}
		if _, err := conn.ExecContext(context.Background(), "DELETE FROM project_tasks WHERE task_id = ?", id); err != nil {
			return fmt.Errorf("tasks: delete %d project links: %w", id, err)
		}
		if _, err := conn.ExecContext(context.Background(), "DELETE FROM "+colParticipantsTable+" WHERE "+colParticipantsTaskID+" = ?", id); err != nil {
			return fmt.Errorf("tasks: delete %d participants: %w", id, err)
		}
		deleted = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return deleted, nil
}

func (r *TasksRepository) AddItemCount(id int64, delta int64) (bool, error) {
	var ok bool
	err := withTx(r.db, func(conn *sql.Conn) error {
		res, err := conn.ExecContext(context.Background(), "UPDATE tasks SET "+colItemCount+" = "+colItemCount+" + ? WHERE "+colID+" = ? AND "+colDeleted+" = 0", delta, id)
		if err != nil {
			return fmt.Errorf("tasks: add item count: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("tasks: add item count rows affected: %w", err)
		}
		ok = n > 0
		return nil
	})
	if err != nil {
		return false, err
	}
	return ok, nil
}

var ErrNoUpdateFields = errors.New("tasks: no fields to update")

func updateSetsWithStockpile(in model.UpdateTaskInput, stockpileValue any) ([]string, []any) {
	sets := make([]string, 0, 9)
	args := make([]any, 0, 10)

	if in.Name != nil {
		sets = append(sets, colName+" = ?")
		args = append(args, *in.Name)
	}
	if in.Description != nil {
		sets = append(sets, colDescription+" = ?")
		args = append(args, *in.Description)
	}
	if in.IconItemName != nil {
		sets = append(sets, colIconItemName+" = ?")
		args = append(args, *in.IconItemName)
	}
	if in.IsCheckbox != nil {
		sets = append(sets, colIsCheckbox+" = ?")
		args = append(args, *in.IsCheckbox)
	}
	if in.Done != nil {
		sets = append(sets, colDone+" = ?")
		args = append(args, *in.Done)
	}
	if in.ItemID != nil {
		sets = append(sets, colItemID+" = ?")
		args = append(args, *in.ItemID)
	}
	if in.ItemCount != nil {
		sets = append(sets, colItemCount+" = ?")
		args = append(args, *in.ItemCount)
	}
	if in.TargetItemCount != nil {
		sets = append(sets, colTargetItemCount+" = ?")
		args = append(args, *in.TargetItemCount)
	}
	if in.StockpileID != nil {
		sets = append(sets, colStockpileID+" = ?")
		args = append(args, stockpileValue)
	}
	return sets, args
}

func updateSets(in model.UpdateTaskInput) ([]string, []any) {
	var stockpileValue any
	if in.StockpileID != nil {
		stockpileValue = *in.StockpileID
	}
	return updateSetsWithStockpile(in, stockpileValue)
}

func (r *TasksRepository) Update(id int64, in model.UpdateTaskInput) (bool, error) {
	sets, args := updateSets(in)
	if len(sets) == 0 {
		return false, ErrNoUpdateFields
	}

	query := "UPDATE tasks SET " + strings.Join(sets, ", ") + " WHERE id = ? AND " + colDeleted + " = 0"
	args = append(args, id)

	var updated bool
	err := withTx(r.db, func(conn *sql.Conn) error {
		res, err := conn.ExecContext(context.Background(), query, args...)
		if err != nil {
			return fmt.Errorf("update task %d: %w", id, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("update task %d rows affected: %w", id, err)
		}
		updated = n > 0
		return nil
	})
	if err != nil {
		return false, err
	}
	return updated, nil
}

func touchProject(conn *sql.Conn, id int64) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := conn.ExecContext(context.Background(), "UPDATE projects SET updated_at = ? WHERE id = ?", now, id); err != nil {
		return fmt.Errorf("touch project %d: %w", id, err)
	}
	return nil
}

func (r *TasksRepository) UpdateAtomic(id int64, in model.UpdateTaskInput) (model.Task, error) {
	var out model.Task
	err := withTx(r.db, func(conn *sql.Conn) error {
		current, err := scanTask(conn.QueryRowContext(context.Background(), buildSelect("WHERE "+colDeleted+" = 0 AND "+colID+" = ?"), id))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: task %d", ErrNotFound, id)
			}
			return fmt.Errorf("get task %d: %w", id, err)
		}

		wasCheckbox := current.IsCheckbox
		finalIsCheckbox := current.IsCheckbox
		if in.IsCheckbox != nil {
			finalIsCheckbox = *in.IsCheckbox
		}
		finalItemID := current.ItemID
		if in.ItemID != nil {
			finalItemID = *in.ItemID
		}
		finalIconItemName := current.IconItemName
		if in.IconItemName != nil {
			finalIconItemName = *in.IconItemName
		}
		finalStockpileID := current.StockpileID
		if in.StockpileID != nil {
			v := *in.StockpileID
			if finalIsCheckbox && v <= 0 {
				finalStockpileID = nil
			} else {
				finalStockpileID = &v
			}
		}

		if finalIsCheckbox {
			if strings.TrimSpace(finalIconItemName) == "" {
				return fmt.Errorf("%w: icon_item_name is required for checkbox tasks", ErrInvalidInput)
			}
		} else {
			if strings.TrimSpace(finalItemID) == "" {
				return fmt.Errorf("%w: item_id is required for resource tasks", ErrInvalidInput)
			}
			if finalStockpileID == nil || *finalStockpileID < 1 {
				return fmt.Errorf("%w: stockpile_id is required for resource tasks", ErrInvalidInput)
			}
		}
		transitionedToResource := wasCheckbox && !finalIsCheckbox
		needsStockpileCheck := finalStockpileID != nil && *finalStockpileID > 0 &&
			(in.StockpileID != nil || transitionedToResource)
		if needsStockpileCheck {
			if err := ensureRowExists(conn, "stockpiles", *finalStockpileID, "stockpile"); err != nil {
				return err
			}
		}

		var stockpileWriteValue any
		if in.StockpileID != nil {
			v := *in.StockpileID
			if finalIsCheckbox && v <= 0 {
				stockpileWriteValue = nil
			} else {
				stockpileWriteValue = v
			}
		}
		sets, args := updateSetsWithStockpile(in, stockpileWriteValue)
		if len(sets) == 0 && in.ProjectID == nil {
			return fmt.Errorf("%w: no fields to update", ErrInvalidInput)
		}
		if len(sets) > 0 {
			query := "UPDATE tasks SET " + strings.Join(sets, ", ") + " WHERE id = ? AND " + colDeleted + " = 0"
			args = append(args, id)
			res, err := conn.ExecContext(context.Background(), query, args...)
			if err != nil {
				return fmt.Errorf("update task %d: %w", id, err)
			}
			n, err := res.RowsAffected()
			if err != nil {
				return fmt.Errorf("update task %d rows affected: %w", id, err)
			}
			if n == 0 {
				return fmt.Errorf("%w: task %d", ErrNotFound, id)
			}
		}
		if in.ProjectID != nil {
			target := *in.ProjectID
			if target < 0 {
				return fmt.Errorf("%w: project_id must be non-negative", ErrInvalidInput)
			}
			if target == 0 {
				if current.ProjectID != nil {
					if _, err := conn.ExecContext(context.Background(), "DELETE FROM project_tasks WHERE task_id = ?", id); err != nil {
						return fmt.Errorf("detach task %d from project: %w", id, err)
					}
					if err := touchProject(conn, *current.ProjectID); err != nil {
						return err
					}
				}
			} else {
				if err := ensureRowExists(conn, "projects", target, "project"); err != nil {
					return err
				}
				if current.ProjectID == nil || *current.ProjectID != target {
					if _, err := conn.ExecContext(context.Background(), "DELETE FROM project_tasks WHERE task_id = ?", id); err != nil {
						return fmt.Errorf("unlink task %d from project: %w", id, err)
					}
					if _, err := conn.ExecContext(context.Background(), "INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)", target, id); err != nil {
						return fmt.Errorf("link task %d to project %d: %w", id, target, err)
					}
					if current.ProjectID != nil {
						if err := touchProject(conn, *current.ProjectID); err != nil {
							return err
						}
					}
				}
				if err := touchProject(conn, target); err != nil {
					return err
				}
			}
		}
		updated, err := scanTask(conn.QueryRowContext(context.Background(), buildSelect("WHERE "+colDeleted+" = 0 AND "+colID+" = ?"), id))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: task %d", ErrNotFound, id)
			}
			return fmt.Errorf("get updated task %d: %w", id, err)
		}
		out = updated
		return nil
	})
	if err != nil {
		return model.Task{}, err
	}
	return out, nil
}

func (r *TasksRepository) Deposit(id int64, count int64) (model.Task, error) {
	if count < 1 {
		return model.Task{}, fmt.Errorf("%w: count must be positive", ErrInvalidInput)
	}
	var out model.Task
	err := withTx(r.db, func(conn *sql.Conn) error {
		var isCheckbox int
		var itemID string
		var stockpileID sql.NullInt64
		err := conn.QueryRowContext(context.Background(),
			"SELECT is_checkbox, item_id, stockpile_id FROM tasks WHERE id = ? AND deleted = 0",
			id,
		).Scan(&isCheckbox, &itemID, &stockpileID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: deposit %d", ErrNotFound, id)
			}
			return fmt.Errorf("tasks: deposit get %d: %w", id, err)
		}
		if isCheckbox != 0 {
			return fmt.Errorf("%w: deposit %d is checkbox", ErrInvalidInput, id)
		}
		if !stockpileID.Valid || stockpileID.Int64 < 1 {
			return fmt.Errorf("%w: deposit %d has no stockpile", ErrInvalidInput, id)
		}
		trimmed := strings.TrimSpace(itemID)
		if trimmed == "" {
			return fmt.Errorf("%w: deposit %d has empty item_id", ErrInvalidInput, id)
		}

		var one int
		err = conn.QueryRowContext(context.Background(), "SELECT 1 FROM stockpiles WHERE id = ?", stockpileID.Int64).Scan(&one)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: stockpile %d", ErrNotFound, stockpileID.Int64)
			}
			return fmt.Errorf("check stockpile %d: %w", stockpileID.Int64, err)
		}

		var exists bool
		if err := conn.QueryRowContext(context.Background(), "SELECT EXISTS (SELECT 1 FROM item_localizations WHERE item_id = ?)", trimmed).Scan(&exists); err != nil {
			return fmt.Errorf("check item %q: %w", trimmed, err)
		}
		if !exists {
			return fmt.Errorf("%w: unknown item %q", ErrInvalidInput, trimmed)
		}

		if _, err := conn.ExecContext(context.Background(),
			`INSERT INTO stockpile_resources (stockpile_id, item_id, item_count)
			 VALUES (?, ?, ?)
			 ON CONFLICT(stockpile_id, item_id) DO UPDATE
			 SET item_count = stockpile_resources.item_count + excluded.item_count`,
			stockpileID.Int64, trimmed, count,
		); err != nil {
			return fmt.Errorf("tasks: deposit resource %d: %w", id, err)
		}

		now := time.Now().UTC().Format(time.RFC3339)
		res, err := conn.ExecContext(context.Background(), "UPDATE stockpiles SET updated_at = ? WHERE id = ?", now, stockpileID.Int64)
		if err != nil {
			return fmt.Errorf("tasks: deposit touch stockpile %d: %w", stockpileID.Int64, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("tasks: deposit touch stockpile %d rows affected: %w", stockpileID.Int64, err)
		}
		if n == 0 {
			return fmt.Errorf("%w: stockpile %d", ErrNotFound, stockpileID.Int64)
		}

		res, err = conn.ExecContext(context.Background(), "UPDATE tasks SET "+colItemCount+" = "+colItemCount+" + ? WHERE "+colID+" = ? AND "+colDeleted+" = 0", count, id)
		if err != nil {
			return fmt.Errorf("tasks: deposit add count %d: %w", id, err)
		}
		n, err = res.RowsAffected()
		if err != nil {
			return fmt.Errorf("tasks: deposit add count %d rows affected: %w", id, err)
		}
		if n == 0 {
			return fmt.Errorf("%w: task %d", ErrNotFound, id)
		}

		updated, err := scanTask(conn.QueryRowContext(context.Background(), buildSelect("WHERE "+colDeleted+" = 0 AND "+colID+" = ?"), id))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: task %d", ErrNotFound, id)
			}
			return fmt.Errorf("tasks: deposit snapshot %d: %w", id, err)
		}
		out = updated
		return nil
	})
	if err != nil {
		return model.Task{}, err
	}
	return out, nil
}

func (r *TasksRepository) ListPaged(limit, offset int) ([]model.Task, error) {
	query := buildSelect("WHERE " + colDeleted + " = 0 ORDER BY " + colID + " LIMIT ? OFFSET ?")

	var out []model.Task
	err := withConn(r.db, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(context.Background(), query, limit, offset)
		if err != nil {
			return fmt.Errorf("list tasks page: %w", err)
		}
		defer rows.Close()

		items := make([]model.Task, 0)
		for rows.Next() {
			t, err := scanTask(rows)
			if err != nil {
				return err
			}
			items = append(items, t)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate tasks: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func buildSelect(tail string) string {
	base := "SELECT " + join(listColumns[:len(listColumns)-1]) +
		", (SELECT pt." + colProjectID + " FROM project_tasks pt" +
		" WHERE pt.task_id = tasks." + colID +
		" ORDER BY pt.project_id LIMIT 1) AS " + colProjectID +
		", (SELECT s.name FROM stockpiles s" +
		" WHERE s.id = tasks." + colStockpileID + ") AS " + colStockpileName +
		" FROM tasks"
	if tail == "" {
		return base
	}
	return base + " " + tail
}

func join(cols []string) string {
	s := ""
	for i, c := range cols {
		if i > 0 {
			s += ", "
		}
		s += c
	}
	return s
}

func scanTask(scanner interface{ Scan(dest ...any) error }) (model.Task, error) {
	var (
		t             model.Task
		stockID       sql.NullInt64
		projectID     sql.NullInt64
		stockpileName sql.NullString
	)
	if err := scanner.Scan(
		&t.ID, &t.Name, &t.Description, &t.IconItemName, &t.IsCheckbox, &t.Done,
		&t.ItemID, &t.ItemCount, &t.TargetItemCount, &stockID, &t.Deleted, &projectID,
		&stockpileName,
	); err != nil {
		return model.Task{}, fmt.Errorf("scan task: %w", err)
	}
	if stockID.Valid {
		v := stockID.Int64
		t.StockpileID = &v
	}
	if projectID.Valid {
		v := projectID.Int64
		t.ProjectID = &v
	}
	if stockpileName.Valid {
		t.StockpileName = stockpileName.String
	}
	return t, nil
}
