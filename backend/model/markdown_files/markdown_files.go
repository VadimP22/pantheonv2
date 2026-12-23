package markdown_files

const MaxContentBytes = 1 << 20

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
