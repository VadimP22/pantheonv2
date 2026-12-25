package projects

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	model "backend/model/projects"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var (
	ErrNoUpdateFields       = errors.New("projects: no fields to update")
	ErrProjectNotFound      = errors.New("projects: project not found")
	ErrTaskNotFound         = errors.New("projects: task not found")
	ErrTaskInAnotherProject = errors.New("projects: task belongs to another project")
	ErrTaskAlreadyLinked    = errors.New("projects: task already linked")
	ErrVersionConflict      = errors.New("projects: version conflict")
	ErrConcurrentUpdate     = errors.New("projects: concurrent update")
	errTxState              = errors.New("projects: transaction state uncertain")

	readRetryBudget  = 1 * time.Second
	writeRetryBudget = 3 * time.Second
)

const (
	retryBaseBackoff = 10 * time.Millisecond
	retryMaxBackoff  = 50 * time.Millisecond
	retryJitterMax   = 10 * time.Millisecond
)

const (
	colID              = "id"
	colName            = "name"
	colDescription     = "description"
	colIconID          = "icon_id"
	colPriority        = "priority"
	colUpdatedAt       = "updated_at"
	colDeleted         = "deleted"
	colTaskCount       = "task_count"
	colProgressPercent = "progress_percent"

	unicodeLowerFunc  = "pantheonv2_lower"
	nameContainsWhere = "instr(" + unicodeLowerFunc + "(" + colName + "), " +
		unicodeLowerFunc + "(?)) > 0"
	nameOrDescriptionContainsWhere = "(instr(" + unicodeLowerFunc + "(" + colName + "), " +
		unicodeLowerFunc + "(?)) > 0 OR instr(" + unicodeLowerFunc + "(" + colDescription + "), " +
		unicodeLowerFunc + "(?)) > 0)"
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
				return nil, fmt.Errorf("pantheonv2_lower: unsupported argument type %T", args[0])
			}
		},
	)
}

var listColumns = []string{
	colID, colName, colDescription, colIconID, colPriority, colUpdatedAt,
	colTaskCount, colProgressPercent,
}

func buildSelect(tail string) string {
	base := "SELECT " + joinColumns(listColumns[:6]) +
		", (SELECT COALESCE(COUNT(*),0) FROM project_tasks pt JOIN tasks t ON t.id=pt.task_id WHERE pt.project_id=projects.id AND pt.deleted=0 AND t.deleted=0) AS task_count" +
		", (SELECT COALESCE(ROUND(SUM(t.item_count)*100.0/NULLIF(SUM(t.target_item_count),0)),0) FROM project_tasks pt JOIN tasks t ON t.id=pt.task_id WHERE pt.project_id=projects.id AND pt.deleted=0 AND t.deleted=0) AS progress_percent" +
		" FROM projects WHERE " + colDeleted + " = 0"
	if tail == "" {
		return base
	}
	return base + " " + tail
}

func joinColumns(cols []string) string {
	out := ""
	for i, c := range cols {
		if i > 0 {
			out += ", "
		}
		out += c
	}
	return out
}

type ProjectsRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *ProjectsRepository {
	return &ProjectsRepository{db: db}
}

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func isSQLiteUniqueConstraint(se *sqlite.Error) bool {
	code := se.Code()
	base := code & 0xff
	return code == sqlite3.SQLITE_CONSTRAINT_UNIQUE ||
		(base == sqlite3.SQLITE_CONSTRAINT && strings.Contains(se.Error(), "UNIQUE constraint failed"))
}

func isBusySQLiteError(err error) bool {
	var se *sqlite.Error
	if !errors.As(err, &se) {
		return false
	}
	code := se.Code() & 0xff
	return code == sqlite3.SQLITE_BUSY || code == sqlite3.SQLITE_LOCKED
}

func isUniqueSQLiteError(err error) bool {
	var se *sqlite.Error
	if !errors.As(err, &se) {
		return false
	}
	return isSQLiteUniqueConstraint(se)
}

func mapQuerySQLiteError(err error, uniqueAsConflict bool) error {
	if err == nil || errors.Is(err, errTxState) {
		return err
	}
	if uniqueAsConflict && isUniqueSQLiteError(err) {
		return fmt.Errorf("%w: %v", ErrConcurrentUpdate, err)
	}
	return err
}

