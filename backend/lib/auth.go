package lib

import (
	"context"

	model "backend/model/auth"
)

// SessionCookieName — имя cookie с токеном сессии.
const SessionCookieName = "pantheon_session"

// userContextKey — приватный тип ключа контекста (защита от коллизий).
type userContextKey struct{}

// WithUser кладёт аутентифицированного пользователя в контекст запроса.
func WithUser(ctx context.Context, u model.User) context.Context {
	return context.WithValue(ctx, userContextKey{}, u)
}

// UserFromContext возвращает пользователя из контекста.
func UserFromContext(ctx context.Context) (model.User, bool) {
	u, ok := ctx.Value(userContextKey{}).(model.User)
	return u, ok
}
