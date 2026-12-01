// Package auth реализует HTTP-контроллер аутентификации.
// Контроллер — единственное место, где модель преобразуется в DTO, и
// единственное место, где выставляется/очищается cookie сессии.
package auth

import (
	"errors"
	"math"
	"net/http"
	"os"
	"time"

	"backend/dto"
	"backend/lib"
	model "backend/model/auth"
	svc "backend/services/auth"
)

// Паттерны маршрутов контроллера со служебным префиксом /api.
const (
	authLoginPattern  = "POST /api/auth/login"
	authLogoutPattern = "POST /api/auth/logout"
	authMePattern     = "GET /api/auth/me"
)

// sessionCookieName — имя cookie с токеном сессии.
const sessionCookieName = "pantheon_session"

// unauthorizedMessage — текст ошибки при неверных учётных данных.
const unauthorizedMessage = "Неверный никнейм или пароль"

// AuthController обрабатывает HTTP-запросы аутентификации.
type AuthController struct {
	svc *svc.AuthService
}

// New создаёт контроллер аутентификации.
func New(s *svc.AuthService) *AuthController {
	return &AuthController{svc: s}
}

// Register регистрирует маршруты контроллера на переданном mux.
func (c *AuthController) Register(mux *http.ServeMux) {
	mux.HandleFunc(authLoginPattern, c.handleLogin)
	mux.HandleFunc(authLogoutPattern, c.handleLogout)
	mux.HandleFunc(authMePattern, c.handleMe)
}

// handleLogin обрабатывает POST /api/auth/login.
func (c *AuthController) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in dto.LoginInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}

	user, token, expiresAt, err := c.svc.Login(model.LoginInput{
		Nickname: in.Nickname,
		Password: in.Password,
		Remember: in.Remember,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}

	http.SetCookie(w, sessionCookie(token, int(math.Ceil(time.Until(expiresAt).Seconds()))))
	lib.WriteJSON(w, http.StatusOK, toDTO(user))
}

// handleLogout обрабатывает POST /api/auth/logout (идемпотентно).
func (c *AuthController) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		if err := c.svc.Logout(cookie.Value); err != nil {
			writeServiceError(w, err)
			return
		}
	}
	http.SetCookie(w, sessionCookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

// handleMe обрабатывает GET /api/auth/me.
func (c *AuthController) handleMe(w http.ResponseWriter, r *http.Request) {
	token := ""
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		token = cookie.Value
	}
	user, err := c.svc.Me(token)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(user))
}

// sessionCookie собирает cookie сессии с общими атрибутами.
func sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookieName,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   os.Getenv("APP_ENV") == "production",
		MaxAge:   maxAge,
	}
}

// writeServiceError сопоставляет ошибки сервиса с HTTP-статусами.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svc.ErrInvalidCredentials):
		lib.WriteError(w, http.StatusUnauthorized, errors.New(unauthorizedMessage))
	case errors.Is(err, svc.ErrUnauthorized):
		lib.WriteError(w, http.StatusUnauthorized, svc.ErrUnauthorized)
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, svc.ErrInvalidInput)
	default:
		lib.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
	}
}

func toDTO(m model.User) dto.UserDTO {
	return dto.UserDTO{ID: m.ID, Nickname: m.Nickname}
}
