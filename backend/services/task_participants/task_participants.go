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
	ErrConflict     = errors.New("task_participants: conflict")
)

type taskParticipantsRepository interface {
	CountByTask(int64) (int64, error)
	IsParticipant(int64, int64) (bool, error)
	Add(model.Participant) error
	Remove(int64, int64) error
}

type TaskParticipantsService struct {
	repo taskParticipantsRepository
}

func New(r *repo.TaskParticipantsRepository, _ *svctasks.TasksService) *TaskParticipantsService {
	return &TaskParticipantsService{repo: r}
}

func mapTaskError(taskID int64, err error) error {
	if errors.Is(err, repo.ErrTaskNotFound) {
		return fmt.Errorf("%w: unknown task %d", ErrNotFound, taskID)
	}
	if errors.Is(err, repo.ErrConflict) {
		return fmt.Errorf("%w: %w", ErrConflict, err)
	}
	return err
}

func mapUserError(userID int64, err error) error {
	if errors.Is(err, repo.ErrUserNotFound) {
		return fmt.Errorf("%w: unknown user %d", ErrInvalidInput, userID)
	}
	return err
}

func (s *TaskParticipantsService) Count(taskID int64) (int64, error) {
	n, err := s.repo.CountByTask(taskID)
	if err != nil {
		return 0, mapTaskError(taskID, err)
	}
	return n, nil
}

func (s *TaskParticipantsService) IsParticipant(taskID, userID int64) (bool, error) {
	if userID < 1 {
		return false, fmt.Errorf("%w: invalid user", ErrInvalidInput)
	}
	ok, err := s.repo.IsParticipant(taskID, userID)
	if err != nil {
		return false, mapTaskError(taskID, err)
	}
	return ok, nil
}

func (s *TaskParticipantsService) Join(taskID, userID int64) error {
	if userID < 1 {
		return fmt.Errorf("%w: invalid user", ErrInvalidInput)
	}
	err := s.repo.Add(model.Participant{TaskID: taskID, UserID: userID})
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return mapUserError(userID, err)
		}
		return mapTaskError(taskID, err)
	}
	return nil
}

func (s *TaskParticipantsService) Leave(taskID, userID int64) error {
	if userID < 1 {
		return fmt.Errorf("%w: invalid user", ErrInvalidInput)
	}
	err := s.repo.Remove(taskID, userID)
	if err != nil {
		return mapTaskError(taskID, err)
	}
	return nil
}
