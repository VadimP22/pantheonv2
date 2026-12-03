package dto

// MarkdownFileDTO — markdown-файл в ответах API: идентификатор и содержимое.
type MarkdownFileDTO struct {
	ID      int64  `json:"id"`
	Content string `json:"content"`
}

// CreateMarkdownFileInputDTO — тело запроса POST /api/markdownfiles.
type CreateMarkdownFileInputDTO struct {
	Content string `json:"content"`
}

// UpdateMarkdownFileInputDTO — тело запроса PUT /api/markdownfiles/{id}.
type UpdateMarkdownFileInputDTO struct {
	Content string `json:"content"`
}
