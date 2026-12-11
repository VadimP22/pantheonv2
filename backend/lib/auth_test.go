package lib

import (
	"context"
	"testing"
	"time"

	model "backend/model/auth"
)

// parentKey — приватный ключ контекста для проверки сохранения родительских значений.
type parentKey struct{}

func TestUserFromContext(t *testing.T) {
	t.Run("пользователь отсутствует", func(t *testing.T) {
		u, ok := UserFromContext(context.Background())
		if ok {
			t.Fatalf("ожидалось ok=false, получен пользователь %+v", u)
		}
		if u != (model.User{}) {
			t.Fatalf("ожидался пустой пользователь, получен %+v", u)
		}
	})

	t.Run("пользователь присутствует", func(t *testing.T) {
		want := model.User{
			ID:           7,
			Nickname:     "neo",
			PasswordHash: "hash",
			CreatedAt:    time.Date(2026, time.December, 11, 10, 30, 0, 0, time.UTC),
		}

		got, ok := UserFromContext(WithUser(context.Background(), want))
		if !ok {
			t.Fatal("ожидалось ok=true")
		}
		if got != want {
			t.Fatalf("пользователь = %+v, ожидается %+v", got, want)
		}
	})
}

func TestWithUserPreservesParentValues(t *testing.T) {
	ctx := context.WithValue(context.Background(), parentKey{}, "parent")
	ctx = WithUser(ctx, model.User{ID: 1, Nickname: "trinity"})

	if got := ctx.Value(parentKey{}); got != "parent" {
		t.Fatalf("родительское значение = %v, ожидается parent", got)
	}
	if u, ok := UserFromContext(ctx); !ok || u.Nickname != "trinity" {
		t.Fatalf("пользователь из контекста = %+v (ok=%v), ожидается trinity", u, ok)
	}
}
