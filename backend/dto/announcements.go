package dto

type AnnouncementDTO struct {
	ID             int64   `json:"id"`
	MarkdownFileID int64   `json:"markdown_file_id"`
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	Content        *string `json:"content,omitempty"`
}

type CreateAnnouncementInputDTO struct {
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	MarkdownFileID *int64  `json:"markdown_file_id"`
	Content        *string `json:"content"`
}

type UpdateAnnouncementInputDTO struct {
	Title          *string `json:"title"`
	Description    *string `json:"description"`
	MarkdownFileID *int64  `json:"markdown_file_id"`
	Content        *string `json:"content"`
}
