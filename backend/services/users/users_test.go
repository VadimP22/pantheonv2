package users

import (
	"testing"

	"backend/internal/testdb"
	authrepo "backend/repository/auth"
)

func TestCount(t *testing.T) {
	db := testdb.New(t)
	r := authrepo.New(db)
	svc := New(r)

	if n, err := svc.Count(); err != nil || n != 0 {
		t.Fatalf("Count на пустой БД = %d (err=%v), ожидается 0", n, err)
	}

	for _, nick := range []string{"a", "b", "c"} {
		if _, err := r.CreateUser(nick, "x"); err != nil {
			t.Fatalf("создать пользователя %q: %v", nick, err)
		}
	}

	n, err := svc.Count()
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if n != 3 {
		t.Fatalf("Count = %d, ожидается 3", n)
	}
}

func TestCountRepositoryError(t *testing.T) {
	db := testdb.New(t)
	svc := New(authrepo.New(db))
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}

	n, err := svc.Count()
	if err == nil {
		t.Fatal("Count: ожидалась ошибка репозитория")
	}
	if n != 0 {
		t.Fatalf("Count = %d, ожидается 0", n)
	}
}
