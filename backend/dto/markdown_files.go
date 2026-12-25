package dto

type MarkdownFileDTO struct {
	ID      int64  `json:"id"`
	Content string `json:"content"`
}

type CreateMarkdownFileInputDTO struct {
	Content *string `json:"content"`
}

type UpdateMarkdownFileInputDTO struct {
	Content *string `json:"content"`
}
