// Package authguard предоставляет HTTP-middleware, требующий валидную
// пользовательскую сессию для путей /api/* (кроме белого списка).
package authguard

import (
	"errors"
	"net/http"
	"strings"

	"backend/lib"
	model "backend/model/auth"
)

// apiRoot — точный путь корня API (без завершающего слэша).
const apiRoot = "/api"

// apiPrefix — служебный префикс API-маршрутов, защищаемых guard.
const apiPrefix = "/api/"

// unauthorizedMessage — текст ошибки при отсутствии валидной сессии.
const unauthorizedMessage = "Не авторизован"

// errUnauthorized — ошибка доступа без валидной сессии.
var errUnauthorized = errors.New(unauthorizedMessage)

// publicPaths — точные пути /api/*, доступные без сессии.
var publicPaths = map[string]struct{}{
	"/api/auth/login":  {},
	"/api/auth/logout": {},
	"/api/auth/me":     {},
}

// SessionChecker проверяет токен сессии. Для отсутствующей/невалидной/
// просроченной сессии метод возвращает ошибку.
type SessionChecker interface {
	Me(token string) (model.User, error)
}

// New возвращает middleware, требующий валидную сессию для /api/*.
func New(checker SessionChecker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// CORS-предполётные запросы пропускаем без проверки.
			if r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			// Защищаем пути API: и точный /api, и любые /api/...
			if !isAPIPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			// Точное совпадение с белым списком — без сессии.
			if _, ok := publicPaths[r.URL.Path]; ok {
				next.ServeHTTP(w, r)
				return
			}

			token := ""
			if cookie, err := r.Cookie(lib.SessionCookieName); err == nil {
				token = cookie.Value
			}

			user, err := checker.Me(token)
			if err != nil {
				// Fail-closed: любая ошибка проверки — 401.
				lib.WriteError(w, http.StatusUnauthorized, errUnauthorized)
				return
			}

			next.ServeHTTP(w, r.WithContext(lib.WithUser(r.Context(), user)))
		})
	}
}

// isAPIPath сообщает, относится ли путь к API: точный /api или /api/...
func isAPIPath(p string) bool {
	return p == apiRoot || strings.HasPrefix(p, apiPrefix)
}
