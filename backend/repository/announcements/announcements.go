package announcements

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	model "backend/model/announcements"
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

var ErrNoUpdateFields = errors.New("announcements: no fields to update")

type AnnouncementRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *AnnouncementRepository {
	return &AnnouncementRepository{db: db}
}

func (r *AnnouncementRepository) Create(in model.CreateAnnouncementInput) (int64, error) {
	query := "INSERT INTO announcements (" + colMarkdownFileID + ", " + colTitle + ", " + colDescription + ") VALUES (?, ?, ?) RETURNING " + colID

	var id int64
	if err := r.db.QueryRow(query, in.MarkdownFileID, in.Title, in.Description).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert announcement: %w", err)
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
	sets := make([]string, 0, 3)
	args := make([]any, 0, 4)

	if in.Title != nil {
		sets = append(sets, colTitle+" = ?")
		args = append(args, *in.Title)
	}
	if in.Description != nil {
		sets = append(sets, colDescription+" = ?")
		args = append(args, *in.Description)
	}
	if in.MarkdownFileID != nil {
		sets = append(sets, colMarkdownFileID+" = ?")
		args = append(args, *in.MarkdownFileID)
	}

	if len(sets) == 0 {
		return false, ErrNoUpdateFields
	}

	query := "UPDATE announcements SET " + strings.Join(sets, ", ") + " WHERE " + colID + " = ?"
	args = append(args, id)

	res, err := r.db.Exec(query, args...)
	if err != nil {
		return false, fmt.Errorf("update announcement %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("update announcement %d rows affected: %w", id, err)
	}
	return n > 0, nil
}

func (r *AnnouncementRepository) Delete(id int64) (bool, error) {
	res, err := r.db.Exec("DELETE FROM announcements WHERE "+colID+" = ?", id)
	if err != nil {
		return false, fmt.Errorf("delete announcement %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("delete announcement %d rows affected: %w", id, err)
	}
	return n > 0, nil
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
