package projects

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strings"
	"time"

	model "backend/model/projects"
	"modernc.org/sqlite"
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

	// unicodeLowerFunc — детерминированная SQL-функция Unicode-нижнего регистра.
	unicodeLowerFunc = "pantheonv2_lower"
	// nameContainsWhere — условие вхождения подстроки в имя без учёта регистра.
	// Значение передаётся отдельным bound-параметром: % и _ остаются литералами.
	nameContainsWhere = "WHERE instr(" + unicodeLowerFunc + "(" + colName + "), " +
		unicodeLowerFunc + "(?)) > 0"
)

// init регистрирует Unicode-вариант lower() для всех соединений, открытых
// после загрузки пакета. Регистрация на уровне драйвера не требует правок main.go.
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

// ProjectsRepository — репозиторий проектов.
type ProjectsRepository struct {
	db *sql.DB
}

// New создаёт репозиторий проектов.
func New(db *sql.DB) *ProjectsRepository {
	return &ProjectsRepository{db: db}
}

// Create вставляет проект и заполняет ID/UpdatedAt во входной модели.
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

// GetByID возвращает проект по идентификатору.
func (r *ProjectsRepository) GetByID(id int64) (*model.Project, error) {
	row := r.db.QueryRow(buildSelect("WHERE "+colID+" = ?"), id)
	return scanProject(row)
}

// ListPaged возвращает страницу проектов; непустой query фильтрует по имени.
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

// Count возвращает общее число проектов с учётом фильтра по имени.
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

// LinkTask связывает задачу с проектом.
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
