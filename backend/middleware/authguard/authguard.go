package authguard

import (
	"errors"
	"net/http"
	"strings"

	"backend/lib"
	model "backend/model/auth"
)

const apiRoot = "/api"

const apiPrefix = "/api/"

const unauthorizedMessage = "Не авторизован"

var errUnauthorized = errors.New(unauthorizedMessage)

var publicPaths = map[string]struct{}{
	"/api/auth/login":  {},
	"/api/auth/logout": {},
	"/api/auth/me":     {},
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
				lib.WriteError(w, http.StatusUnauthorized, errUnauthorized)
				return
			}

			next.ServeHTTP(w, r.WithContext(lib.WithUser(r.Context(), user)))
		})
	}
}

func isAPIPath(p string) bool {
	return p == apiRoot || strings.HasPrefix(p, apiPrefix)
}
