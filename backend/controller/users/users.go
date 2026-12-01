// Package users реализует HTTP-контроллер пользователей.
package users

import (
	"errors"
	"net/http"

	"backend/dto"
	"backend/lib"
	svc "backend/services/users"
)

// usersCountPattern — маршрут счётчика пользователей (служебный префикс /api).
const usersCountPattern = "GET /api/users/count"

// UsersController обрабатывает HTTP-запросы пользователей.
type UsersController struct {
	svc *svc.UsersService
}

// New создаёт контроллер пользователей.
func New(s *svc.UsersService) *UsersController {
	return &UsersController{svc: s}
}

// Register регистрирует маршруты контроллера на переданном mux.
func (c *UsersController) Register(mux *http.ServeMux) {
	mux.HandleFunc(usersCountPattern, c.handleCount)
}

// handleCount обрабатывает GET /api/users/count.
func (c *UsersController) handleCount(w http.ResponseWriter, r *http.Request) {
	total, err := c.svc.Count()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, dto.UserCountDTO{Count: total})
}

// writeServiceError сопоставляет ошибки сервиса с HTTP-статусами.
// У сервиса пользователей нет sentinel-ошибок, поэтому любая ошибка — 500.
func writeServiceError(w http.ResponseWriter, err error) {
	lib.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
}
