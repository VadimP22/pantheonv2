package task_participants

import (
	"database/sql"
	"fmt"

	model "backend/model/task_participants"
)

const (
	colID     = "id"
	colTaskID = "task_id"
	colUserID = "user_id"
)

type TaskParticipantsRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *TaskParticipantsRepository {
	return &TaskParticipantsRepository{db: db}
}

func (r *TaskParticipantsRepository) CountByTask(taskID int64) (int64, error) {
	const query = `SELECT COUNT(*) FROM task_participants WHERE ` + colTaskID + ` = ?`

	var n int64
	if err := r.db.QueryRow(query, taskID).Scan(&n); err != nil {
		return 0, fmt.Errorf("count participants: %w", err)
	}
	return n, nil
}

func (r *TaskParticipantsRepository) IsParticipant(taskID, userID int64) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM task_participants WHERE ` + colTaskID + ` = ? AND ` + colUserID + ` = ?)`

	var ok bool
	if err := r.db.QueryRow(query, taskID, userID).Scan(&ok); err != nil {
		return false, fmt.Errorf("check participant: %w", err)
	}
	return ok, nil
}

func (r *TaskParticipantsRepository) Add(p model.Participant) error {
	const query = `INSERT INTO task_participants (` + colTaskID + `, ` + colUserID + `) VALUES (?, ?)` +
		` ON CONFLICT (` + colTaskID + `, ` + colUserID + `) DO NOTHING`

	if _, err := r.db.Exec(query, p.TaskID, p.UserID); err != nil {
		return fmt.Errorf("add participant: %w", err)
	}
	return nil
}

func (r *TaskParticipantsRepository) Remove(taskID, userID int64) error {
	const query = `DELETE FROM task_participants WHERE ` + colTaskID + ` = ? AND ` + colUserID + ` = ?`

	if _, err := r.db.Exec(query, taskID, userID); err != nil {
		return fmt.Errorf("remove participant: %w", err)
	}
	return nil
}
