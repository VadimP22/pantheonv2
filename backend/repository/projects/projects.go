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
)

const (
	colID              = "id"
	colName            = "name"
	colDescription     = "description"
	colIconID          = "icon_id"
	colPriority        = "priority"
	colUpdatedAt       = "updated_at"
	colTaskCount       = "task_count"
	colProgressPercent = "progress_percent"

	unicodeLowerFunc  = "pantheonv2_lower"
	nameContainsWhere = "WHERE instr(" + unicodeLowerFunc + "(" + colName + "), " +
		unicodeLowerFunc + "(?)) > 0"
	nameOrDescriptionContainsWhere = "WHERE instr(" + unicodeLowerFunc + "(" + colName + "), " +
		unicodeLowerFunc + "(?)) > 0 OR instr(" + unicodeLowerFunc + "(" + colDescription + "), " +
		unicodeLowerFunc + "(?)) > 0"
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
	return "SELECT " + joinColumns(listColumns[:6]) +
		", (SELECT COALESCE(COUNT(*),0) FROM project_tasks pt JOIN tasks t ON t.id=pt.task_id WHERE pt.project_id=projects.id AND t.deleted=0) AS task_count" +
		", (SELECT COALESCE(ROUND(SUM(t.item_count)*100.0/NULLIF(SUM(t.target_item_count),0)),0) FROM project_tasks pt JOIN tasks t ON t.id=pt.task_id WHERE pt.project_id=projects.id AND t.deleted=0) AS progress_percent" +
		" FROM projects " + tail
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

func mapSQLiteError(err error, uniqueAsConflict bool) error {
	var se *sqlite.Error
	if !errors.As(err, &se) {
		return err
	}
	code := se.Code()
	base := code & 0xff
	if base == sqlite3.SQLITE_BUSY || base == sqlite3.SQLITE_LOCKED {
		return fmt.Errorf("%w: %v", ErrConcurrentUpdate, se)
	}
	if uniqueAsConflict && isSQLiteUniqueConstraint(se) {
		return fmt.Errorf("%w: %v", ErrConcurrentUpdate, se)
	}
	return err
}

func withImmediateTx(db *sql.DB, fn func(ctx context.Context, conn *sql.Conn) error) error {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire sqlite connection: %w", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		return fmt.Errorf("begin immediate transaction: %w", mapSQLiteError(err, true))
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		}
	}()
	if err := fn(ctx, conn); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return fmt.Errorf("commit transaction: %w", mapSQLiteError(err, true))
	}
	committed = true
	return nil
}

func withReadSnapshot(db *sql.DB, fn func(ctx context.Context, conn *sql.Conn) error) error {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire sqlite connection: %w", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "BEGIN"); err != nil {
		return fmt.Errorf("begin read transaction: %w", mapSQLiteError(err, true))
	}
	defer func() {
		_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
	}()
	return fn(ctx, conn)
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
	row := conn.QueryRowContext(ctx, buildSelect("WHERE "+colID+" = ?"), id)
	p, updatedAtRaw, err := scanProjectWithRawUpdatedAt(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", sql.ErrNoRows
		}
		return nil, "", fmt.Errorf("read project %d: %w", id, mapSQLiteError(err, true))
	}
	rows, err := conn.QueryContext(ctx, "SELECT task_id FROM project_tasks WHERE project_id = ? ORDER BY task_id", id)
	if err != nil {
		return nil, "", fmt.Errorf("read project %d tasks: %w", id, mapSQLiteError(err, true))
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
		return nil, "", fmt.Errorf("iterate project %d tasks: %w", id, mapSQLiteError(err, true))
	}
	return p, projectVersion(p.ID, p.Name, p.Description, p.IconID, p.Priority, updatedAtRaw, ids), nil
}

