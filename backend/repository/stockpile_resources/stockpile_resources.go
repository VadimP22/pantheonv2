package stockpile_resources

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	model "backend/model/stockpile_resources"
)

const (
	colID          = "id"
	colStockpileID = "stockpile_id"
	colItemID      = "item_id"
	colItemCount   = "item_count"
	colDeleted     = "deleted"

	queryCheckStockpile = `SELECT 1 FROM stockpiles WHERE id = ? AND deleted = 0`
	queryCheckItem      = `SELECT EXISTS (SELECT 1 FROM item_localizations WHERE item_id = ?)`
	queryUpsertResource = `INSERT INTO stockpile_resources (stockpile_id, item_id, item_count)
		VALUES (?, ?, ?)
		ON CONFLICT(stockpile_id, item_id) WHERE deleted = 0 DO UPDATE
		SET item_count = stockpile_resources.item_count + excluded.item_count
		WHERE stockpile_resources.item_count <= ?
		RETURNING id, stockpile_id, item_id, item_count`
	queryTouchStockpile = `UPDATE stockpiles SET updated_at = ? WHERE id = ? AND deleted = 0`
)

var (
	ErrNotFound     = errors.New("stockpile_resources: not found")
	ErrInvalidInput = errors.New("stockpile_resources: invalid input")
	ErrInsufficient = errors.New("stockpile_resources: insufficient amount")
)

var listColumns = []string{
	colID,
	colStockpileID,
	colItemID,
	colItemCount,
}

type StockpileResourcesRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *StockpileResourcesRepository {
	return &StockpileResourcesRepository{db: db}
}

