// Package task_participants описывает модель данных для участников задач.
package task_participants

// Participant описывает запись таблицы task_participants.
// Модель конвертируется в DTO в контроллере, поэтому JSON-тегов нет.
type Participant struct {
	ID     int64
	TaskID int64
	UserID int64
}
