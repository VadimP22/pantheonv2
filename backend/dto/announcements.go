package dto

// AnnouncementDTO — объявление в ответах API.
type AnnouncementDTO struct {
	ID             int64  `json:"id"`
	MarkdownFileID int64  `json:"markdown_file_id"`
	Title          string `json:"title"`
	Description    string `json:"description"`
}

// CreateAnnouncementInputDTO — тело запроса POST /api/announcements.
type CreateAnnouncementInputDTO struct {
	Title          string `json:"title"`
	Description    string `json:"description"`
	MarkdownFileID int64  `json:"markdown_file_id"`
}

// UpdateAnnouncementInputDTO — тело запроса PUT /api/announcements/{id}.
// nil-поля означают «не изменять».
type UpdateAnnouncementInputDTO struct {
	Title          *string `json:"title"`
	Description    *string `json:"description"`
	MarkdownFileID *int64  `json:"markdown_file_id"`
}
