package announcements

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	ctrlmarkrepo "backend/controller/markdown_files"
	"backend/dto"
	"backend/internal/testdb"
	annrepo "backend/repository/announcements"
	markrepo "backend/repository/markdown_files"
	svc "backend/services/announcements"
	marksvc "backend/services/markdown_files"
)

func newTestMux(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()

	mux, db, _ := newTestMuxWithDir(t)
	return mux, db
}

func newTestMuxWithDir(t *testing.T) (*http.ServeMux, *sql.DB, string) {
	t.Helper()

	db := testdb.New(t)
	dir := t.TempDir()
	markdownRepo := markrepo.New(db, dir)
	ctrl := New(svc.New(annrepo.New(db), markdownRepo))
	markdownCtrl := ctrlmarkrepo.New(marksvc.New(markdownRepo))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	markdownCtrl.Register(mux)
	return mux, db, dir
}

func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil {
		t.Fatalf("декодировать тело: %v (body=%q)", err, rec.Body.String())
	}
	return v
}

func insertMarkdown(t *testing.T, db *sql.DB) int64 {
	t.Helper()

	sum := sha256.Sum256([]byte("content"))
	res, err := db.Exec(`INSERT INTO markdown_files (file_hash) VALUES (?)`, hex.EncodeToString(sum[:]))
	if err != nil {
		t.Fatalf("вставить markdown-файл: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id markdown-файла: %v", err)
	}
	return id
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func TestAnnouncementsList(t *testing.T) {
	mux, db := newTestMux(t)

	t.Run("пусто", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/announcements", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		items := decode[[]dto.AnnouncementDTO](t, rec)
		if len(items) != 0 {
			t.Fatalf("len(items)=%d, ожидается 0", len(items))
		}
	})

	t.Run("после создания", func(t *testing.T) {
		mdID := insertMarkdown(t, db)
		body := `{"title":"Новость","markdown_file_id":` + itoa(mdID) + `}`
		if rec := do(t, mux, http.MethodPost, "/api/announcements", body); rec.Code != http.StatusCreated {
			t.Fatalf("создать объявление: статус %d", rec.Code)
		}

		rec := do(t, mux, http.MethodGet, "/api/announcements", "")
		items := decode[[]dto.AnnouncementDTO](t, rec)
		if len(items) != 1 || items[0].Title != "Новость" {
			t.Fatalf("items = %+v, ожидается одна запись Новость", items)
		}
	})
}

