package projects

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"time"

	model "backend/model/projects"
	"modernc.org/sqlite"
)

var (
	ErrNoUpdateFields       = errors.New("projects: no fields to update")
	ErrProjectNotFound      = errors.New("projects: project not found")
	ErrTaskNotFound         = errors.New("projects: task not found")
	ErrTaskInAnotherProject = errors.New("projects: task belongs to another project")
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

func (r *ProjectsRepository) Create(in *model.CreateProjectInput) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := r.db.Exec(
		"INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES (?, ?, ?, ?, ?)",
		in.Name, in.Description, in.IconID, in.Priority, now,
	)
	if err != nil {
		return fmt.Errorf("insert project: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("insert project: %w", err)
	}
	in.ID = id
	in.UpdatedAt, _ = time.Parse(time.RFC3339, now)
	return nil
}

func (r *ProjectsRepository) GetByID(id int64) (*model.Project, error) {
	row := r.db.QueryRow(buildSelect("WHERE "+colID+" = ?"), id)
	return scanProject(row)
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
	rows, err := r.db.Query(buildSelect("ORDER BY " + colID))
	if err != nil {
		return nil, fmt.Errorf("search projects: %w", err)
	}
	defer rows.Close()

	needle := strings.ToLower(query)
	out := make([]*model.Project, 0)
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, fmt.Errorf("search projects: %w", err)
		}
		if strings.Contains(strings.ToLower(p.Name), needle) ||
			strings.Contains(strings.ToLower(p.Description), needle) {
			out = append(out, p)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate projects for search: %w", err)
	}
	return out, nil
}

func (r *ProjectsRepository) LinkTask(projectID, taskID int64) error {
	_, err := r.db.Exec(
		"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
		projectID, taskID,
	)
	if err != nil {
		return fmt.Errorf("link task: %w", err)
	}
	return nil
}

func (r *ProjectsRepository) Update(id int64, in model.UpdateProjectInput) (bool, error) {
	sets := make([]string, 0, 5)
	args := make([]any, 0, 6)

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
	if len(sets) == 0 {
		return false, ErrNoUpdateFields
	}

	now := time.Now().UTC().Format(time.RFC3339)
	sets = append(sets, colUpdatedAt+" = ?")
	args = append(args, now, id)

	res, err := r.db.Exec(
		"UPDATE projects SET "+strings.Join(sets, ", ")+" WHERE "+colID+" = ?",
		args...,
	)
	if err != nil {
		return false, fmt.Errorf("update project %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("update project %d rows affected: %w", id, err)
	}
	return n > 0, nil
}

func (r *ProjectsRepository) ReplaceTasks(projectID int64, taskIDs []int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin replace project tasks: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var exists int
	if err := tx.QueryRow("SELECT 1 FROM projects WHERE "+colID+" = ?", projectID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrProjectNotFound
		}
		return fmt.Errorf("check project %d: %w", projectID, err)
	}

	for _, taskID := range taskIDs {
		var deleted int
		err := tx.QueryRow("SELECT deleted FROM tasks WHERE id = ?", taskID).Scan(&deleted)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && deleted != 0) {
			return fmt.Errorf("%w: %d", ErrTaskNotFound, taskID)
		}
		if err != nil {
			return fmt.Errorf("check task %d: %w", taskID, err)
		}

		var owner int64
		err = tx.QueryRow("SELECT project_id FROM project_tasks WHERE task_id = ?", taskID).Scan(&owner)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("check task %d owner: %w", taskID, err)
		}
		if err == nil && owner != projectID {
			return fmt.Errorf("%w: %d", ErrTaskInAnotherProject, taskID)
		}
	}

	if _, err := tx.Exec("DELETE FROM project_tasks WHERE project_id = ?", projectID); err != nil {
		return fmt.Errorf("clear project %d tasks: %w", projectID, err)
	}
	for _, taskID := range taskIDs {
		if _, err := tx.Exec(
			"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
			projectID, taskID,
		); err != nil {
			return fmt.Errorf("link task %d to project %d: %w", taskID, projectID, err)
		}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := tx.Exec(
		"UPDATE projects SET "+colUpdatedAt+" = ? WHERE "+colID+" = ?",
		now, projectID,
	); err != nil {
		return fmt.Errorf("touch project %d: %w", projectID, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit replace project tasks: %w", err)
	}
	return nil
}

func scanProject(row interface{ Scan(...interface{}) error }) (*model.Project, error) {
	var p model.Project
	var updatedAt string
	fields := make([]interface{}, 0, len(listColumns))
	fields = append(fields, &p.ID, &p.Name, &p.Description, &p.IconID, &p.Priority, &updatedAt, &p.TaskCount, &p.ProgressPercent)
	if err := row.Scan(fields...); err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, fmt.Errorf("scan project: %w", err)
	}
	if updatedAt != "" {
		p.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	}
	return &p, nil
}
