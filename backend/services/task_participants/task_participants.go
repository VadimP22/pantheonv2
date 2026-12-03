// Package task_participants реализует сервисный слой для участников задач.
package task_participants

import (
	"errors"
	"fmt"

	model "backend/model/task_participants"
	repo "backend/repository/task_participants"
	svctasks "backend/services/tasks"
)

// Ошибки уровня сервиса.
var (
	// ErrNotFound возвращается, когда задача не найдена.
	ErrNotFound = errors.New("task_participants: not found")
	// ErrInvalidInput возвращается при невалидных данных.
	ErrInvalidInput = errors.New("task_participants: invalid input")
)

// TaskParticipantsService обеспечивает операции участия в задачах.
type TaskParticipantsService struct {
	repo  *repo.TaskParticipantsRepository
	tasks *svctasks.TasksService
}

// New возвращает новый TaskParticipantsService поверх репозитория и сервиса задач.
func New(r *repo.TaskParticipantsRepository, tasks *svctasks.TasksService) *TaskParticipantsService {
	return &TaskParticipantsService{repo: r, tasks: tasks}
}

// ensureTaskExists проверяет, что задача taskID существует и не удалена.
func (s *TaskParticipantsService) ensureTaskExists(taskID int64) error {
	if _, err := s.tasks.GetByID(taskID); err != nil {
		if errors.Is(err, svctasks.ErrNotFound) {
			return fmt.Errorf("%w: unknown task %d", ErrNotFound, taskID)
		}
		return fmt.Errorf("check task %d: %w", taskID, err)
	}
	return nil
}

// Count возвращает число участников задачи.
func (s *TaskParticipantsService) Count(taskID int64) (int64, error) {
	if err := s.ensureTaskExists(taskID); err != nil {
		return 0, err
	}
	return s.repo.CountByTask(taskID)
}

// IsParticipant сообщает, участвует ли пользователь в задаче.
func (s *TaskParticipantsService) IsParticipant(taskID, userID int64) (bool, error) {
	if userID < 1 {
		return false, fmt.Errorf("%w: invalid user", ErrInvalidInput)
	}
	if err := s.ensureTaskExists(taskID); err != nil {
		return false, err
	}
	return s.repo.IsParticipant(taskID, userID)
}

// Join добавляет пользователя в участники задачи.
func (s *TaskParticipantsService) Join(taskID, userID int64) error {
	if userID < 1 {
		return fmt.Errorf("%w: invalid user", ErrInvalidInput)
	}
	if err := s.ensureTaskExists(taskID); err != nil {
		return err
	}
	return s.repo.Add(model.Participant{TaskID: taskID, UserID: userID})
}

// Leave убирает пользователя из участников задачи.
func (s *TaskParticipantsService) Leave(taskID, userID int64) error {
	if userID < 1 {
		return fmt.Errorf("%w: invalid user", ErrInvalidInput)
	}
	if err := s.ensureTaskExists(taskID); err != nil {
		return err
	}
	return s.repo.Remove(taskID, userID)
}