func mapSQLiteError(err error, uniqueAsConflict bool) error {
	if err == nil || errors.Is(err, errTxState) {
		return err
	}
	if isBusySQLiteError(err) || (uniqueAsConflict && isUniqueSQLiteError(err)) {
		return fmt.Errorf("%w: %v", ErrConcurrentUpdate, err)
	}
	return err
}

func nextDelay(attempt int) time.Duration {
	shift := attempt - 1
	if shift < 0 {
		shift = 0
	}
	if shift > 8 {
		shift = 8
	}
	d := retryBaseBackoff << uint(shift)
	if d <= 0 || d > retryMaxBackoff {
		d = retryMaxBackoff
	}
	jitter := time.Duration(time.Now().UnixNano() % int64(retryJitterMax+1))
	return d + jitter
}

func retry(ctx context.Context, budget time.Duration, run func(context.Context) error) error {
	deadline := time.Now().Add(budget)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var lastErr error
	for attempt := 0; ; attempt++ {
		err := run(ctx)
		if err == nil {
			return nil
		}
		if errors.Is(err, errTxState) || !isBusySQLiteError(err) {
			return err
		}
		lastErr = err
		remaining := time.Until(deadline)
		if remaining <= 0 || ctx.Err() != nil {
			return fmt.Errorf("%w: %v", ErrConcurrentUpdate, lastErr)
		}
		delay := nextDelay(attempt + 1)
		if delay > remaining {
			delay = remaining
		}
		if delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return fmt.Errorf("%w: %v", ErrConcurrentUpdate, lastErr)
			case <-timer.C:
			}
		}
		if ctx.Err() != nil || !time.Now().Before(deadline) {
			return fmt.Errorf("%w: %v", ErrConcurrentUpdate, lastErr)
		}
	}
}

func rollback(conn *sql.Conn) error {
	_, err := conn.ExecContext(context.Background(), "ROLLBACK")
	return err
}

func discardConn(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
}

func runConnOnce(ctx context.Context, db *sql.DB, fn func(context.Context, *sql.Conn) error) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	return fn(ctx, conn)
}

func withConn(ctx context.Context, db *sql.DB, fn func(context.Context, *sql.Conn) error) error {
	err := retry(ctx, readRetryBudget, func(ctx context.Context) error {
		return runConnOnce(ctx, db, fn)
	})
	return mapSQLiteError(err, true)
}

func runImmediateTx(ctx context.Context, db *sql.DB, fn func(context.Context, *sql.Conn) error) (err error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}

	txActive := true
	defer func() {
		if r := recover(); r != nil {
			if txActive {
				if rbErr := rollback(conn); rbErr != nil {
					discardConn(conn)
				}
				txActive = false
			}
			panic(r)
		}
		if !txActive {
			return
		}
		if err != nil {
			if rbErr := rollback(conn); rbErr != nil {
				discardConn(conn)
				err = fmt.Errorf("%w: rollback failed after %v: %v", errTxState, err, rbErr)
			}
			txActive = false
			return
		}
		if _, cErr := conn.ExecContext(ctx, "COMMIT"); cErr != nil {
			if rbErr := rollback(conn); rbErr != nil {
				discardConn(conn)
				err = fmt.Errorf("%w: commit failed after %v: %v", errTxState, cErr, rbErr)
				txActive = false
				return
			}
			txActive = false
			err = cErr
			return
		}
		txActive = false
	}()

	err = fn(ctx, conn)
	return err
}

func withImmediateTx(ctx context.Context, db *sql.DB, fn func(context.Context, *sql.Conn) error) error {
	err := retry(ctx, writeRetryBudget, func(ctx context.Context) error {
		return runImmediateTx(ctx, db, fn)
	})
	return mapSQLiteError(err, true)
}

