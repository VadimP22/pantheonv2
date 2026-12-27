package tasks

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"time"

	model "backend/model/tasks"
	"modernc.org/sqlite"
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

	unicodeLowerFunc = "pantheonv2_tasks_lower"
)

var (
	ErrNotFound     = errors.New("tasks: not found")
	ErrInvalidInput = errors.New("tasks: invalid input")
)

func init() {
	sqlite.MustRegisterDeterministicScalarFunction(
		unicodeLowerFunc,
		1,
		func(ctx *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			if len(args) == 0 || args[0] == nil {
				return nil, nil
			}
			switch v := args[0].(type) {
			case string:
				return strings.ToLower(v), nil
			case []byte:
				return strings.ToLower(string(v)), nil
			default:
				return nil, fmt.Errorf("%s: unsupported argument type %T", unicodeLowerFunc, args[0])
			}
		},
	)
}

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
	" AND tp." + colParticipantsUserID + " = ? AND tp.deleted = 0)"

const projectFilter = "EXISTS (SELECT 1 FROM project_tasks pt" +
	" WHERE pt.task_id = tasks." + colID +
	" AND pt.project_id = ? AND pt.deleted = 0)"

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

func normalizeUpdateInput(in model.UpdateTaskInput) model.UpdateTaskInput {
	out := in
	if in.ItemID != nil {
		v := strings.TrimSpace(*in.ItemID)
		out.ItemID = &v
	}
	if in.IconItemName != nil {
		v := strings.TrimSpace(*in.IconItemName)
		out.IconItemName = &v
	}
	return out
}

func validateCount(name string, value int64) error {
	if value < 0 || value > model.MaxItemCount {
		return fmt.Errorf("%w: %s out of range", ErrInvalidInput, name)
	}
	return nil
}

func validateDepositCount(count int64) error {
	if count < 1 || count > model.MaxItemCount {
		return fmt.Errorf("%w: deposit count out of range", ErrInvalidInput)
	}
	return nil
}

func parseDepositUserID(userIDs []int64) (int64, error) {
	if len(userIDs) == 0 {
		return 0, nil
	}
	if len(userIDs) > 1 {
		return 0, fmt.Errorf("%w: too many user ids", ErrInvalidInput)
	}
	if userIDs[0] < 1 {
		return 0, fmt.Errorf("%w: invalid user", ErrInvalidInput)
	}
	return userIDs[0], nil
}

const queryAddParticipant = `INSERT INTO ` + colParticipantsTable + ` (` + colParticipantsTaskID + `, ` + colParticipantsUserID + `)
	VALUES (?, ?)
	ON CONFLICT (` + colParticipantsTaskID + `, ` + colParticipantsUserID + `) WHERE ` + colDeleted + ` = 0 DO NOTHING`

func hasUpdateFields(in model.UpdateTaskInput) bool {
	return in.Name != nil ||
		in.Description != nil ||
		in.IconItemName != nil ||
		in.IsCheckbox != nil ||
		in.Done != nil ||
		in.ItemID != nil ||
		in.ItemCount != nil ||
		in.TargetItemCount != nil ||
		in.StockpileID != nil ||
		in.ProjectID != nil
}

func touchProject(conn *sql.Conn, id int64) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := conn.ExecContext(context.Background(), "UPDATE projects SET updated_at = ? WHERE id = ? AND deleted = 0", now, id); err != nil {
		return fmt.Errorf("touch project %d: %w", id, err)
	}
	return nil
}

func storedCountValue(raw any, sqlType string) (int64, error) {
	value, ok := raw.(int64)
	if sqlType != "integer" || !ok || value < 0 || value > model.MaxItemCount {
		return 0, fmt.Errorf("%w: invalid stored item count", ErrConflict)
	}
	return value, nil
}

