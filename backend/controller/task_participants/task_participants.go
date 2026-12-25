package task_participants

import (
	"errors"
	"net/http"

	"backend/dto"
	"backend/lib"
	svc "backend/services/task_participants"
)

const (
	taskParticipantsCountPattern = "GET /api/tasks/{id}/participants/count"
	taskParticipantsMePattern    = "GET /api/tasks/{id}/participants/me"
	taskParticipantsJoinPattern  = "POST /api/tasks/{id}/participants"
	taskParticipantsLeavePattern = "DELETE /api/tasks/{id}/participants"

	taskNotFoundMessage        = "задача не найдена"
	participantInvalidMessage  = "некорректные данные участника"
	participantConflictMessage = "конфликт при обновлении участников"
	taskInvalidIDMessage       = "некорректный идентификатор"
	unauthorizedMessage        = "не авторизован"
	internalErrorMessage       = "internal error"
)

type taskParticipantsService interface {
	Count(taskID int64) (int64, error)
	IsParticipant(taskID, userID int64) (bool, error)
	Join(taskID, userID int64) error
	Leave(taskID, userID int64) error
}

type TaskParticipantsController struct {
	svc taskParticipantsService
}

func New(s *svc.TaskParticipantsService) *TaskParticipantsController {
	return &TaskParticipantsController{svc: s}
}

func (c *TaskParticipantsController) Register(mux *http.ServeMux) {
	mux.HandleFunc(taskParticipantsCountPattern, c.handleCount)
	mux.HandleFunc(taskParticipantsMePattern, c.handleMe)
	mux.HandleFunc(taskParticipantsJoinPattern, c.handleJoin)
	mux.HandleFunc(taskParticipantsLeavePattern, c.handleLeave)
}

func (c *TaskParticipantsController) handleCount(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(taskInvalidIDMessage))
		return
	}

	n, err := c.svc.Count(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, dto.ParticipantCountDTO{Count: n})
}

func (c *TaskParticipantsController) handleMe(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(taskInvalidIDMessage))
		return
	}

	user, ok := lib.UserFromContext(r.Context())
	if !ok {
		lib.WriteError(w, http.StatusUnauthorized, errors.New(unauthorizedMessage))
		return
	}

	is, err := c.svc.IsParticipant(id, user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, dto.ParticipantStatusDTO{IsParticipant: is})
}

func (c *TaskParticipantsController) handleJoin(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(taskInvalidIDMessage))
		return
	}

	user, ok := lib.UserFromContext(r.Context())
	if !ok {
		lib.WriteError(w, http.StatusUnauthorized, errors.New(unauthorizedMessage))
		return
	}

	if err := c.svc.Join(id, user.ID); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *TaskParticipantsController) handleLeave(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(taskInvalidIDMessage))
		return
	}

	user, ok := lib.UserFromContext(r.Context())
	if !ok {
		lib.WriteError(w, http.StatusUnauthorized, errors.New(unauthorizedMessage))
		return
	}

	if err := c.svc.Leave(id, user.ID); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svc.ErrNotFound):
		lib.WriteError(w, http.StatusNotFound, errors.New(taskNotFoundMessage))
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, errors.New(participantInvalidMessage))
	case errors.Is(err, svc.ErrConflict):
		lib.WriteError(w, http.StatusConflict, errors.New(participantConflictMessage))
	default:
		lib.WriteError(w, http.StatusInternalServerError, errors.New(internalErrorMessage))
	}
}