func runReadSnapshot(ctx context.Context, db *sql.DB, fn func(context.Context, *sql.Conn) error) (err error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "BEGIN"); err != nil {
		return err
	}

	txActive := true
	defer func() {
		if r := recover(); r != nil {
			if txActive {
				if rbErr := rollback(conn); rbErr != nil {
					discardConn(conn)
				}
				txActive = false
			}
			panic(r)
		}
		if !txActive {
			return
		}
		rbErr := rollback(conn)
		txActive = false
		if rbErr != nil {
			discardConn(conn)
			if err != nil {
				err = fmt.Errorf("%w: rollback failed after %v: %v", errTxState, err, rbErr)
			} else {
				err = fmt.Errorf("%w: rollback read transaction: %v", errTxState, rbErr)
			}
		}
	}()

	err = fn(ctx, conn)
	return err
}

func withReadSnapshot(ctx context.Context, db *sql.DB, fn func(context.Context, *sql.Conn) error) error {
	err := retry(ctx, readRetryBudget, func(ctx context.Context) error {
		return runReadSnapshot(ctx, db, fn)
	})
	return mapSQLiteError(err, true)
}

type projectVersionPayload struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	IconID      string  `json:"icon_id"`
	Priority    int     `json:"priority"`
	UpdatedAt   string  `json:"updated_at"`
	TaskIDs     []int64 `json:"task_ids"`
}

func projectVersion(id int64, name, description, iconID string, priority int, updatedAt string, taskIDs []int64) string {
	sorted := make([]int64, len(taskIDs))
	copy(sorted, taskIDs)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	data, _ := json.Marshal(projectVersionPayload{
		ID:          id,
		Name:        name,
		Description: description,
		IconID:      iconID,
		Priority:    priority,
		UpdatedAt:   updatedAt,
		TaskIDs:     sorted,
	})
	sum := sha256.Sum256(data)
	return fmt.Sprintf("%x", sum[:])
}

func readProjectState(ctx context.Context, conn *sql.Conn, id int64) (*model.Project, string, error) {
	row := conn.QueryRowContext(ctx, buildSelect("AND "+colID+" = ?"), id)
	p, updatedAtRaw, err := scanProjectWithRawUpdatedAt(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", sql.ErrNoRows
		}
		return nil, "", fmt.Errorf("read project %d: %w", id, mapQuerySQLiteError(err, true))
	}
	rows, err := conn.QueryContext(ctx, "SELECT pt.task_id FROM project_tasks pt JOIN tasks t ON t.id = pt.task_id WHERE pt.project_id = ? AND pt.deleted = 0 AND t.deleted = 0 ORDER BY pt.task_id", id)
	if err != nil {
		return nil, "", fmt.Errorf("read project %d tasks: %w", id, mapQuerySQLiteError(err, true))
	}
	defer rows.Close()
	ids := make([]int64, 0)
	for rows.Next() {
		var taskID int64
		if err := rows.Scan(&taskID); err != nil {
			return nil, "", fmt.Errorf("scan project %d task: %w", id, err)
		}
		ids = append(ids, taskID)
	}
	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("iterate project %d tasks: %w", id, mapQuerySQLiteError(err, true))
	}
	return p, projectVersion(p.ID, p.Name, p.Description, p.IconID, p.Priority, updatedAtRaw, ids), nil
}