func (r *StockpileResourcesRepository) Create(rec *model.StockpileResource) error {
	const query = `INSERT INTO stockpile_resources (stockpile_id, item_id, item_count)
		VALUES (?, ?, ?)`

	if rec.StockpileID < 1 {
		return fmt.Errorf("%w: stockpile id must be positive", ErrInvalidInput)
	}
	if strings.TrimSpace(rec.ItemID) == "" {
		return fmt.Errorf("%w: item id is required", ErrInvalidInput)
	}
	if rec.ItemCount < 1 || rec.ItemCount > model.MaxResourceCount {
		return fmt.Errorf("%w: count out of range", ErrInvalidInput)
	}

	var id int64
	err := withTx(r.db, func(conn *sql.Conn) error {
		res, err := conn.ExecContext(context.Background(), query, rec.StockpileID, rec.ItemID, rec.ItemCount)
		if err != nil {
			return fmt.Errorf("insert stockpile resource: %w", err)
		}
		id, err = res.LastInsertId()
		if err != nil {
			return fmt.Errorf("get stockpile resource last insert id: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	rec.ID = id
	return nil
}

func (r *StockpileResourcesRepository) GetByID(id int64) (*model.StockpileResource, error) {
	query := buildSelect("AND " + colID + " = ?")

	var rec model.StockpileResource
	err := withConn(r.db, func(conn *sql.Conn) error {
		if err := conn.QueryRowContext(context.Background(), query, id).Scan(&rec.ID, &rec.StockpileID, &rec.ItemID, &rec.ItemCount); err != nil {
			return fmt.Errorf("get stockpile resource by id %d: %w", id, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *StockpileResourcesRepository) GetByStockpileAndItem(stockpileID int64, itemID string) (*model.StockpileResource, error) {
	query := buildSelect("AND " + colStockpileID + " = ? AND " + colItemID + " = ?")

	var rec model.StockpileResource
	err := withConn(r.db, func(conn *sql.Conn) error {
		if err := conn.QueryRowContext(context.Background(), query, stockpileID, itemID).Scan(&rec.ID, &rec.StockpileID, &rec.ItemID, &rec.ItemCount); err != nil {
			return fmt.Errorf("get stockpile resource stockpile=%d item=%q: %w", stockpileID, itemID, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *StockpileResourcesRepository) ListByStockpile(stockpileID int64) ([]model.StockpileResource, error) {
	query := buildSelect("AND " + colStockpileID + " = ? ORDER BY " + colID)

	var out []model.StockpileResource
	err := withConn(r.db, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(context.Background(), query, stockpileID)
		if err != nil {
			return fmt.Errorf("list stockpile resources: %w", err)
		}
		items := make([]model.StockpileResource, 0)
		for rows.Next() {
			var rec model.StockpileResource
			if err := rows.Scan(&rec.ID, &rec.StockpileID, &rec.ItemID, &rec.ItemCount); err != nil {
				rows.Close()
				return fmt.Errorf("scan stockpile resource: %w", err)
			}
			items = append(items, rec)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return fmt.Errorf("iterate stockpile resources: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

var ErrNoUpdateFields = errors.New("stockpile_resources: no fields to update")

func (r *StockpileResourcesRepository) Update(id int64, in model.UpdateStockpileResourceInput) (bool, error) {
	sets := make([]string, 0, 3)
	args := make([]any, 0, 4)

	if in.StockpileID != nil {
		sets = append(sets, colStockpileID+" = ?")
		args = append(args, *in.StockpileID)
	}
	if in.ItemID != nil {
		sets = append(sets, colItemID+" = ?")
		args = append(args, *in.ItemID)
	}
	if in.ItemCount != nil {
		sets = append(sets, colItemCount+" = ?")
		args = append(args, *in.ItemCount)
	}

	if len(sets) == 0 {
		return false, ErrNoUpdateFields
	}
	if in.ItemCount != nil && (*in.ItemCount < 1 || *in.ItemCount > model.MaxResourceCount) {
		return false, fmt.Errorf("%w: count out of range", ErrInvalidInput)
	}

	query := "UPDATE stockpile_resources SET " + strings.Join(sets, ", ") + " WHERE id = ? AND " + colDeleted + " = 0"
	args = append(args, id)

	var updated bool
	err := withTx(r.db, func(conn *sql.Conn) error {
		res, err := conn.ExecContext(context.Background(), query, args...)
		if err != nil {
			return fmt.Errorf("update stockpile resource %d: %w", id, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("update stockpile resource %d rows affected: %w", id, err)
		}
		updated = n > 0
		return nil
	})
	if err != nil {
		return false, err
	}
	return updated, nil
}

func (r *StockpileResourcesRepository) Delete(id int64) error {
	const query = `UPDATE stockpile_resources SET deleted = 1 WHERE id = ? AND deleted = 0`

	return withTx(r.db, func(conn *sql.Conn) error {
		res, err := conn.ExecContext(context.Background(), query, id)
		if err != nil {
			return fmt.Errorf("delete stockpile resource %d: %w", id, err)
		}
		if _, err := res.RowsAffected(); err != nil {
			return fmt.Errorf("delete stockpile resource %d rows affected: %w", id, err)
		}
		return nil
	})
}

func validateResourceArgs(stockpileID int64, itemID string, count int64) (string, error) {
	if stockpileID < 1 {
		return "", fmt.Errorf("%w: stockpile id must be positive", ErrInvalidInput)
	}
	trimmed := strings.TrimSpace(itemID)
	if trimmed == "" {
		return "", fmt.Errorf("%w: item id is required", ErrInvalidInput)
	}
	if count < 1 || count > model.MaxResourceCount {
		return "", fmt.Errorf("%w: count out of range", ErrInvalidInput)
	}
	return trimmed, nil
}

func (r *StockpileResourcesRepository) Deposit(stockpileID int64, itemID string, count int64) (model.StockpileResource, error) {
	trimmedItemID, err := validateResourceArgs(stockpileID, itemID, count)
	if err != nil {
		return model.StockpileResource{}, err
	}
	var rec model.StockpileResource
	err = withTx(r.db, func(conn *sql.Conn) error {
		if err := ensureStockpile(conn, stockpileID); err != nil {
			return err
		}
		var exists bool
		if err := conn.QueryRowContext(context.Background(), queryCheckItem, trimmedItemID).Scan(&exists); err != nil {
			return fmt.Errorf("check item %q: %w", trimmedItemID, err)
		}
		if !exists {
			return fmt.Errorf("%w: unknown item %q", ErrInvalidInput, trimmedItemID)
		}
		if err := conn.QueryRowContext(context.Background(), queryUpsertResource, stockpileID, trimmedItemID, count, model.MaxResourceCount-count).Scan(
			&rec.ID, &rec.StockpileID, &rec.ItemID, &rec.ItemCount,
		); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: resource count limit exceeded", ErrInvalidInput)
			}
			return fmt.Errorf("deposit resource: %w", err)
		}
		res, err := conn.ExecContext(context.Background(), queryTouchStockpile, time.Now().UTC().Format(time.RFC3339), stockpileID)
		if err != nil {
			return fmt.Errorf("deposit resource touch stockpile %d: %w", stockpileID, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("deposit resource touch stockpile %d rows affected: %w", stockpileID, err)
		}
		if n == 0 {
			return fmt.Errorf("%w: stockpile %d", ErrNotFound, stockpileID)
		}
		return nil
	})
	if err != nil {
		return model.StockpileResource{}, err
	}
	return rec, nil
}

func (r *StockpileResourcesRepository) Withdraw(stockpileID int64, itemID string, count int64) error {
	trimmedItemID, err := validateResourceArgs(stockpileID, itemID, count)
	if err != nil {
		return err
	}
	return withTx(r.db, func(conn *sql.Conn) error {
		if err := ensureStockpile(conn, stockpileID); err != nil {
			return err
		}
		var id, current int64
		err := conn.QueryRowContext(context.Background(),
			"SELECT id, item_count FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ? AND deleted = 0",
			stockpileID, trimmedItemID,
		).Scan(&id, &current)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: resource %q in stockpile %d", ErrNotFound, trimmedItemID, stockpileID)
			}
			return fmt.Errorf("get stockpile resource stockpile=%d item=%q: %w", stockpileID, trimmedItemID, err)
		}
		if current < count {
			return fmt.Errorf("%w: have %d, requested %d", ErrInsufficient, current, count)
		}
		rest := current - count
		if rest == 0 {
			if _, err := conn.ExecContext(context.Background(), "UPDATE stockpile_resources SET deleted = 1 WHERE id = ? AND deleted = 0", id); err != nil {
				return fmt.Errorf("withdraw resource delete: %w", err)
			}
		} else {
			if _, err := conn.ExecContext(context.Background(), "UPDATE stockpile_resources SET item_count = ? WHERE id = ? AND deleted = 0", rest, id); err != nil {
				return fmt.Errorf("withdraw resource update: %w", err)
			}
		}
		res, err := conn.ExecContext(context.Background(), queryTouchStockpile, time.Now().UTC().Format(time.RFC3339), stockpileID)
		if err != nil {
			return fmt.Errorf("withdraw resource touch stockpile %d: %w", stockpileID, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("withdraw resource touch stockpile %d rows affected: %w", stockpileID, err)
		}
		if n == 0 {
			return fmt.Errorf("%w: stockpile %d", ErrNotFound, stockpileID)
		}
		return nil
	})
}

func ensureStockpile(conn *sql.Conn, stockpileID int64) error {
	var one int
	err := conn.QueryRowContext(context.Background(), queryCheckStockpile, stockpileID).Scan(&one)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("%w: stockpile %d", ErrNotFound, stockpileID)
	default:
		return fmt.Errorf("check stockpile %d: %w", stockpileID, err)
	}
}

func buildSelect(tail string) string {
	const from = "FROM stockpile_resources WHERE " + colDeleted + " = 0"
	if tail == "" {
		return "SELECT " + join(listColumns) + " " + from
	}
	return "SELECT " + join(listColumns) + " " + from + " " + tail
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
