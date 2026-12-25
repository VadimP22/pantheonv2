package lib

import (
	"context"
	"testing"
	"time"

	model "backend/model/auth"
)

var (
	benchAuthContextSink context.Context
	benchAuthUserSink    model.User
	benchAuthOKSink      bool
)

func BenchmarkAuthWithUser(b *testing.B) {
	user := model.User{
		ID:           7,
		Nickname:     "neo",
		PasswordHash: "hash",
		CreatedAt:    time.Date(2026, time.December, 11, 10, 30, 0, 0, time.UTC),
	}
	parent := context.Background()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchAuthContextSink = WithUser(parent, user)
	}
}

func BenchmarkAuthUserFromContext(b *testing.B) {
	user := model.User{
		ID:           7,
		Nickname:     "neo",
		PasswordHash: "hash",
		CreatedAt:    time.Date(2026, time.December, 11, 10, 30, 0, 0, time.UTC),
	}
	ctx := WithUser(context.Background(), user)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		got, ok := UserFromContext(ctx)
		if !ok {
			b.Fatal("ожидалось ok=true")
		}
		if got != user {
			b.Fatalf("пользователь = %+v, ожидается %+v", got, user)
		}
		benchAuthUserSink = got
		benchAuthOKSink = ok
	}
}
