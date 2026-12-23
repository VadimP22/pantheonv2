package announcements

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	model "backend/model/announcements"
)

func setupDeferredAnnouncementCommitFailure(t *testing.T, db *sql.DB) {
	t.Helper()

	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("включить foreign_keys: %v", err)
	}
	statements := []string{
		"CREATE TABLE announcement_commit_parent (id INTEGER PRIMARY KEY)",
		"CREATE TABLE announcement_commit_child (id INTEGER PRIMARY KEY, parent_id INTEGER NOT NULL REFERENCES announcement_commit_parent(id) DEFERRABLE INITIALLY DEFERRED)",
		"CREATE TRIGGER fail_announcement_commit AFTER INSERT ON announcements BEGIN INSERT INTO announcement_commit_child (parent_id) VALUES (999); END",
	}
	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("подготовить commit-ошибку: %v", err)
		}
	}
}

func TestGetByIDTx(t *testing.T) {
	t.Run("видит незакоммиченную запись", func(t *testing.T) {
		r, db := newRepo(t)
		markdownID := seedMarkdownFile(t, db, "содержимое")
		tx, err := db.Begin()
		if err != nil {
			t.Fatalf("начать транзакцию: %v", err)
		}
		defer func() { _ = tx.Rollback() }()

		id, err := r.CreateTx(tx, model.CreateAnnouncementInput{
			Title:          "заголовок",
			Description:    "описание",
			MarkdownFileID: markdownID,
		})
		if err != nil {
			t.Fatalf("CreateTx: %v", err)
		}
		got, err := r.GetByIDTx(tx, id)
		if err != nil {
			t.Fatalf("GetByIDTx: %v", err)
		}
		if got.ID != id || got.MarkdownFileID != markdownID || got.Title != "заголовок" || got.Description != "описание" {
			t.Fatalf("получено %+v", *got)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatalf("Rollback: %v", err)
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&count); err != nil {
			t.Fatalf("посчитать объявления: %v", err)
		}
		if count != 0 {
			t.Fatalf("строк в announcements = %d, ожидается 0", count)
		}
	})

	t.Run("отсутствующий id", func(t *testing.T) {
		r, db := newRepo(t)
		tx, err := db.Begin()
		if err != nil {
			t.Fatalf("начать транзакцию: %v", err)
		}
		defer func() { _ = tx.Rollback() }()

		if _, err := r.GetByIDTx(tx, 999); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("err = %v, ожидается sql.ErrNoRows", err)
		} else if !strings.Contains(err.Error(), "get announcement by id 999") {
			t.Fatalf("неожиданная ошибка GetByIDTx: %v", err)
		}
	})
}

func TestWithTxBeginError(t *testing.T) {
	r, db := newRepo(t)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}
	called := false

	err := r.WithTx(func(*sql.Tx) error {
		called = true
		return nil
	})
	if err == nil {
		t.Fatal("WithTx не вернул ошибку Begin")
	}
	if called {
		t.Fatal("callback вызван при ошибке Begin")
	}
	if !strings.Contains(err.Error(), "begin announcements transaction") {
		t.Fatalf("неожиданная ошибка WithTx: %v", err)
	}
}

func TestWithTxRollsBackOnError(t *testing.T) {
	r, db := newRepo(t)
	markdownID := seedMarkdownFile(t, db, "содержимое")
	sentinel := errors.New("announcement callback failed")

	err := r.WithTx(func(tx *sql.Tx) error {
		if _, err := r.CreateTx(tx, model.CreateAnnouncementInput{
			Title:          "откат",
			MarkdownFileID: markdownID,
		}); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("err = %v, ожидается sentinel", err)
	}
	var announcementCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcementCount); err != nil {
		t.Fatalf("посчитать объявления: %v", err)
	}
	if announcementCount != 0 {
		t.Fatalf("строк в announcements = %d, ожидается 0", announcementCount)
	}
	var markdownCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownCount); err != nil {
		t.Fatalf("посчитать markdown_files: %v", err)
	}
	if markdownCount != 1 {
		t.Fatalf("строк в markdown_files = %d, ожидается 1", markdownCount)
	}
}

func TestWithTxCommitError(t *testing.T) {
	r, db := newRepo(t)
	markdownID := seedMarkdownFile(t, db, "содержимое")
	setupDeferredAnnouncementCommitFailure(t, db)
	calls := 0

	err := r.WithTx(func(tx *sql.Tx) error {
		calls++
		_, err := r.CreateTx(tx, model.CreateAnnouncementInput{
			Title:          "commit",
			MarkdownFileID: markdownID,
		})
		return err
	})
	if err == nil {
		t.Fatal("WithTx не вернул ошибку Commit")
	}
	if !strings.Contains(err.Error(), "commit announcements transaction") {
		t.Fatalf("неожиданная ошибка WithTx: %v", err)
	}
	if calls != 1 {
		t.Fatalf("вызовов callback = %d, ожидается 1", calls)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&count); err != nil {
		t.Fatalf("посчитать объявления: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк в announcements = %d, ожидается 0", count)
	}
}
