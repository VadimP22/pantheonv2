package announcements

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	model "backend/model/announcements"
	markrepo "backend/repository/markdown_files"
)

const (
	colID             = "id"
	colMarkdownFileID = "markdown_file_id"
	colTitle          = "title"
	colDescription    = "description"
	colFileHash       = "file_hash"
	colDeleted        = "deleted"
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
	return &AnnouncementRepository{db: db}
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
	query := "INSERT INTO announcements (" + colMarkdownFileID + ", " + colTitle + ", " + colDescription + ") SELECT ?, ?, ? WHERE EXISTS (SELECT 1 FROM markdown_files WHERE " + colID + " = ? AND " + colDeleted + " = 0)"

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
	a, err := withReadRetry(func() (model.Announcement, error) {
		return scanAnnouncement(r.db.QueryRow(buildSelect("AND "+colID+" = ?"), id))
	})
	if err != nil {
		return nil, fmt.Errorf("get announcement by id %d: %w", id, err)
	}
	return &a, nil
}

func (r *AnnouncementRepository) GetByIDTx(tx *sql.Tx, id int64) (*model.Announcement, error) {
	a, err := scanAnnouncement(tx.QueryRow(buildSelect("AND "+colID+" = ?"), id))
	if err != nil {
		return nil, fmt.Errorf("get announcement by id %d: %w", id, err)
	}
	return &a, nil
}

func (r *AnnouncementRepository) List() ([]model.Announcement, error) {
	items, err := withReadRetry(func() ([]model.Announcement, error) {
		rows, err := r.db.Query(buildSelect("ORDER BY " + colID))
		if err != nil {
			return nil, fmt.Errorf("list announcements: %w", err)
		}
		defer rows.Close()

		list := make([]model.Announcement, 0)
		for rows.Next() {
			a, err := scanAnnouncement(rows)
			if err != nil {
				return nil, err
			}
			list = append(list, a)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("iterate announcements: %w", err)
		}
		return list, nil
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *AnnouncementRepository) Update(id int64, in model.UpdateAnnouncementInput) (bool, error) {
	var updated bool
	err := markrepo.WithWriteLock(func() error {
		return r.WithTx(func(tx *sql.Tx) error {
			updated = false
			ok, _, err := r.UpdateTx(tx, id, in)
			if err != nil {
				return err
			}
			updated = ok
			return nil
		})
	})
	return updated, err
}

func (r *AnnouncementRepository) UpdateTx(tx *sql.Tx, id int64, in model.UpdateAnnouncementInput) (bool, string, error) {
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
		return false, "", ErrNoUpdateFields
	}

	var oldMarkdownID int64
	if markdownID != nil {
		err := tx.QueryRow(
			"SELECT "+colMarkdownFileID+" FROM announcements WHERE "+colID+" = ? AND "+colDeleted+" = 0", id,
		).Scan(&oldMarkdownID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, "", fmt.Errorf("get announcement %d markdown file: %w", id, err)
		}
	}

	query := "UPDATE announcements SET " + strings.Join(sets, ", ") + " WHERE " + colID + " = ? AND " + colDeleted + " = 0"
	args = append(args, id)
	if markdownID != nil {
		query += " AND EXISTS (SELECT 1 FROM markdown_files WHERE " + colID + " = ? AND " + colDeleted + " = 0)"
		args = append(args, *markdownID)
	}

	res, err := tx.Exec(query, args...)
	if err != nil {
		return false, "", fmt.Errorf("update announcement %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, "", fmt.Errorf("update announcement %d rows affected: %w", id, err)
	}
	if n > 0 {
		if markdownID != nil && oldMarkdownID != 0 && oldMarkdownID != *markdownID {
			cleanupHash, _, err := deleteMarkdownRowIfUnreferencedTx(tx, oldMarkdownID)
			if err != nil {
				return false, "", fmt.Errorf("cleanup announcement %d old markdown file: %w", id, err)
			}
			return true, cleanupHash, nil
		}
		return true, "", nil
	}
	if markdownID != nil {
		var announcementExists bool
		if err := tx.QueryRow(
			"SELECT EXISTS(SELECT 1 FROM announcements WHERE "+colID+" = ? AND "+colDeleted+" = 0)", id,
		).Scan(&announcementExists); err != nil {
			return false, "", fmt.Errorf("check announcement %d: %w", id, err)
		}
		if !announcementExists {
			return false, "", nil
		}
		var markdownExists bool
		if err := tx.QueryRow(
			"SELECT EXISTS(SELECT 1 FROM markdown_files WHERE "+colID+" = ? AND "+colDeleted+" = 0)", *markdownID,
		).Scan(&markdownExists); err != nil {
			return false, "", fmt.Errorf("check markdown file %d: %w", *markdownID, err)
		}
		if !markdownExists {
			return false, "", fmt.Errorf("%w: %d", ErrMarkdownFileNotFound, *markdownID)
		}
	}
	return false, "", nil
}

func (r *AnnouncementRepository) DeleteTx(tx *sql.Tx, id int64) (bool, string, error) {
	var markdownID int64
	err := tx.QueryRow(
		"SELECT "+colMarkdownFileID+" FROM announcements WHERE "+colID+" = ? AND "+colDeleted+" = 0", id,
	).Scan(&markdownID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, "", nil
	}
	if err != nil {
		return false, "", fmt.Errorf("get announcement %d markdown file: %w", id, err)
	}
	res, err := tx.Exec("UPDATE announcements SET "+colDeleted+" = 1 WHERE "+colID+" = ? AND "+colDeleted+" = 0", id)
	if err != nil {
		return false, "", fmt.Errorf("delete announcement %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, "", fmt.Errorf("delete announcement %d rows affected: %w", id, err)
	}
	if n == 0 {
		return false, "", nil
	}
	cleanupHash, _, err := deleteMarkdownRowIfUnreferencedTx(tx, markdownID)
	if err != nil {
		return false, "", fmt.Errorf("cleanup announcement %d markdown file: %w", id, err)
	}
	return true, cleanupHash, nil
}

func (r *AnnouncementRepository) Delete(id int64) (bool, error) {
	var deleted bool
	err := markrepo.WithWriteLock(func() error {
		return r.WithTx(func(tx *sql.Tx) error {
			deleted = false
			ok, _, err := r.DeleteTx(tx, id)
			if err != nil {
				return err
			}
			deleted = ok
			return nil
		})
	})
	return deleted, err
}

func buildSelect(tail string) string {
	base := "SELECT " + strings.Join(listColumns, ", ") + " FROM announcements WHERE " + colDeleted + " = 0"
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
