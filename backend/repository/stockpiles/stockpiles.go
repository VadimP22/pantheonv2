package stockpiles

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	resourcemodel "backend/model/stockpile_resources"
	model "backend/model/stockpiles"
)

const (
	colID            = "id"
	colName          = "name"
	colDimension     = "dimension"
	colIconName      = "icon_name"
	colX             = "x"
	colY             = "y"
	colZ             = "z"
	colUpdatedAt     = "updated_at"
	colDeleted       = "deleted"
	colItemCount     = "item_count"
	colItemTypeCount = "item_type_count"
	colItemID        = "item_id"

	colTaskStockpileID = "stockpile_id"
	colTaskDeleted     = "deleted"
	colTaskIsCheckbox  = "is_checkbox"
)

const queryActiveResourceTaskExists = "SELECT EXISTS (SELECT 1 FROM tasks WHERE " +
	colTaskStockpileID + " = ? AND " + colTaskDeleted + " = 0 AND " + colTaskIsCheckbox + " = 0)"

var listColumns = []string{
	colID,
	colName,
	colDimension,
	colIconName,
	colX,
	colY,
	colZ,
	colUpdatedAt,
	colItemCount,
	colItemTypeCount,
}

type StockpilesRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *StockpilesRepository {
	return &StockpilesRepository{db: db}
}

