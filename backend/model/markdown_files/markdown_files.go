package markdown_files

type MarkdownFile struct {
	ID       int64
	FileHash string
	Content  string
}

type CreateMarkdownFileInput struct {
	Content string
}

type UpdateMarkdownFileInput struct {
	Content string
}
