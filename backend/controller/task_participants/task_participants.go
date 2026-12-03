// Package task_participants реализует HTTP-контроллер участников задач.
// Контроллер — единственное место, где модель преобразуется в DTO (и наоборот).
package task_participants

import (
	"errors"
	"net/http"

	"backend/dto"
	"backend/lib"
	svc "backend/services/task_participants"
)

// Паттерны маршрутов контроллера со служебным префиксом /api.
const (
	taskParticipantsCountPattern = "GET /api/tasks/{id}/participants/count"
	taskParticipantsMePattern    = "GET /api/tasks/{id}/participants/me"
	taskParticipantsJoinPattern  = "POST /api/tasks/{id}/participants"
	taskParticipantsLeavePattern = "DELETE /api/tasks/{id}/participants"
)

// TaskParticipantsController обрабатывает HTTP-запросы участия в задачах.
type TaskParticipantsController struct {
	svc *svc.TaskParticipantsService
}

// New возвращает новый TaskParticipantsController поверх предоставленного сервиса.
func New(s *svc.TaskParticipantsService) *TaskParticipantsController {
	return &TaskParticipantsController{svc: s}
}

// Register регистрирует маршруты контроллера на переданном mux.
func (c *TaskParticipantsController) Register(mux *http.ServeMux) {
	mux.HandleFunc(taskParticipantsCountPattern, c.handleCount)
	mux.HandleFunc(taskParticipantsMePattern, c.handleMe)
	mux.HandleFunc(taskParticipantsJoinPattern, c.handleJoin)
	mux.HandleFunc(taskParticipantsLeavePattern, c.handleLeave)
}

// handleCount обрабатывает GET /api/tasks/{id}/participants/count.
func (c *TaskParticipantsController) handleCount(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}

	n, err := c.svc.Count(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, dto.ParticipantCountDTO{Count: n})
}

// handleMe обрабатывает GET /api/tasks/{id}/participants/me.
func (c *TaskParticipantsController) handleMe(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}

	user, ok := lib.UserFromContext(r.Context())
	if !ok {
		lib.WriteError(w, http.StatusUnauthorized, errors.New("не авторизован"))
		return
	}

	is, err := c.svc.IsParticipant(id, user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, dto.ParticipantStatusDTO{IsParticipant: is})
}

// handleJoin обрабатывает POST /api/tasks/{id}/participants — текущий пользователь вступает.
func (c *TaskParticipantsController) handleJoin(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}

	user, ok := lib.UserFromContext(r.Context())
	if !ok {
		lib.WriteError(w, http.StatusUnauthorized, errors.New("не авторизован"))
		return
	}

	if err := c.svc.Join(id, user.ID); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleLeave обрабатывает DELETE /api/tasks/{id}/participants — текущий пользователь выходит.
func (c *TaskParticipantsController) handleLeave(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}

	user, ok := lib.UserFromContext(r.Context())
	if !ok {
		lib.WriteError(w, http.StatusUnauthorized, errors.New("не авторизован"))
		return
	}

	if err := c.svc.Leave(id, user.ID); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// writeServiceError сопоставляет ошибки сервиса с HTTP-статусами.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svc.ErrNotFound):
		lib.WriteError(w, http.StatusNotFound, err)
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, err)
	default:
		lib.WriteError(w, http.StatusInternalServerError, err)
	}
}
