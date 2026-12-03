// Package announcements описывает модель данных для объявлений.
package announcements

// Announcement — сущность «объявление».
type Announcement struct {
	ID             int64
	MarkdownFileID int64
	Title          string
	Description    string
}

// CreateAnnouncementInput — входные данные для создания объявления.
type CreateAnnouncementInput struct {
	Title          string
	Description    string
	MarkdownFileID int64
}

// UpdateAnnouncementInput — входные данные для обновления объявления.
// nil-поле означает «не изменять»; не nil — присвоить новое значение.
type UpdateAnnouncementInput struct {
	Title          *string
	Description    *string
	MarkdownFileID *int64
}
