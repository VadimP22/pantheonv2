// Package markdown_files описывает модель данных для markdown-файлов.
package markdown_files

// MarkdownFile — сущность «markdown-файл»: строка БД вместе с содержимым,
// прочитанным с диска. Конвертация model↔DTO выполняется в контроллере.
type MarkdownFile struct {
	ID       int64
	FileHash string
	Content  string
}

// CreateMarkdownFileInput — входные данные для создания markdown-файла.
type CreateMarkdownFileInput struct {
	Content string
}

// UpdateMarkdownFileInput — входные данные для обновления markdown-файла.
type UpdateMarkdownFileInput struct {
	Content string
}
