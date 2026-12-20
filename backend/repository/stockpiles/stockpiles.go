package stockpiles

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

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
	colItemCount     = "item_count"
	colItemTypeCount = "item_type_count"
	colItemID        = "item_id"
)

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

	res, err := r.db.Exec(query,
		s.Name, s.Dimension, s.IconName, s.X, s.Y, s.Z, formatTime(now),
	)
	if err != nil {
		return fmt.Errorf("insert stockpile: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("get stockpile last insert id: %w", err)
	}

	s.ID = id
	s.UpdatedAt = now
	return nil
}

func (r *StockpilesRepository) GetByID(id int64) (*model.Stockpile, error) {
	query := buildSelect("WHERE " + colID + " = ?")

	s, err := scanStockpile(r.db.QueryRow(query, id))
	if err != nil {
		return nil, fmt.Errorf("get stockpile by id %d: %w", id, err)
	}

	return &s, nil
}

func (r *StockpilesRepository) List() ([]model.Stockpile, error) {
	query := buildSelect("ORDER BY " + colID)

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("list stockpiles: %w", err)
	}
	defer rows.Close()

	items := make([]model.Stockpile, 0)
	for rows.Next() {
		s, err := scanStockpile(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate stockpiles: %w", err)
	}

	return items, nil
}

func (r *StockpilesRepository) Count() (int64, error) {
	const query = `SELECT COUNT(*) FROM stockpiles`

	var n int64
	if err := r.db.QueryRow(query).Scan(&n); err != nil {
		return 0, fmt.Errorf("count stockpiles: %w", err)
	}
	return n, nil
}

func (r *StockpilesRepository) ListPaged(limit, offset int) ([]model.Stockpile, error) {
	query := buildSelect("ORDER BY " + colID + " LIMIT ? OFFSET ?")

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list stockpiles page: %w", err)
	}
	defer rows.Close()

	items := make([]model.Stockpile, 0)
	for rows.Next() {
		s, err := scanStockpile(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate stockpiles: %w", err)
	}

	return items, nil
}

func (r *StockpilesRepository) Search(query string) ([]model.Stockpile, error) {
	rows, err := r.db.Query(buildSelect("ORDER BY " + colID))
	if err != nil {
		return nil, fmt.Errorf("search stockpiles: %w", err)
	}
	defer rows.Close()

	needle := strings.ToLower(query)
	items := make([]model.Stockpile, 0)
	for rows.Next() {
		s, err := scanStockpile(rows)
		if err != nil {
			return nil, fmt.Errorf("search stockpiles: %w", err)
		}
		if strings.Contains(strings.ToLower(s.Name), needle) ||
			strings.Contains(strings.ToLower(s.Dimension), needle) {
			items = append(items, s)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate stockpiles for search: %w", err)
	}
	return items, nil
}

var ErrNoUpdateFields = errors.New("stockpiles: no fields to update")

func (r *StockpilesRepository) Update(id int64, in model.UpdateStockpileInput) (bool, error) {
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

	if len(sets) == 0 {
		return false, ErrNoUpdateFields
	}

	sets = append(sets, colUpdatedAt+" = ?")
	args = append(args, formatTime(time.Now()))

	query := "UPDATE stockpiles SET " + strings.Join(sets, ", ") + " WHERE id = ?"
	args = append(args, id)

	res, err := r.db.Exec(query, args...)
	if err != nil {
		return false, fmt.Errorf("update stockpile %d: %w", id, err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("update stockpile %d rows affected: %w", id, err)
	}

	return n > 0, nil
}

func (r *StockpilesRepository) Touch(id int64) error {
	const query = `UPDATE stockpiles SET ` + colUpdatedAt + ` = ? WHERE id = ?`

	if _, err := r.db.Exec(query, formatTime(time.Now()), id); err != nil {
		return fmt.Errorf("touch stockpile %d: %w", id, err)
	}
	return nil
}

func (r *StockpilesRepository) Delete(id int64) error {
	const query = `DELETE FROM stockpiles WHERE id = ?`

	res, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete stockpile %d: %w", id, err)
	}

	if _, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("delete stockpile %d rows affected: %w", id, err)
	}

	return nil
}

func buildSelect(tail string) string {
	const from = "FROM stockpiles"
	cols := append([]string{
		colID, colName, colDimension, colIconName, colX, colY, colZ, colUpdatedAt,
	}, itemCountExpr(), itemTypeCountExpr())
	if tail == "" {
		return "SELECT " + join(cols) + " " + from
	}
	return "SELECT " + join(cols) + " " + from + " " + tail
}

func itemCountExpr() string {
	return "(" +
		"SELECT COALESCE(SUM(r." + colItemCount + "), 0) " +
		"FROM stockpile_resources r WHERE r.stockpile_id = stockpiles.id" +
		") AS " + colItemCount
}

func itemTypeCountExpr() string {
	return "(" +
		"SELECT COALESCE(COUNT(DISTINCT r." + colItemID + "), 0) " +
		"FROM stockpile_resources r WHERE r.stockpile_id = stockpiles.id" +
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
