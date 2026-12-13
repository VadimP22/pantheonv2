package users

import (
	"errors"
	"net/http"

	"backend/dto"
	"backend/lib"
	svc "backend/services/users"
)

const usersCountPattern = "GET /api/users/count"

type UsersController struct {
	svc *svc.UsersService
}

func New(s *svc.UsersService) *UsersController {
	return &UsersController{svc: s}
}

func (c *UsersController) Register(mux *http.ServeMux) {
	mux.HandleFunc(usersCountPattern, c.handleCount)
}

func (c *UsersController) handleCount(w http.ResponseWriter, r *http.Request) {
	total, err := c.svc.Count()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, dto.UserCountDTO{Count: total})
}

func writeServiceError(w http.ResponseWriter, err error) {
	lib.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
}
