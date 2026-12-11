package announcements

import (
	"errors"
	"testing"

	"backend/internal/testdb"
	model "backend/model/announcements"
	annrepo "backend/repository/announcements"
	markrepo "backend/repository/markdown_files"
)

// ptr возвращает указатель на переданное значение.
func ptr[T any](v T) *T { return &v }

// newEnv собирает сервис объявлений поверх тестовой БД и возвращает репозиторий markdown-файлов.
func newEnv(t *testing.T) (*AnnouncementService, *markrepo.MarkdownFileRepository) {
	t.Helper()
	db := testdb.New(t)
	mrepo := markrepo.New(db, t.TempDir())
	return New(annrepo.New(db), mrepo), mrepo
}

// seedMarkdown создаёт markdown-файл и возвращает его id.
func seedMarkdown(t *testing.T, mrepo *markrepo.MarkdownFileRepository) int64 {
	t.Helper()
	id, err := mrepo.Create("hash", "content")
	if err != nil {
		t.Fatalf("создать markdown-файл: %v", err)
	}
	return id
}

func TestCreateValidation(t *testing.T) {
	svc, _ := newEnv(t)

	tests := []struct {
		name string
		in   model.CreateAnnouncementInput
	}{
		{name: "пустой title", in: model.CreateAnnouncementInput{Title: "", MarkdownFileID: 1}},
		{name: "title из пробелов", in: model.CreateAnnouncementInput{Title: "   ", MarkdownFileID: 1}},
		{name: "неизвестный markdown", in: model.CreateAnnouncementInput{Title: "t", MarkdownFileID: 999}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.Create(tc.in); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Create: ожидалась ErrInvalidInput, получено %v", err)
			}
		})
	}
}

func TestCreateGetList(t *testing.T) {
	svc, mrepo := newEnv(t)
	mdID := seedMarkdown(t, mrepo)

	created, err := svc.Create(model.CreateAnnouncementInput{Title: "объявление", Description: "d", MarkdownFileID: mdID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID < 1 {
		t.Fatalf("ID = %d, ожидается положительный", created.ID)
	}

	got, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Title != "объявление" || got.Description != "d" || got.MarkdownFileID != mdID {
		t.Fatalf("GetByID = %+v, ожидается совпадение с входом", got)
	}

	list, err := svc.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("List = %+v, ожидается [%d]", list, created.ID)
	}
}

func TestUpdate(t *testing.T) {
	svc, mrepo := newEnv(t)
	mdID := seedMarkdown(t, mrepo)

	created, err := svc.Create(model.CreateAnnouncementInput{Title: "старое", MarkdownFileID: mdID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	t.Run("нет полей", func(t *testing.T) {
		if _, err := svc.Update(created.ID, model.UpdateAnnouncementInput{}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("неизвестный markdown", func(t *testing.T) {
		if _, err := svc.Update(created.ID, model.UpdateAnnouncementInput{MarkdownFileID: ptr(int64(999))}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ожидалась ErrInvalidInput, получено %v", err)
		}
	})

	t.Run("успешное обновление", func(t *testing.T) {
		updated, err := svc.Update(created.ID, model.UpdateAnnouncementInput{Title: ptr("новое"), Description: ptr("d2")})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if updated.Title != "новое" || updated.Description != "d2" {
			t.Fatalf("Update = %+v, ожидается Title=новое Description=d2", updated)
		}
	})

	t.Run("не найдено", func(t *testing.T) {
		if _, err := svc.Update(999, model.UpdateAnnouncementInput{Title: ptr("x")}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("ожидалась ErrNotFound, получено %v", err)
		}
	})
}

func TestGetByIDNotFound(t *testing.T) {
	svc, _ := newEnv(t)

	if _, err := svc.GetByID(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ожидалась ErrNotFound, получено %v", err)
	}
}

func TestDelete(t *testing.T) {
	svc, mrepo := newEnv(t)
	mdID := seedMarkdown(t, mrepo)

	created, err := svc.Create(model.CreateAnnouncementInput{Title: "t", MarkdownFileID: mdID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := svc.Delete(created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.GetByID(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("после Delete GetByID: ожидалась ErrNotFound, получено %v", err)
	}
	if err := svc.Delete(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Delete отсутствующего: ожидалась ErrNotFound, получено %v", err)
	}
}
