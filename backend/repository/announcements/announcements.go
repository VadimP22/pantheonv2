package announcements

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"

	model "backend/model/announcements"
	markrepo "backend/repository/markdown_files"
)

const (
	colID             = "id"
	colMarkdownFileID = "markdown_file_id"
	colTitle          = "title"
	colDescription    = "description"
)

var listColumns = []string{
	colID, colMarkdownFileID, colTitle, colDescription,
}

var (
	ErrNoUpdateFields       = errors.New("announcements: no fields to update")
	ErrMarkdownFileNotFound = errors.New("announcements: markdown file not found")
)

type AnnouncementRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *AnnouncementRepository {
	if err := markrepo.ConfigureSQLiteConcurrency(db); err != nil {
		log.Printf("configure sqlite concurrency: %v", err)
	}
	return &AnnouncementRepository{db: db}
}

func (r *AnnouncementRepository) WithTx(fn func(*sql.Tx) error) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin announcements transaction: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit announcements transaction: %w", err)
	}
	committed = true
	return nil
}

func (r *AnnouncementRepository) Create(in model.CreateAnnouncementInput) (int64, error) {
	var id int64
	err := markrepo.WithWriteLock(func() error {
		return r.WithTx(func(tx *sql.Tx) error {
			createdID, err := r.CreateTx(tx, in)
			if err != nil {
				return err
			}
			id = createdID
			return nil
		})
	})
	return id, err
}

func (r *AnnouncementRepository) CreateTx(tx *sql.Tx, in model.CreateAnnouncementInput) (int64, error) {
	query := "INSERT INTO announcements (" + colMarkdownFileID + ", " + colTitle + ", " + colDescription + ") SELECT ?, ?, ? WHERE EXISTS (SELECT 1 FROM markdown_files WHERE " + colID + " = ?)"

	res, err := tx.Exec(query, in.MarkdownFileID, in.Title, in.Description, in.MarkdownFileID)
	if err != nil {
		return 0, fmt.Errorf("insert announcement: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("insert announcement rows affected: %w", err)
	}
	if n == 0 {
		return 0, fmt.Errorf("%w: %d", ErrMarkdownFileNotFound, in.MarkdownFileID)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("insert announcement last insert id: %w", err)
	}
	return id, nil
}

func (r *AnnouncementRepository) GetByID(id int64) (*model.Announcement, error) {
	a, err := scanAnnouncement(r.db.QueryRow(buildSelect("WHERE "+colID+" = ?"), id))
	if err != nil {
		return nil, fmt.Errorf("get announcement by id %d: %w", id, err)
	}
	return &a, nil
}

func (r *AnnouncementRepository) GetByIDTx(tx *sql.Tx, id int64) (*model.Announcement, error) {
	a, err := scanAnnouncement(tx.QueryRow(buildSelect("WHERE "+colID+" = ?"), id))
	if err != nil {
		return nil, fmt.Errorf("get announcement by id %d: %w", id, err)
	}
	return &a, nil
}

func (r *AnnouncementRepository) List() ([]model.Announcement, error) {
	rows, err := r.db.Query(buildSelect("ORDER BY " + colID))
	if err != nil {
		return nil, fmt.Errorf("list announcements: %w", err)
	}
	defer rows.Close()

	items := make([]model.Announcement, 0)
	for rows.Next() {
		a, err := scanAnnouncement(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate announcements: %w", err)
	}
	return items, nil
}

func (r *AnnouncementRepository) Update(id int64, in model.UpdateAnnouncementInput) (bool, error) {
	var updated bool
	err := markrepo.WithWriteLock(func() error {
		return r.WithTx(func(tx *sql.Tx) error {
			ok, err := r.UpdateTx(tx, id, in)
			if err != nil {
				return err
			}
			updated = ok
			return nil
		})
	})
	return updated, err
}

func (r *AnnouncementRepository) UpdateTx(tx *sql.Tx, id int64, in model.UpdateAnnouncementInput) (bool, error) {
	sets := make([]string, 0, 3)
	args := make([]any, 0, 5)
	var markdownID *int64

	if in.Title != nil {
		sets = append(sets, colTitle+" = ?")
		args = append(args, *in.Title)
	}
	if in.Description != nil {
		sets = append(sets, colDescription+" = ?")
		args = append(args, *in.Description)
	}
	if in.MarkdownFileID != nil {
		mid := *in.MarkdownFileID
		markdownID = &mid
		sets = append(sets, colMarkdownFileID+" = ?")
		args = append(args, mid)
	}

	if len(sets) == 0 {
		return false, ErrNoUpdateFields
	}

	query := "UPDATE announcements SET " + strings.Join(sets, ", ") + " WHERE " + colID + " = ?"
	args = append(args, id)
	if markdownID != nil {
		query += " AND EXISTS (SELECT 1 FROM markdown_files WHERE " + colID + " = ?)"
		args = append(args, *markdownID)
	}

	res, err := tx.Exec(query, args...)
	if err != nil {
		return false, fmt.Errorf("update announcement %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("update announcement %d rows affected: %w", id, err)
	}
	if n > 0 {
		return true, nil
	}
	if markdownID != nil {
		var announcementExists bool
		if err := tx.QueryRow(
			"SELECT EXISTS(SELECT 1 FROM announcements WHERE "+colID+" = ?)", id,
		).Scan(&announcementExists); err != nil {
			return false, fmt.Errorf("check announcement %d: %w", id, err)
		}
		if !announcementExists {
			return false, nil
		}
		var markdownExists bool
		if err := tx.QueryRow(
			"SELECT EXISTS(SELECT 1 FROM markdown_files WHERE "+colID+" = ?)", *markdownID,
		).Scan(&markdownExists); err != nil {
			return false, fmt.Errorf("check markdown file %d: %w", *markdownID, err)
		}
		if !markdownExists {
			return false, fmt.Errorf("%w: %d", ErrMarkdownFileNotFound, *markdownID)
		}
	}
	return false, nil
}

func (r *AnnouncementRepository) Delete(id int64) (bool, error) {
	var deleted bool
	err := markrepo.WithWriteLock(func() error {
		res, err := r.db.Exec("DELETE FROM announcements WHERE "+colID+" = ?", id)
		if err != nil {
			return fmt.Errorf("delete announcement %d: %w", id, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("delete announcement %d rows affected: %w", id, err)
		}
		deleted = n > 0
		return nil
	})
	return deleted, err
}

func buildSelect(tail string) string {
	base := "SELECT " + strings.Join(listColumns, ", ") + " FROM announcements"
	if tail == "" {
		return base
	}
	return base + " " + tail
}

func scanAnnouncement(scanner interface{ Scan(dest ...any) error }) (model.Announcement, error) {
	var a model.Announcement
	if err := scanner.Scan(&a.ID, &a.MarkdownFileID, &a.Title, &a.Description); err != nil {
		return model.Announcement{}, fmt.Errorf("scan announcement: %w", err)
	}
	return a, nil
}