func TestAnnouncementsCreate(t *testing.T) {
	t.Run("успешное создание", func(t *testing.T) {
		mux, db := newTestMux(t)
		mdID := insertMarkdown(t, db)

		body := `{"title":"Новость","markdown_file_id":` + itoa(mdID) + `}`
		rec := do(t, mux, http.MethodPost, "/api/announcements", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		got := decode[dto.AnnouncementDTO](t, rec)
		if got.ID == 0 || got.MarkdownFileID != mdID {
			t.Fatalf("ответ = %+v, ожидается непустой id и markdown_file_id=%d", got, mdID)
		}
	})

	t.Run("пустой заголовок", func(t *testing.T) {
		mux, db := newTestMux(t)
		mdID := insertMarkdown(t, db)

		body := `{"title":"","markdown_file_id":` + itoa(mdID) + `}`
		rec := do(t, mux, http.MethodPost, "/api/announcements", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("неизвестный markdown-файл", func(t *testing.T) {
		mux, _ := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"x","markdown_file_id":999}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("битый json", func(t *testing.T) {
		mux, _ := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/announcements", `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestAnnouncementsCreateWithContent(t *testing.T) {
	t.Run("успешное создание с markdown", func(t *testing.T) {
		mux, db, _ := newTestMuxWithDir(t)

		rec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Новость","description":"Описание","content":"# Текст"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusCreated, rec.Body.String())
		}
		got := decode[dto.AnnouncementDTO](t, rec)
		if got.ID == 0 || got.MarkdownFileID == 0 || got.Title != "Новость" || got.Description != "Описание" {
			t.Fatalf("ответ = %+v", got)
		}

		mdRec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(got.MarkdownFileID), "")
		if mdRec.Code != http.StatusOK {
			t.Fatalf("статус markdown = %d, ожидается %d", mdRec.Code, http.StatusOK)
		}
		md := decode[dto.MarkdownFileDTO](t, mdRec)
		if md.ID != got.MarkdownFileID || md.Content != "# Текст" {
			t.Fatalf("markdown = %+v", md)
		}

		var announcements, markdownFiles int
		if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
			t.Fatalf("посчитать объявления: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
			t.Fatalf("посчитать markdown-строки: %v", err)
		}
		if announcements != 1 || markdownFiles != 1 {
			t.Fatalf("announcements=%d markdown_files=%d", announcements, markdownFiles)
		}
	})

	t.Run("пустой content допустим", func(t *testing.T) {
		mux, _, _ := newTestMuxWithDir(t)

		rec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Новость","content":""}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusCreated, rec.Body.String())
		}
		got := decode[dto.AnnouncementDTO](t, rec)
		mdRec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(got.MarkdownFileID), "")
		if mdRec.Code != http.StatusOK {
			t.Fatalf("статус markdown = %d", mdRec.Code)
		}
		md := decode[dto.MarkdownFileDTO](t, mdRec)
		if md.Content != "" {
			t.Fatalf("content = %q, ожидается пустая строка", md.Content)
		}
	})

	t.Run("оба поля запрещены", func(t *testing.T) {
		mux, db, _ := newTestMuxWithDir(t)
		mdID := insertMarkdown(t, db)
		body := `{"title":"Новость","markdown_file_id":` + itoa(mdID) + `,"content":"x"}`
		rec := do(t, mux, http.MethodPost, "/api/announcements", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("ни одно поле не задано", func(t *testing.T) {
		mux, _, _ := newTestMuxWithDir(t)
		rec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Новость"}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("пустой заголовок с content", func(t *testing.T) {
		tests := []struct {
			name string
			body string
		}{
			{"пустая строка", `{"title":"","content":"# Текст"}`},
			{"пробелы", `{"title":"   ","content":"# Текст"}`},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				mux, db, dir := newTestMuxWithDir(t)
				rec := do(t, mux, http.MethodPost, "/api/announcements", tc.body)
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusBadRequest, rec.Body.String())
				}
				var announcements, markdownFiles int
				if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
					t.Fatalf("посчитать объявления: %v", err)
				}
				if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
					t.Fatalf("посчитать markdown-строки: %v", err)
				}
				if announcements != 0 || markdownFiles != 0 {
					t.Fatalf("announcements=%d markdown_files=%d", announcements, markdownFiles)
				}
				entries, err := os.ReadDir(dir)
				if err != nil {
					t.Fatalf("прочитать каталог: %v", err)
				}
				if len(entries) != 0 {
					t.Fatalf("остались файлы: %v", entries)
				}
			})
		}
	})

	t.Run("ошибка вставки объявления очищает markdown", func(t *testing.T) {
		mux, db, dir := newTestMuxWithDir(t)
		if _, err := db.Exec("CREATE TRIGGER fail_announcement_insert BEFORE INSERT ON announcements BEGIN SELECT RAISE(ABORT, 'fail'); END"); err != nil {
			t.Fatalf("создать триггер: %v", err)
		}
		rec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Новость","content":"# Текст"}`)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
		}
		raw := rec.Body.String()
		body := decode[map[string]string](t, rec)
		if len(body) != 1 || body["error"] != "internal error" {
			t.Fatalf("тело = %v, ожидается только internal error", body)
		}
		lower := strings.ToLower(raw)
		if strings.Contains(lower, "fail") || strings.Contains(lower, "sql") {
			t.Fatalf("в теле утечка внутренней ошибки: %q", raw)
		}
		var announcements, markdownFiles int
		if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcements); err != nil {
			t.Fatalf("посчитать объявления: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownFiles); err != nil {
			t.Fatalf("посчитать markdown-строки: %v", err)
		}
		if announcements != 0 || markdownFiles != 0 {
			t.Fatalf("announcements=%d markdown_files=%d", announcements, markdownFiles)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("прочитать каталог: %v", err)
		}
		if len(entries) != 0 {
			t.Fatalf("остались файлы: %v", entries)
		}
	})
}

