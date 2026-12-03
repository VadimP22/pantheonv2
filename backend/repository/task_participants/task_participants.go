// Package task_participants предоставляет доступ к данным таблицы task_participants.
package task_participants

import (
	"database/sql"
	"fmt"

	model "backend/model/task_participants"
)

// Имена колонок таблицы task_participants, используемые в запросах.
const (
	colID     = "id"
	colTaskID = "task_id"
	colUserID = "user_id"
)

// TaskParticipantsRepository обеспечивает операции над таблицей task_participants.
type TaskParticipantsRepository struct {
	db *sql.DB
}

// New возвращает новый TaskParticipantsRepository, работающий через предоставленное
// соединение с БД.
func New(db *sql.DB) *TaskParticipantsRepository {
	return &TaskParticipantsRepository{db: db}
}

// CountByTask возвращает число участников задачи taskID.
func (r *TaskParticipantsRepository) CountByTask(taskID int64) (int64, error) {
	const query = `SELECT COUNT(*) FROM task_participants WHERE ` + colTaskID + ` = ?`

	var n int64
	if err := r.db.QueryRow(query, taskID).Scan(&n); err != nil {
		return 0, fmt.Errorf("count participants: %w", err)
	}
	return n, nil
}

// IsParticipant сообщает, участвует ли пользователь userID в задаче taskID.
func (r *TaskParticipantsRepository) IsParticipant(taskID, userID int64) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM task_participants WHERE ` + colTaskID + ` = ? AND ` + colUserID + ` = ?)`

	var ok bool
	if err := r.db.QueryRow(query, taskID, userID).Scan(&ok); err != nil {
		return false, fmt.Errorf("check participant: %w", err)
	}
	return ok, nil
}

// Add добавляет участника p. Повторная вставка существующей пары не считается
// ошибкой: конфликт уникального индекса подавляется точечно (ON CONFLICT),
// остальные нарушения ограничений (NOT NULL, FK) остаются ошибками.
func (r *TaskParticipantsRepository) Add(p model.Participant) error {
	const query = `INSERT INTO task_participants (` + colTaskID + `, ` + colUserID + `) VALUES (?, ?)` +
		` ON CONFLICT (` + colTaskID + `, ` + colUserID + `) DO NOTHING`

	if _, err := r.db.Exec(query, p.TaskID, p.UserID); err != nil {
		return fmt.Errorf("add participant: %w", err)
	}
	return nil
}

// Remove удаляет участника (taskID, userID). Удаление несуществующей пары
// не считается ошибкой (idempotent).
func (r *TaskParticipantsRepository) Remove(taskID, userID int64) error {
	const query = `DELETE FROM task_participants WHERE ` + colTaskID + ` = ? AND ` + colUserID + ` = ?`

	if _, err := r.db.Exec(query, taskID, userID); err != nil {
		return fmt.Errorf("remove participant: %w", err)
	}
	return nil
}