func (r *TasksRepository) CreateAtomic(name, description, iconItemName string, isCheckbox, done bool, itemID string, itemCount, targetItemCount int64, stockpileID, projectID *int64) (model.Task, error) {
	if err := validateCount("item_count", itemCount); err != nil {
		return model.Task{}, err
	}
	if err := validateCount("target_item_count", targetItemCount); err != nil {
		return model.Task{}, err
	}
	if projectID != nil && *projectID < 1 {
		return model.Task{}, fmt.Errorf("%w: project_id must be positive", ErrInvalidInput)
	}

	trimmedItemID := strings.TrimSpace(itemID)
	trimmedIcon := strings.TrimSpace(iconItemName)
	writeStockpileID := stockpileID
	finalIcon := trimmedIcon
	if isCheckbox {
		if trimmedIcon == "" {
			return model.Task{}, fmt.Errorf("%w: icon_item_name is required for checkbox tasks", ErrInvalidInput)
		}
		if writeStockpileID != nil && *writeStockpileID <= 0 {
			writeStockpileID = nil
		}
	} else {
		if trimmedItemID == "" {
			return model.Task{}, fmt.Errorf("%w: item_id is required for resource tasks", ErrInvalidInput)
		}
		if writeStockpileID == nil || *writeStockpileID < 1 {
			return model.Task{}, fmt.Errorf("%w: stockpile_id is required for resource tasks", ErrInvalidInput)
		}
		finalIcon = trimmedItemID
	}

	var out model.Task
	err := withTx(r.db, func(conn *sql.Conn) error {
		if projectID != nil {
			if err := ensureRowExists(conn, "projects", *projectID, "project"); err != nil {
				return err
			}
		}
		if writeStockpileID != nil && *writeStockpileID > 0 {
			if err := ensureRowExists(conn, "stockpiles", *writeStockpileID, "stockpile"); err != nil {
				return err
			}
		}

		id, err := insertTask(conn, name, description, finalIcon, isCheckbox, done, trimmedItemID, itemCount, targetItemCount, writeStockpileID)
		if err != nil {
			return err
		}

		if projectID != nil {
			if _, err := conn.ExecContext(context.Background(), "INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)", *projectID, id); err != nil {
				return fmt.Errorf("link task %d to project %d: %w", id, *projectID, err)
			}
			now := time.Now().UTC().Format(time.RFC3339)
			res, err := conn.ExecContext(context.Background(), "UPDATE projects SET updated_at = ? WHERE id = ? AND deleted = 0", now, *projectID)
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

		created, err := scanTask(conn.QueryRowContext(context.Background(), buildSelect("WHERE "+colDeleted+" = 0 AND "+colID+" = ?"), id))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: task %d", ErrNotFound, id)
			}
			return fmt.Errorf("get created task %d: %w", id, err)
		}
		out = created
		return nil
	})
	if err != nil {
		return model.Task{}, err
	}
	return out, nil
}

func ensureRowExists(conn *sql.Conn, table string, id int64, kind string) error {
	query := "SELECT 1 FROM " + table + " WHERE id = ? AND deleted = 0"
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
		items, err := queryTasks(conn, query)
		if err != nil {
			return fmt.Errorf("list tasks: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func queryTasks(conn *sql.Conn, query string, args ...any) ([]model.Task, error) {
	rows, err := conn.QueryContext(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *TasksRepository) ListPage(limit, offset int, userID int64, mine bool, projectID *int64, done *bool) (model.TaskPage, error) {
	var out model.TaskPage
	err := withReadTx(r.db, func(conn *sql.Conn) error {
		where := colDeleted + " = 0"
		filterArgs := make([]any, 0, 3)
		if projectID != nil {
			where += " AND " + projectFilter
			filterArgs = append(filterArgs, *projectID)
		}
		if mine {
			where += " AND " + mineFilter
			filterArgs = append(filterArgs, userID)
		}
		if done != nil {
			where += " AND " + colDone + " = ?"
			filterArgs = append(filterArgs, *done)
		}

		pageArgs := append(append([]any{}, filterArgs...), limit, offset)
		items, err := queryTasks(conn, buildSelect("WHERE "+where+" ORDER BY "+colID+" LIMIT ? OFFSET ?"), pageArgs...)
		if err != nil {
			return fmt.Errorf("list tasks page: %w", err)
		}

		var total int64
		if err := conn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM tasks WHERE "+where, filterArgs...).Scan(&total); err != nil {
			return fmt.Errorf("count tasks page: %w", err)
		}

		var totalAll int64
		if err := conn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM tasks WHERE "+colDeleted+" = 0").Scan(&totalAll); err != nil {
			return fmt.Errorf("count all tasks: %w", err)
		}

		var totalMine int64
		if err := conn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM tasks WHERE "+colDeleted+" = 0 AND "+mineFilter, userID).Scan(&totalMine); err != nil {
			return fmt.Errorf("count my tasks: %w", err)
		}

		out = model.TaskPage{
			Items:     items,
			Total:     total,
			TotalAll:  totalAll,
			TotalMine: totalMine,
		}
		return nil
	})
	if err != nil {
		return model.TaskPage{}, err
	}
	return out, nil
}