func (r *ProjectsRepository) CreateWithVersion(in *model.CreateProjectInput) (string, error) {
	now := nowRFC3339()
	res, err := r.db.Exec(
		"INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES (?, ?, ?, ?, ?)",
		in.Name, in.Description, in.IconID, in.Priority, now,
	)
	if err != nil {
		return "", fmt.Errorf("insert project: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return "", fmt.Errorf("insert project: %w", err)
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
	err := withReadSnapshot(r.db, func(ctx context.Context, conn *sql.Conn) error {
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

func (r *ProjectsRepository) ListPaged(limit, offset int, query string) ([]*model.Project, error) {
	tail := "ORDER BY " + colID + " LIMIT ? OFFSET ?"
	args := []any{limit, offset}
	if query != "" {
		tail = nameContainsWhere + " " + tail
		args = append([]any{query}, args...)
	}
	rows, err := r.db.Query(buildSelect(tail), args...)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()
	out := make([]*model.Project, 0)
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, fmt.Errorf("list projects: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate projects: %w", err)
	}
	return out, nil
}

func (r *ProjectsRepository) Count(query string) (int64, error) {
	querySQL := "SELECT COUNT(*) FROM projects"
	args := make([]any, 0, 1)
	if query != "" {
		querySQL += " " + nameContainsWhere
		args = append(args, query)
	}
	var total int64
	err := r.db.QueryRow(querySQL, args...).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("count projects: %w", err)
	}
	return total, nil
}

func (r *ProjectsRepository) Search(query string) ([]*model.Project, error) {
	tail := "ORDER BY " + colID
	args := make([]any, 0, 2)
	if query != "" {
		tail = nameOrDescriptionContainsWhere + " " + tail
		args = append(args, query, query)
	}
	rows, err := r.db.Query(buildSelect(tail), args...)
	if err != nil {
		return nil, fmt.Errorf("search projects: %w", err)
	}
	defer rows.Close()

	out := make([]*model.Project, 0)
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, fmt.Errorf("search projects: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate projects for search: %w", err)
	}
	return out, nil
}

func (r *ProjectsRepository) LinkTask(projectID, taskID int64) error {
	return withImmediateTx(r.db, func(ctx context.Context, conn *sql.Conn) error {
		var exists int
		err := conn.QueryRowContext(ctx, "SELECT 1 FROM projects WHERE "+colID+" = ?", projectID).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrProjectNotFound
		}
		if err != nil {
			return fmt.Errorf("check project %d: %w", projectID, mapSQLiteError(err, true))
		}

		var deleted int
		err = conn.QueryRowContext(ctx, "SELECT deleted FROM tasks WHERE id = ?", taskID).Scan(&deleted)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && deleted != 0) {
			return fmt.Errorf("%w: %d", ErrTaskNotFound, taskID)
		}
		if err != nil {
			return fmt.Errorf("check task %d: %w", taskID, mapSQLiteError(err, true))
		}

		var owner int64
		err = conn.QueryRowContext(ctx, "SELECT project_id FROM project_tasks WHERE task_id = ?", taskID).Scan(&owner)
		if err == nil {
			if owner == projectID {
				return fmt.Errorf("%w: %d", ErrTaskAlreadyLinked, taskID)
			}
			return fmt.Errorf("%w: %d", ErrTaskInAnotherProject, taskID)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("check task %d owner: %w", taskID, mapSQLiteError(err, true))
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
			return fmt.Errorf("link task: %w", mapSQLiteError(err, false))
		}
		if _, err := conn.ExecContext(
			ctx,
			"UPDATE projects SET "+colUpdatedAt+" = ? WHERE "+colID+" = ?",
			nowRFC3339(), projectID,
		); err != nil {
			return fmt.Errorf("touch project %d: %w", projectID, mapSQLiteError(err, true))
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
	err := withImmediateTx(r.db, func(ctx context.Context, conn *sql.Conn) error {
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
					return fmt.Errorf("check task %d: %w", taskID, mapSQLiteError(err, true))
				}
				var owner int64
				err = conn.QueryRowContext(ctx, "SELECT project_id FROM project_tasks WHERE task_id = ?", taskID).Scan(&owner)
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return fmt.Errorf("check task %d owner: %w", taskID, mapSQLiteError(err, true))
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
				"UPDATE projects SET "+strings.Join(sets, ", ")+" WHERE "+colID+" = ?",
				updateArgs...,
			); err != nil {
				return fmt.Errorf("update project %d: %w", projectID, mapSQLiteError(err, true))
			}
		}
		if taskIDs != nil {
			if _, err := conn.ExecContext(ctx, "DELETE FROM project_tasks WHERE project_id = ?", projectID); err != nil {
				return fmt.Errorf("clear project %d tasks: %w", projectID, mapSQLiteError(err, true))
			}
			for _, taskID := range *taskIDs {
				if _, err := conn.ExecContext(
					ctx,
					"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
					projectID, taskID,
				); err != nil {
					return fmt.Errorf("link task %d to project %d: %w", taskID, projectID, mapSQLiteError(err, true))
				}
			}
		}
		res, err := conn.ExecContext(
			ctx,
			"UPDATE projects SET "+colUpdatedAt+" = ? WHERE "+colID+" = ?",
			nowRFC3339(), projectID,
		)
		if err != nil {
			return fmt.Errorf("touch project %d: %w", projectID, mapSQLiteError(err, true))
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
