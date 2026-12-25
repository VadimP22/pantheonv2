package authguard

import (
	"errors"
	"log"
	"net/http"

	"backend/lib"
	model "backend/model/auth"
	authsvc "backend/services/auth"
)

const (
	unauthorizedMessage  = "Не авторизован"
	internalErrorMessage = "internal error"
)

var errUnauthorized = errors.New(unauthorizedMessage)

type publicRoute struct {
	method string
	path   string
}

var publicRoutes = map[publicRoute]struct{}{
	{method: http.MethodPost, path: "/api/auth/login"}:  {},
	{method: http.MethodPost, path: "/api/auth/logout"}: {},
	{method: http.MethodGet, path: "/api/auth/me"}:      {},
}

type SessionChecker interface {
	Me(token string) (model.User, error)
}

func New(checker SessionChecker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			if !isAPIPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			if _, ok := publicRoutes[publicRoute{method: r.Method, path: r.URL.Path}]; ok {
				next.ServeHTTP(w, r)
				return
			}

			token := ""
			if cookie, err := r.Cookie(lib.SessionCookieName); err == nil {
				token = cookie.Value
			}

			user, err := checker.Me(token)
			if err != nil {
				if errors.Is(err, authsvc.ErrUnauthorized) {
					lib.WriteError(w, http.StatusUnauthorized, errUnauthorized)
					return
				}
				log.Printf("authguard: check session: %v", err)
				lib.WriteError(w, http.StatusInternalServerError, errors.New(internalErrorMessage))
				return
			}

			next.ServeHTTP(w, r.WithContext(lib.WithUser(r.Context(), user)))
		})
	}
}

func isAPIPath(p string) bool {
	return lib.IsAPIPath(p)
}
