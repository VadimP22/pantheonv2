package auth

import (
	"errors"
	"math"
	"net/http"
	"os"
	"strconv"
	"time"

	"backend/dto"
	"backend/lib"
	model "backend/model/auth"
	svc "backend/services/auth"
)

const (
	authLoginPattern  = "POST /api/auth/login"
	authLogoutPattern = "POST /api/auth/logout"
	authMePattern     = "GET /api/auth/me"
)

const (
	invalidCredentialsMessage = "Неверный никнейм или пароль"
	unauthorizedMessage       = "Требуется авторизация"
	invalidInputMessage       = "Укажите никнейм и пароль"
	invalidJSONMessage        = "Некорректный формат запроса"
	rateLimitMessage          = "Слишком много попыток входа, попробуйте позже"
	internalErrorMessage      = "internal error"
)

type AuthController struct {
	svc     *svc.AuthService
	limiter *loginLimiter
}

func New(s *svc.AuthService) *AuthController {
	return &AuthController{
		svc:     s,
		limiter: newLoginLimiter(loginMaxNickname, loginMaxIP, loginWindow, time.Now),
	}
}

func (c *AuthController) Register(mux *http.ServeMux) {
	mux.HandleFunc(authLoginPattern, c.handleLogin)
	mux.HandleFunc(authLogoutPattern, c.handleLogout)
	mux.HandleFunc(authMePattern, c.handleMe)
}

func (c *AuthController) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in dto.LoginInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(invalidJSONMessage))
		return
	}

	ip := clientIP(r)
	nickname := normalizeNickname(in.Nickname)
	if retryAfter, blocked := c.limiter.retryAfter(ip, nickname); blocked {
		w.Header().Set("Retry-After", strconv.FormatInt(retryAfterSeconds(retryAfter), 10))
		lib.WriteError(w, http.StatusTooManyRequests, errors.New(rateLimitMessage))
		return
	}

	user, token, expiresAt, err := c.svc.Login(model.LoginInput{
		Nickname: in.Nickname,
		Password: in.Password,
		Remember: in.Remember,
	})
	if err != nil {
		if errors.Is(err, svc.ErrInvalidCredentials) {
			c.limiter.recordFailure(ip, nickname)
		}
		writeServiceError(w, err)
		return
	}
	c.limiter.resetNickname(nickname)

	http.SetCookie(w, sessionCookie(token, int(math.Ceil(time.Until(expiresAt).Seconds()))))
	lib.WriteJSON(w, http.StatusOK, toDTO(user))
}

func (c *AuthController) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(lib.SessionCookieName); err == nil {
		if err := c.svc.Logout(cookie.Value); err != nil {
			writeServiceError(w, err)
			return
		}
	}
	http.SetCookie(w, sessionCookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

func (c *AuthController) handleMe(w http.ResponseWriter, r *http.Request) {
	token := ""
	if cookie, err := r.Cookie(lib.SessionCookieName); err == nil {
		token = cookie.Value
	}
	user, err := c.svc.Me(token)
	if err != nil {
		if token != "" && errors.Is(err, svc.ErrUnauthorized) {
			http.SetCookie(w, sessionCookie("", -1))
		}
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(user))
}

func sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     lib.SessionCookieName,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   os.Getenv("APP_ENV") == "production",
		MaxAge:   maxAge,
	}
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svc.ErrInvalidCredentials):
		lib.WriteError(w, http.StatusUnauthorized, errors.New(invalidCredentialsMessage))
	case errors.Is(err, svc.ErrUnauthorized):
		lib.WriteError(w, http.StatusUnauthorized, errors.New(unauthorizedMessage))
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, errors.New(invalidInputMessage))
	default:
		lib.WriteError(w, http.StatusInternalServerError, errors.New(internalErrorMessage))
	}
}

func toDTO(m model.User) dto.UserDTO {
	return dto.UserDTO{ID: m.ID, Nickname: m.Nickname}
}