func (r *StockpilesRepository) Create(s *model.Stockpile) error {
	const query = `INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	now := time.Now().UTC()
	var id int64
	err := withTx(r.db, func(conn *sql.Conn) error {
		res, err := conn.ExecContext(context.Background(), query,
			s.Name, s.Dimension, s.IconName, s.X, s.Y, s.Z, formatTime(now),
		)
		if err != nil {
			return fmt.Errorf("insert stockpile: %w", err)
		}
		id, err = res.LastInsertId()
		if err != nil {
			return fmt.Errorf("get stockpile last insert id: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.ID = id
	s.UpdatedAt = now
	return nil
}

func (r *StockpilesRepository) GetByID(id int64) (*model.Stockpile, error) {
	query := buildSelect("AND " + colID + " = ?")

	var out model.Stockpile
	err := withConn(r.db, func(conn *sql.Conn) error {
		s, err := scanStockpile(conn.QueryRowContext(context.Background(), query, id))
		if err != nil {
			return fmt.Errorf("get stockpile by id %d: %w", id, err)
		}
		out = s
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *StockpilesRepository) List() ([]model.Stockpile, error) {
	query := buildSelect("ORDER BY " + colID)

	var out []model.Stockpile
	err := withConn(r.db, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(context.Background(), query)
		if err != nil {
			return fmt.Errorf("list stockpiles: %w", err)
		}
		defer rows.Close()

		items := make([]model.Stockpile, 0)
		for rows.Next() {
			s, err := scanStockpile(rows)
			if err != nil {
				return err
			}
			items = append(items, s)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate stockpiles: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *StockpilesRepository) Count() (int64, error) {
	const query = `SELECT COUNT(*) FROM stockpiles WHERE ` + colDeleted + ` = 0`

	var n int64
	err := withConn(r.db, func(conn *sql.Conn) error {
		return conn.QueryRowContext(context.Background(), query).Scan(&n)
	})
	if err != nil {
		return 0, fmt.Errorf("count stockpiles: %w", err)
	}
	return n, nil
}

func (r *StockpilesRepository) ListPaged(limit, offset int) ([]model.Stockpile, error) {
	query := buildSelect("ORDER BY " + colID + " LIMIT ? OFFSET ?")

	var out []model.Stockpile
	err := withConn(r.db, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(context.Background(), query, limit, offset)
		if err != nil {
			return fmt.Errorf("list stockpiles page: %w", err)
		}
		defer rows.Close()

		items := make([]model.Stockpile, 0)
		for rows.Next() {
			s, err := scanStockpile(rows)
			if err != nil {
				return err
			}
			items = append(items, s)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate stockpiles: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *StockpilesRepository) ListPagedWithTotal(limit, offset int) ([]model.Stockpile, int64, error) {
	query := buildSelect("ORDER BY " + colID + " LIMIT ? OFFSET ?")
	const countQuery = `SELECT COUNT(*) FROM stockpiles WHERE ` + colDeleted + ` = 0`

	var out []model.Stockpile
	var total int64
	err := withReadTx(r.db, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(context.Background(), query, limit, offset)
		if err != nil {
			return fmt.Errorf("list stockpiles page: %w", err)
		}
		items := make([]model.Stockpile, 0)
		for rows.Next() {
			s, err := scanStockpile(rows)
			if err != nil {
				rows.Close()
				return err
			}
			items = append(items, s)
		}
		iterErr := rows.Err()
		rows.Close()
		if iterErr != nil {
			return fmt.Errorf("iterate stockpiles: %w", iterErr)
		}
		if err := conn.QueryRowContext(context.Background(), countQuery).Scan(&total); err != nil {
			return fmt.Errorf("count stockpiles: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (r *StockpilesRepository) Search(query string) ([]model.Stockpile, error) {
	needle := strings.ToLower(query)
	var out []model.Stockpile
	err := withConn(r.db, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(context.Background(), buildSelect("ORDER BY "+colID))
		if err != nil {
			return fmt.Errorf("search stockpiles: %w", err)
		}
		defer rows.Close()

		items := make([]model.Stockpile, 0)
		for rows.Next() {
			s, err := scanStockpile(rows)
			if err != nil {
				return fmt.Errorf("search stockpiles: %w", err)
			}
			if strings.Contains(strings.ToLower(s.Name), needle) ||
				strings.Contains(strings.ToLower(s.Dimension), needle) {
				items = append(items, s)
			}
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate stockpiles for search: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

var (
	ErrNoUpdateFields = errors.New("stockpiles: no fields to update")
	ErrNotFound       = errors.New("stockpiles: not found")
)

func updateSets(in model.UpdateStockpileInput) ([]string, []any) {
	sets := make([]string, 0, 7)
	args := make([]any, 0, 8)

	if in.Name != nil {
		sets = append(sets, colName+" = ?")
		args = append(args, *in.Name)
	}
	if in.Dimension != nil {
		sets = append(sets, colDimension+" = ?")
		args = append(args, *in.Dimension)
	}
	if in.IconName != nil {
		sets = append(sets, colIconName+" = ?")
		args = append(args, *in.IconName)
	}
	if in.X != nil {
		sets = append(sets, colX+" = ?")
		args = append(args, *in.X)
	}
	if in.Y != nil {
		sets = append(sets, colY+" = ?")
		args = append(args, *in.Y)
	}
	if in.Z != nil {
		sets = append(sets, colZ+" = ?")
		args = append(args, *in.Z)
	}
	return sets, args
}

func (r *StockpilesRepository) Update(id int64, in model.UpdateStockpileInput) (bool, error) {
	sets, args := updateSets(in)
	if len(sets) == 0 {
		return false, ErrNoUpdateFields
	}

	sets = append(sets, colUpdatedAt+" = ?")
	args = append(args, formatTime(time.Now()))

	query := "UPDATE stockpiles SET " + strings.Join(sets, ", ") + " WHERE id = ? AND " + colDeleted + " = 0"
	args = append(args, id)

	var updated bool
	err := withTx(r.db, func(conn *sql.Conn) error {
		res, err := conn.ExecContext(context.Background(), query, args...)
		if err != nil {
			return fmt.Errorf("update stockpile %d: %w", id, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("update stockpile %d rows affected: %w", id, err)
		}
		updated = n > 0
		return nil
	})
	if err != nil {
		return false, err
	}
	return updated, nil
}

func (r *StockpilesRepository) UpdateReturning(id int64, in model.UpdateStockpileInput) (model.Stockpile, error) {
	sets, args := updateSets(in)
	if len(sets) == 0 {
		return model.Stockpile{}, ErrNoUpdateFields
	}

	sets = append(sets, colUpdatedAt+" = ?")
	args = append(args, formatTime(time.Now()))
	query := "UPDATE stockpiles SET " + strings.Join(sets, ", ") + " WHERE id = ? AND " + colDeleted + " = 0"
	args = append(args, id)

	var out model.Stockpile
	err := withTx(r.db, func(conn *sql.Conn) error {
		res, err := conn.ExecContext(context.Background(), query, args...)
		if err != nil {
			return fmt.Errorf("update stockpile %d: %w", id, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("update stockpile %d rows affected: %w", id, err)
		}
		if n == 0 {
			return fmt.Errorf("%w: stockpile %d", ErrNotFound, id)
		}
		updated, err := scanStockpile(conn.QueryRowContext(
			context.Background(),
			buildSelect("AND "+colID+" = ?"),
			id,
		))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: stockpile %d", ErrNotFound, id)
			}
			return fmt.Errorf("get updated stockpile %d: %w", id, err)
		}
		out = updated
		return nil
	})
	if err != nil {
		return model.Stockpile{}, err
	}
	return out, nil
}

func (r *StockpilesRepository) Touch(id int64) error {
	const query = `UPDATE stockpiles SET ` + colUpdatedAt + ` = ? WHERE id = ? AND ` + colDeleted + ` = 0`

	return withTx(r.db, func(conn *sql.Conn) error {
		if _, err := conn.ExecContext(context.Background(), query, formatTime(time.Now()), id); err != nil {
			return fmt.Errorf("touch stockpile %d: %w", id, err)
		}
		return nil
	})
}

func (r *StockpilesRepository) Delete(id int64) error {
	return withTx(r.db, func(conn *sql.Conn) error {
		var hasActiveResourceTask bool
		if err := conn.QueryRowContext(context.Background(), queryActiveResourceTaskExists, id).Scan(&hasActiveResourceTask); err != nil {
			return fmt.Errorf("check active resource tasks for stockpile %d: %w", id, err)
		}
		if hasActiveResourceTask {
			return fmt.Errorf("%w: stockpile %d referenced by active resource tasks", ErrConflict, id)
		}
		if _, err := conn.ExecContext(context.Background(), `UPDATE stockpile_resources SET deleted = 1 WHERE stockpile_id = ? AND deleted = 0`, id); err != nil {
			return fmt.Errorf("delete stockpile resources %d: %w", id, err)
		}
		if _, err := conn.ExecContext(context.Background(), `UPDATE tasks SET stockpile_id = NULL WHERE stockpile_id = ?`, id); err != nil {
			return fmt.Errorf("clear task stockpiles %d: %w", id, err)
		}
		if _, err := conn.ExecContext(context.Background(), `UPDATE stockpiles SET deleted = 1 WHERE id = ? AND deleted = 0`, id); err != nil {
			return fmt.Errorf("delete stockpile %d: %w", id, err)
		}
		return nil
	})
}

func buildSelect(tail string) string {
	const from = "FROM stockpiles WHERE " + colDeleted + " = 0"
	cols := append([]string{
		colID, colName, colDimension, colIconName, colX, colY, colZ, colUpdatedAt,
	}, itemCountExpr(), itemTypeCountExpr())
	if tail == "" {
		return "SELECT " + join(cols) + " " + from
	}
	return "SELECT " + join(cols) + " " + from + " " + tail
}

func itemCountExpr() string {
	return fmt.Sprintf("("+
		"SELECT COALESCE(SUM(MIN(MAX(r.%s, 0), %d)), 0) "+
		"FROM stockpile_resources r WHERE r.stockpile_id = stockpiles.id AND r.deleted = 0"+
		") AS %s", colItemCount, resourcemodel.MaxResourceCount, colItemCount)
}

func itemTypeCountExpr() string {
	return "(" +
		"SELECT COALESCE(COUNT(DISTINCT r." + colItemID + "), 0) " +
		"FROM stockpile_resources r WHERE r.stockpile_id = stockpiles.id AND r.deleted = 0" +
		") AS " + colItemTypeCount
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

func scanStockpile(scanner interface{ Scan(dest ...any) error }) (model.Stockpile, error) {
	var (
		s         model.Stockpile
		updatedAt string
	)
	if err := scanner.Scan(&s.ID, &s.Name, &s.Dimension, &s.IconName, &s.X, &s.Y, &s.Z, &updatedAt, &s.ItemCount, &s.ItemTypeCount); err != nil {
		return model.Stockpile{}, fmt.Errorf("scan stockpile: %w", err)
	}
	if updatedAt != "" {
		t, err := time.Parse(time.RFC3339, updatedAt)
		if err != nil {
			return model.Stockpile{}, fmt.Errorf("parse stockpile updated_at %q: %w", updatedAt, err)
		}
		s.UpdatedAt = t
	}
	return s, nil
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}
