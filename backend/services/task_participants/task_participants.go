package task_participants

import (
	"errors"
	"fmt"

	model "backend/model/task_participants"
	repo "backend/repository/task_participants"
	svctasks "backend/services/tasks"
)

var (
	ErrNotFound     = errors.New("task_participants: not found")
	ErrInvalidInput = errors.New("task_participants: invalid input")
)

type TaskParticipantsService struct {
	repo  *repo.TaskParticipantsRepository
	tasks *svctasks.TasksService
}

func New(r *repo.TaskParticipantsRepository, tasks *svctasks.TasksService) *TaskParticipantsService {
	return &TaskParticipantsService{repo: r, tasks: tasks}
}

func (s *TaskParticipantsService) ensureTaskExists(taskID int64) error {
	if _, err := s.tasks.GetByID(taskID); err != nil {
		if errors.Is(err, svctasks.ErrNotFound) {
			return fmt.Errorf("%w: unknown task %d", ErrNotFound, taskID)
		}
		return fmt.Errorf("check task %d: %w", taskID, err)
	}
	return nil
}

func (s *TaskParticipantsService) Count(taskID int64) (int64, error) {
	if err := s.ensureTaskExists(taskID); err != nil {
		return 0, err
	}
	return s.repo.CountByTask(taskID)
}

func (s *TaskParticipantsService) IsParticipant(taskID, userID int64) (bool, error) {
	if userID < 1 {
		return false, fmt.Errorf("%w: invalid user", ErrInvalidInput)
	}
	if err := s.ensureTaskExists(taskID); err != nil {
		return false, err
	}
	return s.repo.IsParticipant(taskID, userID)
}

func (s *TaskParticipantsService) Join(taskID, userID int64) error {
	if userID < 1 {
		return fmt.Errorf("%w: invalid user", ErrInvalidInput)
	}
	if err := s.ensureTaskExists(taskID); err != nil {
		return err
	}
	return s.repo.Add(model.Participant{TaskID: taskID, UserID: userID})
}

func (s *TaskParticipantsService) Leave(taskID, userID int64) error {
	if userID < 1 {
		return fmt.Errorf("%w: invalid user", ErrInvalidInput)
	}
	if err := s.ensureTaskExists(taskID); err != nil {
		return err
	}
	return s.repo.Remove(taskID, userID)
}