func (r *TasksRepository) Search(query string) ([]model.Task, error) {
	needle := strings.ToLower(query)
	querySQL := buildSelect(
		"WHERE " + colDeleted + " = 0 AND (" +
			"instr(" + unicodeLowerFunc + "(" + colName + "), ?) > 0 OR " +
			"instr(" + unicodeLowerFunc + "(" + colDescription + "), ?) > 0" +
			") ORDER BY " + colID,
	)

	var out []model.Task
	err := withConn(r.db, func(conn *sql.Conn) error {
		items, err := queryTasks(conn, querySQL, needle, needle)
		if err != nil {
			return fmt.Errorf("search tasks: %w", err)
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
			"UPDATE projects SET updated_at = ? WHERE deleted = 0 AND id IN (SELECT project_id FROM project_tasks WHERE task_id = ? AND deleted = 0)",
			now, id,
		); err != nil {
			return fmt.Errorf("tasks: delete %d touch projects: %w", id, err)
		}
		if _, err := conn.ExecContext(context.Background(), "UPDATE project_tasks SET deleted = 1 WHERE task_id = ? AND deleted = 0", id); err != nil {
			return fmt.Errorf("tasks: delete %d project links: %w", id, err)
		}
		if _, err := conn.ExecContext(context.Background(), "UPDATE "+colParticipantsTable+" SET deleted = 1 WHERE "+colParticipantsTaskID+" = ? AND deleted = 0", id); err != nil {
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

func buildUpdateSets(in model.UpdateTaskInput, finalStockpileID *int64, finalIcon string, writeIcon bool) ([]string, []any) {
	sets := make([]string, 0, 10)
	args := make([]any, 0, 10)

	if in.Name != nil {
		sets = append(sets, colName+" = ?")
		args = append(args, *in.Name)
	}
	if in.Description != nil {
		sets = append(sets, colDescription+" = ?")
		args = append(args, *in.Description)
	}
	if writeIcon {
		sets = append(sets, colIconItemName+" = ?")
		args = append(args, finalIcon)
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
		var stockpileValue any
		if finalStockpileID != nil {
			stockpileValue = *finalStockpileID
		}
		args = append(args, stockpileValue)
	}
	return sets, args
}

func (r *TasksRepository) UpdateAtomic(id int64, in model.UpdateTaskInput) (model.Task, error) {
	in = normalizeUpdateInput(in)
	if in.ItemCount != nil {
		if err := validateCount("item_count", *in.ItemCount); err != nil {
			return model.Task{}, err
		}
	}
	if in.TargetItemCount != nil {
		if err := validateCount("target_item_count", *in.TargetItemCount); err != nil {
			return model.Task{}, err
		}
	}

	var out model.Task
	err := withTx(r.db, func(conn *sql.Conn) error {
		current, err := scanTask(conn.QueryRowContext(context.Background(), buildSelect("WHERE "+colDeleted+" = 0 AND "+colID+" = ?"), id))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: task %d", ErrNotFound, id)
			}
			return fmt.Errorf("get task %d: %w", id, err)
		}
		if !hasUpdateFields(in) {
			return fmt.Errorf("%w: no fields to update", ErrInvalidInput)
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

		transitionedToResource := wasCheckbox && !finalIsCheckbox
		syncIcon := false
		if finalIsCheckbox {
			if strings.TrimSpace(finalIconItemName) == "" {
				return fmt.Errorf("%w: icon_item_name is required for checkbox tasks", ErrInvalidInput)
			}
		} else {
			syncTrigger := in.ItemID != nil || transitionedToResource
			if syncTrigger && (in.IconItemName == nil || strings.TrimSpace(finalIconItemName) == "") {
				finalIconItemName = strings.TrimSpace(finalItemID)
				syncIcon = true
			}
			if strings.TrimSpace(finalItemID) == "" {
				return fmt.Errorf("%w: item_id is required for resource tasks", ErrInvalidInput)
			}
			if finalStockpileID == nil || *finalStockpileID < 1 {
				return fmt.Errorf("%w: stockpile_id is required for resource tasks", ErrInvalidInput)
			}
			if strings.TrimSpace(finalIconItemName) == "" {
				return fmt.Errorf("%w: icon_item_name is required for resource tasks", ErrInvalidInput)
			}
		}

		needsStockpileCheck := finalStockpileID != nil && *finalStockpileID > 0 &&
			(in.StockpileID != nil || transitionedToResource)
		if needsStockpileCheck {
			if err := ensureRowExists(conn, "stockpiles", *finalStockpileID, "stockpile"); err != nil {
				return err
			}
		}

		writeIcon := in.IconItemName != nil || syncIcon
		sets, args := buildUpdateSets(in, finalStockpileID, finalIconItemName, writeIcon)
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
					if _, err := conn.ExecContext(context.Background(), "UPDATE project_tasks SET deleted = 1 WHERE task_id = ? AND deleted = 0", id); err != nil {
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
					if _, err := conn.ExecContext(context.Background(), "UPDATE project_tasks SET deleted = 1 WHERE task_id = ? AND deleted = 0", id); err != nil {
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
		} else if current.ProjectID != nil {
			if err := touchProject(conn, *current.ProjectID); err != nil {
				return err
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

func (r *TasksRepository) Deposit(id int64, count int64, userIDs ...int64) (model.Task, error) {
	if err := validateDepositCount(count); err != nil {
		return model.Task{}, err
	}
	userID, err := parseDepositUserID(userIDs)
	if err != nil {
		return model.Task{}, err
	}
	var out model.Task
	err = withTx(r.db, func(conn *sql.Conn) error {
		var isCheckbox int
		var itemID string
		var stockpileID sql.NullInt64
		var storedTaskCountRaw any
		var storedTaskCountType string
		var projectID sql.NullInt64
		err := conn.QueryRowContext(context.Background(),
			`SELECT t.is_checkbox, t.item_id, t.stockpile_id, t.item_count, typeof(t.item_count),
				(SELECT pt.project_id FROM project_tasks pt WHERE pt.task_id = t.id AND pt.deleted = 0 ORDER BY pt.project_id LIMIT 1)
			 FROM tasks t WHERE t.id = ? AND t.deleted = 0`,
			id,
		).Scan(&isCheckbox, &itemID, &stockpileID, &storedTaskCountRaw, &storedTaskCountType, &projectID)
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

		storedTaskCount, err := storedCountValue(storedTaskCountRaw, storedTaskCountType)
		if err != nil {
			return err
		}
		newTaskCount := storedTaskCount + count
		if newTaskCount > model.MaxItemCount {
			return fmt.Errorf("%w: task item_count overflow", ErrConflict)
		}

		var one int
		err = conn.QueryRowContext(context.Background(), "SELECT 1 FROM stockpiles WHERE id = ? AND deleted = 0", stockpileID.Int64).Scan(&one)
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

		var storedResourceCount int64
		var storedResourceRaw any
		var storedResourceType string
		err = conn.QueryRowContext(context.Background(),
			"SELECT item_count, typeof(item_count) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ? AND deleted = 0",
			stockpileID.Int64, trimmed,
		).Scan(&storedResourceRaw, &storedResourceType)
		switch {
		case err == nil:
			storedResourceCount, err = storedCountValue(storedResourceRaw, storedResourceType)
			if err != nil {
				return err
			}
		case errors.Is(err, sql.ErrNoRows):
			storedResourceCount = 0
		default:
			return fmt.Errorf("check stockpile resource %q: %w", trimmed, err)
		}
		newResourceCount := storedResourceCount + count
		if newResourceCount > model.MaxItemCount {
			return fmt.Errorf("%w: stockpile resource item_count overflow", ErrConflict)
		}

		if _, err := conn.ExecContext(context.Background(),
			`INSERT INTO stockpile_resources (stockpile_id, item_id, item_count)
			 VALUES (?, ?, ?)
			 ON CONFLICT(stockpile_id, item_id) WHERE deleted = 0 DO UPDATE
			 SET item_count = excluded.item_count`,
			stockpileID.Int64, trimmed, newResourceCount,
		); err != nil {
			return fmt.Errorf("tasks: deposit resource %d: %w", id, err)
		}

		now := time.Now().UTC().Format(time.RFC3339)
		res, err := conn.ExecContext(context.Background(), "UPDATE stockpiles SET updated_at = ? WHERE id = ? AND deleted = 0", now, stockpileID.Int64)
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

		res, err = conn.ExecContext(context.Background(), "UPDATE tasks SET "+colItemCount+" = ? WHERE "+colID+" = ? AND "+colDeleted+" = 0", newTaskCount, id)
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

		if userID > 0 {
			if _, err := conn.ExecContext(context.Background(), queryAddParticipant, id, userID); err != nil {
				return fmt.Errorf("tasks: deposit add participant %d: %w", id, err)
			}
		}

		if projectID.Valid {
			if err := touchProject(conn, projectID.Int64); err != nil {
				return err
			}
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

func buildSelect(tail string) string {
	base := "SELECT " + join(listColumns[:len(listColumns)-1]) +
		", (SELECT pt." + colProjectID + " FROM project_tasks pt" +
		" WHERE pt.task_id = tasks." + colID +
		" AND pt.deleted = 0" +
		" ORDER BY pt.project_id LIMIT 1) AS " + colProjectID +
		", (SELECT s.name FROM stockpiles s" +
		" WHERE s.id = tasks." + colStockpileID + " AND s.deleted = 0) AS " + colStockpileName +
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