func (r *ProjectsRepository) CreateWithVersion(in *model.CreateProjectInput) (string, error) {
	now := nowRFC3339()
	var id int64
	err := withImmediateTx(context.Background(), r.db, func(ctx context.Context, conn *sql.Conn) error {
		res, err := conn.ExecContext(
			ctx,
			"INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES (?, ?, ?, ?, ?)",
			in.Name, in.Description, in.IconID, in.Priority, now,
		)
		if err != nil {
			return fmt.Errorf("insert project: %w", mapQuerySQLiteError(err, true))
		}
		id, err = res.LastInsertId()
		if err != nil {
			return fmt.Errorf("insert project: %w", err)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	in.ID = id
	in.UpdatedAt, _ = time.Parse(time.RFC3339, now)
	return projectVersion(in.ID, in.Name, in.Description, in.IconID, in.Priority, now, []int64{}), nil
}

func (r *ProjectsRepository) Create(in *model.CreateProjectInput) error {
	_, err := r.CreateWithVersion(in)
	return err
}

func (r *ProjectsRepository) GetByIDWithVersion(id int64) (*model.Project, string, error) {
	var project *model.Project
	var version string
	err := withReadSnapshot(context.Background(), r.db, func(ctx context.Context, conn *sql.Conn) error {
		p, v, err := readProjectState(ctx, conn, id)
		if err != nil {
			return err
		}
		project = p
		version = v
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	return project, version, nil
}

func (r *ProjectsRepository) GetByID(id int64) (*model.Project, error) {
	p, _, err := r.GetByIDWithVersion(id)
	return p, err
}

func queryProjects(ctx context.Context, conn *sql.Conn, query string, args ...any) ([]*model.Project, error) {
	rows, err := conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*model.Project, 0)
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, mapQuerySQLiteError(err, true)
	}
	return out, nil
}

func (r *ProjectsRepository) ListPaged(limit, offset int, query string) ([]*model.Project, error) {
	tail := "ORDER BY " + colID + " LIMIT ? OFFSET ?"
	args := []any{limit, offset}
	if query != "" {
		tail = "AND " + nameContainsWhere + " " + tail
		args = append([]any{query}, args...)
	}
	querySQL := buildSelect(tail)
	var out []*model.Project
	err := withConn(context.Background(), r.db, func(ctx context.Context, conn *sql.Conn) error {
		items, err := queryProjects(ctx, conn, querySQL, args...)
		if err != nil {
			return fmt.Errorf("list projects: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *ProjectsRepository) Count(query string) (int64, error) {
	querySQL := "SELECT COUNT(*) FROM projects WHERE " + colDeleted + " = 0"
	args := make([]any, 0, 1)
	if query != "" {
		querySQL += " AND " + nameContainsWhere
		args = append(args, query)
	}
	var total int64
	err := withConn(context.Background(), r.db, func(ctx context.Context, conn *sql.Conn) error {
		if err := conn.QueryRowContext(ctx, querySQL, args...).Scan(&total); err != nil {
			return fmt.Errorf("count projects: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (r *ProjectsRepository) ListPagedWithTotal(limit, offset int, query string) ([]*model.Project, int64, error) {
	tail := "ORDER BY " + colID + " LIMIT ? OFFSET ?"
	pageArgs := []any{limit, offset}
	countSQL := "SELECT COUNT(*) FROM projects WHERE " + colDeleted + " = 0"
	countArgs := make([]any, 0, 1)
	if query != "" {
		tail = "AND " + nameContainsWhere + " " + tail
		pageArgs = append([]any{query}, pageArgs...)
		countSQL += " AND " + nameContainsWhere
		countArgs = append(countArgs, query)
	}
	pageSQL := buildSelect(tail)
	var out []*model.Project
	var total int64
	err := withReadSnapshot(context.Background(), r.db, func(ctx context.Context, conn *sql.Conn) error {
		items, err := queryProjects(ctx, conn, pageSQL, pageArgs...)
		if err != nil {
			return fmt.Errorf("list projects page: %w", err)
		}
		if err := conn.QueryRowContext(ctx, countSQL, countArgs...).Scan(&total); err != nil {
			return fmt.Errorf("count projects: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (r *ProjectsRepository) Search(query string) ([]*model.Project, error) {
	tail := "ORDER BY " + colID
	args := make([]any, 0, 2)
	if query != "" {
		tail = "AND " + nameOrDescriptionContainsWhere + " " + tail
		args = append(args, query, query)
	}
	querySQL := buildSelect(tail)
	var out []*model.Project
	err := withConn(context.Background(), r.db, func(ctx context.Context, conn *sql.Conn) error {
		items, err := queryProjects(ctx, conn, querySQL, args...)
		if err != nil {
			return fmt.Errorf("search projects: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *ProjectsRepository) LinkTask(projectID, taskID int64) error {
	return withImmediateTx(context.Background(), r.db, func(ctx context.Context, conn *sql.Conn) error {
		var exists int
		err := conn.QueryRowContext(ctx, "SELECT 1 FROM projects WHERE "+colID+" = ? AND "+colDeleted+" = 0", projectID).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrProjectNotFound
		}
		if err != nil {
			return fmt.Errorf("check project %d: %w", projectID, mapQuerySQLiteError(err, true))
		}

		var deleted int
		err = conn.QueryRowContext(ctx, "SELECT deleted FROM tasks WHERE id = ?", taskID).Scan(&deleted)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && deleted != 0) {
			return fmt.Errorf("%w: %d", ErrTaskNotFound, taskID)
		}
		if err != nil {
			return fmt.Errorf("check task %d: %w", taskID, mapQuerySQLiteError(err, true))
		}

		var owner int64
		err = conn.QueryRowContext(ctx, "SELECT project_id FROM project_tasks WHERE task_id = ? AND deleted = 0", taskID).Scan(&owner)
		if err == nil {
			if owner == projectID {
				return fmt.Errorf("%w: %d", ErrTaskAlreadyLinked, taskID)
			}
			return fmt.Errorf("%w: %d", ErrTaskInAnotherProject, taskID)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("check task %d owner: %w", taskID, mapQuerySQLiteError(err, true))
		}

		if _, err := conn.ExecContext(
			ctx,
			"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
			projectID, taskID,
		); err != nil {
			var se *sqlite.Error
			if errors.As(err, &se) && isSQLiteUniqueConstraint(se) {
				return fmt.Errorf("%w: %d", ErrTaskAlreadyLinked, taskID)
			}
			return fmt.Errorf("link task: %w", mapQuerySQLiteError(err, false))
		}
		if _, err := conn.ExecContext(
			ctx,
			"UPDATE projects SET "+colUpdatedAt+" = ? WHERE "+colID+" = ? AND "+colDeleted+" = 0",
			nowRFC3339(), projectID,
		); err != nil {
			return fmt.Errorf("touch project %d: %w", projectID, mapQuerySQLiteError(err, true))
		}
		return nil
	})
}

func hasUpdateFields(in model.UpdateProjectInput) bool {
	return in.Name != nil || in.Description != nil || in.IconID != nil || in.Priority != nil
}

func buildUpdateFields(in model.UpdateProjectInput) ([]string, []any) {
	sets := make([]string, 0, 4)
	args := make([]any, 0, 4)
	if in.Name != nil {
		sets = append(sets, colName+" = ?")
		args = append(args, *in.Name)
	}
	if in.Description != nil {
		sets = append(sets, colDescription+" = ?")
		args = append(args, *in.Description)
	}
	if in.IconID != nil {
		sets = append(sets, colIconID+" = ?")
		args = append(args, *in.IconID)
	}
	if in.Priority != nil {
		sets = append(sets, colPriority+" = ?")
		args = append(args, *in.Priority)
	}
	return sets, args
}

func (r *ProjectsRepository) Update(id int64, in model.UpdateProjectInput) (bool, error) {
	if !hasUpdateFields(in) {
		return false, ErrNoUpdateFields
	}
	_, _, err := r.Save(id, in, nil, "")
	switch {
	case errors.Is(err, ErrProjectNotFound):
		return false, nil
	case err != nil:
		return false, err
	default:
		return true, nil
	}
}

func (r *ProjectsRepository) Save(projectID int64, fields model.UpdateProjectInput, taskIDs *[]int64, expectedVersion string) (*model.Project, string, error) {
	sets, args := buildUpdateFields(fields)
	if len(sets) == 0 && taskIDs == nil {
		return nil, "", ErrNoUpdateFields
	}
	var project *model.Project
	var version string
	err := withImmediateTx(context.Background(), r.db, func(ctx context.Context, conn *sql.Conn) error {
		_, currentVersion, err := readProjectState(ctx, conn, projectID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrProjectNotFound
			}
			return err
		}
		if expectedVersion != "" && currentVersion != expectedVersion {
			return ErrVersionConflict
		}
		if taskIDs != nil {
			for _, taskID := range *taskIDs {
				var deleted int
				err := conn.QueryRowContext(ctx, "SELECT deleted FROM tasks WHERE id = ?", taskID).Scan(&deleted)
				if errors.Is(err, sql.ErrNoRows) || (err == nil && deleted != 0) {
					return fmt.Errorf("%w: %d", ErrTaskNotFound, taskID)
				}
				if err != nil {
					return fmt.Errorf("check task %d: %w", taskID, mapQuerySQLiteError(err, true))
				}
				var owner int64
				err = conn.QueryRowContext(ctx, "SELECT project_id FROM project_tasks WHERE task_id = ? AND deleted = 0", taskID).Scan(&owner)
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return fmt.Errorf("check task %d owner: %w", taskID, mapQuerySQLiteError(err, true))
				}
				if err == nil && owner != projectID {
					return fmt.Errorf("%w: %d", ErrTaskInAnotherProject, taskID)
				}
			}
		}
		if len(sets) > 0 {
			updateArgs := append(append([]any{}, args...), projectID)
			if _, err := conn.ExecContext(
				ctx,
				"UPDATE projects SET "+strings.Join(sets, ", ")+" WHERE "+colID+" = ? AND "+colDeleted+" = 0",
				updateArgs...,
			); err != nil {
				return fmt.Errorf("update project %d: %w", projectID, mapQuerySQLiteError(err, true))
			}
		}
		if taskIDs != nil {
			if _, err := conn.ExecContext(ctx, "UPDATE project_tasks SET deleted = 1 WHERE project_id = ? AND deleted = 0", projectID); err != nil {
				return fmt.Errorf("clear project %d tasks: %w", projectID, mapQuerySQLiteError(err, true))
			}
			for _, taskID := range *taskIDs {
				if _, err := conn.ExecContext(
					ctx,
					"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
					projectID, taskID,
				); err != nil {
					return fmt.Errorf("link task %d to project %d: %w", taskID, projectID, mapQuerySQLiteError(err, true))
				}
			}
		}
		res, err := conn.ExecContext(
			ctx,
			"UPDATE projects SET "+colUpdatedAt+" = ? WHERE "+colID+" = ? AND "+colDeleted+" = 0",
			nowRFC3339(), projectID,
		)
		if err != nil {
			return fmt.Errorf("touch project %d: %w", projectID, mapQuerySQLiteError(err, true))
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("touch project %d rows affected: %w", projectID, err)
		}
		if n == 0 {
			return ErrProjectNotFound
		}
		p, v, err := readProjectState(ctx, conn, projectID)
		if err != nil {
			return fmt.Errorf("read updated project %d: %w", projectID, err)
		}
		project = p
		version = v
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	return project, version, nil
}

func (r *ProjectsRepository) Delete(id int64) (bool, error) {
	var deleted bool
	err := withImmediateTx(context.Background(), r.db, func(ctx context.Context, conn *sql.Conn) error {
		res, err := conn.ExecContext(
			ctx,
			"UPDATE projects SET "+colDeleted+" = 1 WHERE "+colID+" = ? AND "+colDeleted+" = 0",
			id,
		)
		if err != nil {
			return fmt.Errorf("delete project %d: %w", id, mapQuerySQLiteError(err, true))
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("delete project %d rows affected: %w", id, err)
		}
		if n == 0 {
			return nil
		}
		if _, err := conn.ExecContext(
			ctx,
			"UPDATE project_tasks SET deleted = 1 WHERE project_id = ? AND deleted = 0",
			id,
		); err != nil {
			return fmt.Errorf("delete project %d tasks: %w", id, mapQuerySQLiteError(err, true))
		}
		deleted = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return deleted, nil
}

func (r *ProjectsRepository) ReplaceTasks(projectID int64, taskIDs []int64) error {
	ids := taskIDs
	_, _, err := r.Save(projectID, model.UpdateProjectInput{}, &ids, "")
	return err
}

func scanProjectWithRawUpdatedAt(row interface{ Scan(...any) error }) (*model.Project, string, error) {
	var p model.Project
	var updatedAt string
	fields := make([]any, 0, len(listColumns))
	fields = append(fields, &p.ID, &p.Name, &p.Description, &p.IconID, &p.Priority, &updatedAt, &p.TaskCount, &p.ProgressPercent)
	if err := row.Scan(fields...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", sql.ErrNoRows
		}
		return nil, "", fmt.Errorf("scan project: %w", err)
	}
	if updatedAt != "" {
		p.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	}
	return &p, updatedAt, nil
}

func scanProject(row interface{ Scan(...any) error }) (*model.Project, error) {
	p, _, err := scanProjectWithRawUpdatedAt(row)
	return p, err
}
