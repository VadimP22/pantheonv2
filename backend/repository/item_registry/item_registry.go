package item_registry

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"sync"

	model "backend/model/item_registry"
)

const (
	colID       = "id"
	colLang     = "lang"
	colItemID   = "item_id"
	colItemName = "item_name"
)

var listColumns = []string{
	colID,
	colLang,
	colItemID,
	colItemName,
}

type ItemRegistryRepository struct {
	db                  *sql.DB
	mu                  sync.Mutex
	localizations       []model.ItemLocalization
	localizationsLoaded bool
}

func New(db *sql.DB) *ItemRegistryRepository {
	return &ItemRegistryRepository{db: db}
}

func (r *ItemRegistryRepository) AllLocalizations() ([]model.ItemLocalization, error) {
	query := buildSelect("ORDER BY " + colItemID + ", " + colLang)

	var out []model.ItemLocalization
	called := false
	err := withConn(r.db, func(conn *sql.Conn) error {
		called = true
		rows, err := conn.QueryContext(context.Background(), query)
		if err != nil {
			return fmt.Errorf("list item localizations: %w", err)
		}
		defer rows.Close()

		var items []model.ItemLocalization
		for rows.Next() {
			var m model.ItemLocalization
			if err := rows.Scan(&m.ID, &m.Lang, &m.ItemID, &m.ItemName); err != nil {
				return fmt.Errorf("scan item localization: %w", err)
			}
			items = append(items, m)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate item localizations: %w", err)
		}
		out = items
		return nil
	})
	if err != nil {
		if !called {
			return nil, fmt.Errorf("list item localizations: %w", err)
		}
		return nil, err
	}
	return out, nil
}

func (r *ItemRegistryRepository) GetByItemID(lang, itemID string) (*model.ItemLocalization, error) {
	query := buildSelect("WHERE " + colLang + " = ? AND " + colItemID + " = ?")

	var rec model.ItemLocalization
	err := withConn(r.db, func(conn *sql.Conn) error {
		return conn.QueryRowContext(context.Background(), query, lang, itemID).Scan(&rec.ID, &rec.Lang, &rec.ItemID, &rec.ItemName)
	})
	if err != nil {
		return nil, fmt.Errorf("get item localization lang=%q item=%q: %w", lang, itemID, err)
	}

	return &rec, nil
}

func (r *ItemRegistryRepository) ExistsByItemID(itemID string) (bool, error) {
	const query = `SELECT EXISTS (SELECT 1 FROM item_localizations WHERE item_id = ?)`

	var exists bool
	err := withConn(r.db, func(conn *sql.Conn) error {
		return conn.QueryRowContext(context.Background(), query, itemID).Scan(&exists)
	})
	if err != nil {
		return false, fmt.Errorf("check item exists item=%q: %w", itemID, err)
	}
	return exists, nil
}

func (r *ItemRegistryRepository) LocalizationsSnapshot() ([]model.ItemLocalization, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.localizationsLoaded {
		items, err := r.AllLocalizations()
		if err != nil {
			return nil, err
		}
		r.localizations = items
		r.localizationsLoaded = true
	}
	return slices.Clone(r.localizations), nil
}

func (r *ItemRegistryRepository) ResetLocalizationsSnapshot() {
	r.mu.Lock()
	r.localizations = nil
	r.localizationsLoaded = false
	r.mu.Unlock()
}

func buildSelect(tail string) string {
	const from = "FROM item_localizations"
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
