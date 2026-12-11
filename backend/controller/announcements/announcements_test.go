package announcements

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"backend/dto"
	"backend/internal/testdb"
	annrepo "backend/repository/announcements"
	markrepo "backend/repository/markdown_files"
	svc "backend/services/announcements"
)

// newTestMux собирает реальную проводку (repo -> svc -> контроллер) на in-memory БД.
func newTestMux(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	ctrl := New(svc.New(annrepo.New(db), markrepo.New(db, t.TempDir())))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, db
}

// do отправляет запрос через mux и возвращает recorder.
func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// decode разбирает тело ответа в значение типа T.
func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil {
		t.Fatalf("декодировать тело: %v (body=%q)", err, rec.Body.String())
	}
	return v
}

// insertMarkdown вставляет строку markdown-файла и возвращает её id.
func insertMarkdown(t *testing.T, db *sql.DB) int64 {
	t.Helper()

	res, err := db.Exec(`INSERT INTO markdown_files (file_hash) VALUES ('x')`)
	if err != nil {
		t.Fatalf("вставить markdown-файл: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id markdown-файла: %v", err)
	}
	return id
}

// itoa переводит id в строку.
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

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"не найдено", svc.ErrNotFound, http.StatusNotFound},
		{"невалидный ввод", svc.ErrInvalidInput, http.StatusBadRequest},
		{"непредвиденная", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeServiceError(rec, tc.err)

			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, tc.want)
			}
			body := decode[map[string]string](t, rec)
			if _, ok := body["error"]; !ok {
				t.Fatalf("в теле нет ключа error: %v", body)
			}
		})
	}
}
