package announcements

import (
	"database/sql"
	"errors"
	"testing"

	"backend/internal/testdb"
	model "backend/model/announcements"
)

// newRepo открывает тестовую БД и возвращает репозиторий объявлений.
func newRepo(t *testing.T) (*AnnouncementRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db), db
}

// ptr возвращает указатель на значение — для полей-указателей входных структур.
func ptr[T any](v T) *T {
	return &v
}

// seedMarkdownFile вставляет строку markdown_files и возвращает её id.
func seedMarkdownFile(t *testing.T, db *sql.DB, fileHash string) int64 {
	t.Helper()

	res, err := db.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", fileHash)
	if err != nil {
		t.Fatalf("вставить markdown-файл: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id markdown-файла: %v", err)
	}
	return id
}

func TestCreateAndGetByID(t *testing.T) {
	r, db := newRepo(t)
	markdownID := seedMarkdownFile(t, db, "hash")

	id, err := r.Create(model.CreateAnnouncementInput{
		Title:          "заголовок",
		Description:    "описание",
		MarkdownFileID: markdownID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id <= 0 {
		t.Fatalf("id = %d, ожидается > 0", id)
	}

	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ID != id || got.MarkdownFileID != markdownID || got.Title != "заголовок" || got.Description != "описание" {
		t.Fatalf("получено %+v", *got)
	}
}

func TestGetByIDNotFound(t *testing.T) {
	r, _ := newRepo(t)

	if _, err := r.GetByID(999); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("err = %v, ожидается sql.ErrNoRows", err)
	}
}

func TestList(t *testing.T) {
	r, db := newRepo(t)

	t.Run("пустая таблица", func(t *testing.T) {
		items, err := r.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if items == nil {
			t.Fatal("List вернул nil вместо пустого слайса")
		}
		if len(items) != 0 {
			t.Fatalf("len(items) = %d, ожидается 0", len(items))
		}
	})

	t.Run("порядок по id", func(t *testing.T) {
		markdownID := seedMarkdownFile(t, db, "hash")

		first, err := r.Create(model.CreateAnnouncementInput{Title: "первое", MarkdownFileID: markdownID})
		if err != nil {
			t.Fatalf("Create первого: %v", err)
		}
		second, err := r.Create(model.CreateAnnouncementInput{Title: "второе", MarkdownFileID: markdownID})
		if err != nil {
			t.Fatalf("Create второго: %v", err)
		}

		items, err := r.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(items) != 2 {
			t.Fatalf("len(items) = %d, ожидается 2", len(items))
		}
		if items[0].ID != first || items[1].ID != second {
			t.Fatalf("порядок id = %d, %d, ожидается %d, %d", items[0].ID, items[1].ID, first, second)
		}
	})
}

func TestUpdate(t *testing.T) {
	r, db := newRepo(t)
	markdownID := seedMarkdownFile(t, db, "hash")

	id, err := r.Create(model.CreateAnnouncementInput{
		Title:          "старый заголовок",
		Description:    "описание",
		MarkdownFileID: markdownID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	t.Run("только не-nil поля", func(t *testing.T) {
		ok, err := r.Update(id, model.UpdateAnnouncementInput{Title: ptr("новый заголовок")})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if !ok {
			t.Fatal("Update вернул false")
		}

		got, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.Title != "новый заголовок" {
			t.Fatalf("Title = %q, ожидается %q", got.Title, "новый заголовок")
		}
		if got.Description != "описание" || got.MarkdownFileID != markdownID {
			t.Fatalf("остальные поля изменились: %+v", *got)
		}
	})

	t.Run("нет полей", func(t *testing.T) {
		ok, err := r.Update(id, model.UpdateAnnouncementInput{})
		if !errors.Is(err, ErrNoUpdateFields) {
			t.Fatalf("err = %v, ожидается ErrNoUpdateFields", err)
		}
		if ok {
			t.Fatal("Update вернул true без полей")
		}
	})

	t.Run("отсутствующий id", func(t *testing.T) {
		ok, err := r.Update(999, model.UpdateAnnouncementInput{Title: ptr("заголовок")})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if ok {
			t.Fatal("Update вернул true для отсутствующего id")
		}
	})
}

func TestDelete(t *testing.T) {
	r, db := newRepo(t)
	markdownID := seedMarkdownFile(t, db, "hash")

	id, err := r.Create(model.CreateAnnouncementInput{Title: "объявление", MarkdownFileID: markdownID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	ok, err := r.Delete(id)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !ok {
		t.Fatal("Delete вернул false")
	}

	if _, err := r.GetByID(id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("после удаления: err = %v, ожидается sql.ErrNoRows", err)
	}

	ok, err = r.Delete(id)
	if err != nil {
		t.Fatalf("повторный Delete: %v", err)
	}
	if ok {
		t.Fatal("повторный Delete вернул true")
	}
}