func TestAnnouncementsGet(t *testing.T) {
	mux, db := newTestMux(t)
	mdID := insertMarkdown(t, db)

	created := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Новость","markdown_file_id":`+itoa(mdID)+`}`)
	id := decode[dto.AnnouncementDTO](t, created).ID

	t.Run("найдено", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/announcements/"+itoa(id), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.AnnouncementDTO](t, rec)
		if got.ID != id {
			t.Fatalf("id = %d, ожидается %d", got.ID, id)
		}
	})

	t.Run("не найдено", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/announcements/999", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/announcements/abc", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestAnnouncementsUpdate(t *testing.T) {
	mux, db := newTestMux(t)
	mdID := insertMarkdown(t, db)

	created := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Новость","markdown_file_id":`+itoa(mdID)+`}`)
	id := decode[dto.AnnouncementDTO](t, created).ID

	t.Run("успешно", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(id), `{"title":"Другое"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.AnnouncementDTO](t, rec)
		if got.Title != "Другое" {
			t.Fatalf("title = %q, ожидается Другое", got.Title)
		}
	})

	t.Run("не найдено", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/announcements/999", `{"title":"x"}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/announcements/abc", `{"title":"x"}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("неизвестный markdown у существующего объявления", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(id), `{"markdown_file_id":999}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("отсутствуют и объявление, и markdown", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/announcements/999", `{"markdown_file_id":999}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("пустое тело", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(id), `{}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("битый json", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(id), `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("пустой заголовок не меняет объявление", func(t *testing.T) {
		tests := []struct {
			name string
			body string
		}{
			{"пустая строка", `{"title":""}`},
			{"пробелы", `{"title":"   "}`},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				mux, db := newTestMux(t)
				mdID := insertMarkdown(t, db)
				created := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Новость","markdown_file_id":`+itoa(mdID)+`}`)
				id := decode[dto.AnnouncementDTO](t, created).ID

				rec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(id), tc.body)
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
				}
				var title string
				if err := db.QueryRow("SELECT title FROM announcements WHERE id = ?", id).Scan(&title); err != nil {
					t.Fatalf("прочитать заголовок: %v", err)
				}
				if title != "Новость" {
					t.Fatalf("title = %q, ожидается Новость", title)
				}
			})
		}
	})
}

func TestAnnouncementsDelete(t *testing.T) {
	mux, db := newTestMux(t)
	mdID := insertMarkdown(t, db)

	created := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Новость","markdown_file_id":`+itoa(mdID)+`}`)
	id := decode[dto.AnnouncementDTO](t, created).ID

	t.Run("удаление", func(t *testing.T) {
		rec := do(t, mux, http.MethodDelete, "/api/announcements/"+itoa(id), "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
	})

	t.Run("повторное удаление", func(t *testing.T) {
		rec := do(t, mux, http.MethodDelete, "/api/announcements/"+itoa(id), "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := do(t, mux, http.MethodDelete, "/api/announcements/abc", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestAnnouncementsDatabaseErrors(t *testing.T) {
	tests := []struct {
		name   string
		method string
		target string
		body   string
	}{
		{"список", http.MethodGet, "/api/announcements", ""},
		{"получение", http.MethodGet, "/api/announcements/1", ""},
		{"обновление", http.MethodPut, "/api/announcements/1", `{"title":"x"}`},
		{"удаление", http.MethodDelete, "/api/announcements/1", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, db := newTestMux(t)
			if err := db.Close(); err != nil {
				t.Fatalf("закрыть БД: %v", err)
			}
			rec := do(t, mux, tc.method, tc.target, tc.body)
			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
			}
			raw := rec.Body.String()
			body := decode[map[string]string](t, rec)
			if len(body) != 1 || body["error"] != "internal error" {
				t.Fatalf("тело = %v, ожидается только internal error", body)
			}
			lower := strings.ToLower(raw)
			if strings.Contains(lower, "sql") || strings.Contains(lower, "closed") {
				t.Fatalf("в теле утечка внутренней ошибки: %q", raw)
			}
		})
	}
}

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		want      int
		wantError string
		forbidden string
	}{
		{"не найдено", svc.ErrNotFound, http.StatusNotFound, "объявление не найдено", ""},
		{"обёрнутое не найдено", fmt.Errorf("wrap: %w", svc.ErrNotFound), http.StatusNotFound, "объявление не найдено", ""},
		{"невалидный ввод", svc.ErrInvalidInput, http.StatusBadRequest, "некорректные данные", ""},
		{"обёрнутый невалидный ввод", fmt.Errorf("%w: title is required", svc.ErrInvalidInput), http.StatusBadRequest, "некорректные данные", "title is required"},
		{"конфликт", svc.ErrConflict, http.StatusConflict, "конфликт изменений, повторите попытку", ""},
		{"обёрнутый конфликт", fmt.Errorf("wrap: %w", svc.ErrConflict), http.StatusConflict, "конфликт изменений, повторите попытку", ""},
		{"непредвиденная", errors.New("boom: announcements: secret sql"), http.StatusInternalServerError, "internal error", "boom"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeServiceError(rec, tc.err)
			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, tc.want)
			}
			raw := rec.Body.String()
			body := decode[map[string]string](t, rec)
			if len(body) != 1 || body["error"] != tc.wantError {
				t.Fatalf("тело = %v, ожидается error=%q", body, tc.wantError)
			}
			if tc.forbidden != "" && strings.Contains(raw, tc.forbidden) {
				t.Fatalf("в теле найдено %q: %q", tc.forbidden, raw)
			}
		})
	}
}
