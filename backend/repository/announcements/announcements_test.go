package announcements

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"testing"

	"backend/internal/testdb"
	model "backend/model/announcements"
)

func newRepo(t *testing.T) (*AnnouncementRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db), db
}

func ptr[T any](v T) *T {
	return &v
}

func hashHex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func seedMarkdownFile(t *testing.T, db *sql.DB, content string) int64 {
	t.Helper()

	res, err := db.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", hashHex(content))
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
	markdownID := seedMarkdownFile(t, db, "содержимое")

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
		markdownID := seedMarkdownFile(t, db, "содержимое")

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
	markdownID := seedMarkdownFile(t, db, "содержимое")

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

	t.Run("только описание", func(t *testing.T) {
		before, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID до Update: %v", err)
		}
		ok, err := r.Update(id, model.UpdateAnnouncementInput{Description: ptr("новое описание")})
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
		if got.Description != "новое описание" {
			t.Fatalf("Description = %q, ожидается %q", got.Description, "новое описание")
		}
		if got.Title != before.Title || got.MarkdownFileID != before.MarkdownFileID {
			t.Fatalf("остальные поля изменились: %+v", *got)
		}
	})

	t.Run("заголовок и описание", func(t *testing.T) {
		before, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID до Update: %v", err)
		}
		ok, err := r.Update(id, model.UpdateAnnouncementInput{
			Title:       ptr("комбинированный заголовок"),
			Description: ptr("комбинированное описание"),
		})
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
		if got.Title != "комбинированный заголовок" || got.Description != "комбинированное описание" {
			t.Fatalf("получено %+v", *got)
		}
		if got.MarkdownFileID != before.MarkdownFileID {
			t.Fatalf("MarkdownFileID = %d, ожидается %d", got.MarkdownFileID, before.MarkdownFileID)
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
	markdownID := seedMarkdownFile(t, db, "содержимое")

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

func TestCreateMissingMarkdown(t *testing.T) {
	r, db := newRepo(t)

	if _, err := r.Create(model.CreateAnnouncementInput{
		Title:          "объявление",
		MarkdownFileID: 999,
	}); !errors.Is(err, ErrMarkdownFileNotFound) {
		t.Fatalf("err = %v, ожидается ErrMarkdownFileNotFound", err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&count); err != nil {
		t.Fatalf("посчитать объявления: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк в announcements = %d, ожидается 0", count)
	}
}

func TestUpdateMissingMarkdown(t *testing.T) {
	r, db := newRepo(t)
	markdownID := seedMarkdownFile(t, db, "содержимое")
	id, err := r.Create(model.CreateAnnouncementInput{
		Title:          "заголовок",
		Description:    "описание",
		MarkdownFileID: markdownID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	ok, err := r.Update(id, model.UpdateAnnouncementInput{MarkdownFileID: ptr(int64(999))})
	if !errors.Is(err, ErrMarkdownFileNotFound) {
		t.Fatalf("err = %v, ожидается ErrMarkdownFileNotFound", err)
	}
	if ok {
		t.Fatal("Update вернул true для отсутствующего markdown")
	}
	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.MarkdownFileID != markdownID || got.Title != "заголовок" || got.Description != "описание" {
		t.Fatalf("объявление изменилось: %+v", *got)
	}
}

func TestUpdateMissingAnnouncement(t *testing.T) {
	r, db := newRepo(t)
	markdownID := seedMarkdownFile(t, db, "содержимое")

	t.Run("отсутствуют объявление и markdown", func(t *testing.T) {
		ok, err := r.Update(999, model.UpdateAnnouncementInput{MarkdownFileID: ptr(int64(999))})
		if err != nil {
			t.Fatalf("err = %v, ожидается nil", err)
		}
		if ok {
			t.Fatal("Update вернул true для отсутствующего объявления")
		}
	})

	t.Run("отсутствует объявление, markdown существует", func(t *testing.T) {
		ok, err := r.Update(999, model.UpdateAnnouncementInput{MarkdownFileID: &markdownID})
		if err != nil {
			t.Fatalf("err = %v, ожидается nil", err)
		}
		if ok {
			t.Fatal("Update вернул true для отсутствующего объявления")
		}
	})
}

func TestWithTxRollsBackOnPanic(t *testing.T) {
	r, db := newRepo(t)
	markdownID := seedMarkdownFile(t, db, "содержимое")

	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		_ = r.WithTx(func(tx *sql.Tx) error {
			if _, err := r.CreateTx(tx, model.CreateAnnouncementInput{
				Title:          "паника",
				MarkdownFileID: markdownID,
			}); err != nil {
				return err
			}
			panic("boom")
		})
	}()

	if recovered != "boom" {
		t.Fatalf("recover = %v, ожидается boom", recovered)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&count); err != nil {
		t.Fatalf("посчитать объявления: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк в announcements = %d, ожидается 0", count)
	}

	if _, err := r.Create(model.CreateAnnouncementInput{Title: "после паники", MarkdownFileID: markdownID}); err != nil {
		t.Fatalf("запись после rollback: %v", err)
	}
}
