// Package announcements предоставляет доступ к данным таблицы announcements.
package announcements

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	model "backend/model/announcements"
)

// Имена колонок таблицы announcements, используемые в запросах.
const (
	colID             = "id"
	colMarkdownFileID = "markdown_file_id"
	colTitle          = "title"
	colDescription    = "description"
)

// listColumns перечисляет колонки, сканируемые при чтении записи.
var listColumns = []string{
	colID, colMarkdownFileID, colTitle, colDescription,
}

// ErrNoUpdateFields возвращается, когда в input нет ни одного не-nil поля,
// поэтому обновлять нечего.
var ErrNoUpdateFields = errors.New("announcements: no fields to update")

// AnnouncementRepository обеспечивает операции над таблицей announcements.
type AnnouncementRepository struct {
	db *sql.DB
}

// New возвращает новый AnnouncementRepository, работающий через предоставленное
// соединение с БД.
func New(db *sql.DB) *AnnouncementRepository {
	return &AnnouncementRepository{db: db}
}

// Create вставляет объявление и возвращает присвоенный id.
func (r *AnnouncementRepository) Create(in model.CreateAnnouncementInput) (int64, error) {
	query := "INSERT INTO announcements (" + colMarkdownFileID + ", " + colTitle + ", " + colDescription + ") VALUES (?, ?, ?) RETURNING " + colID

	var id int64
	if err := r.db.QueryRow(query, in.MarkdownFileID, in.Title, in.Description).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert announcement: %w", err)
	}
	return id, nil
}

// GetByID возвращает объявление по идентификатору.
// Если запись не найдена, возвращается ошибка, оборачивающая sql.ErrNoRows.
func (r *AnnouncementRepository) GetByID(id int64) (*model.Announcement, error) {
	a, err := scanAnnouncement(r.db.QueryRow(buildSelect("WHERE "+colID+" = ?"), id))
	if err != nil {
		return nil, fmt.Errorf("get announcement by id %d: %w", id, err)
	}
	return &a, nil
}

// List возвращает все объявления, упорядоченные по id.
// При пустой таблице возвращается пустой не-nil слайс.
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

// Update обновляет у записи id только те поля input, которые не nil.
// Возвращает true, если запись существовала и была изменена, false — если записи
// не было. Если в input нет ни одного не-nil поля, возвращается ErrNoUpdateFields.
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

// Delete жёстко удаляет объявление по идентификатору.
// Возвращает false, если запись с таким id не найдена.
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

// buildSelect собирает SELECT-запрос со списком всех колонок и опциональным
// хвостом (WHERE/ORDER BY).
func buildSelect(tail string) string {
	base := "SELECT " + strings.Join(listColumns, ", ") + " FROM announcements"
	if tail == "" {
		return base
	}
	return base + " " + tail
}

// scanAnnouncement читает одну строку выборки announcements.
func scanAnnouncement(scanner interface{ Scan(dest ...any) error }) (model.Announcement, error) {
	var a model.Announcement
	if err := scanner.Scan(&a.ID, &a.MarkdownFileID, &a.Title, &a.Description); err != nil {
		return model.Announcement{}, fmt.Errorf("scan announcement: %w", err)
	}
	return a, nil
}
