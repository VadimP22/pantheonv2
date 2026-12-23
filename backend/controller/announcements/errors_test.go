package announcements

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"backend/dto"
)

func TestAnnouncementsErrors(t *testing.T) {
	t.Run("битый json create", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPost, "/api/announcements", `{`)
		assertAnnouncementError(t, rec, http.StatusBadRequest, "некорректный запрос")
	})

	t.Run("некорректный id get", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodGet, "/api/announcements/abc", "")
		assertAnnouncementError(t, rec, http.StatusBadRequest, "некорректный идентификатор")
	})

	t.Run("некорректный id update", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/announcements/abc", `{"title":"x"}`)
		assertAnnouncementError(t, rec, http.StatusBadRequest, "некорректный идентификатор")
	})

	t.Run("битый json update", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/announcements/1", `{`)
		assertAnnouncementError(t, rec, http.StatusBadRequest, "некорректный запрос")
	})

	t.Run("некорректный id delete", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodDelete, "/api/announcements/abc", "")
		assertAnnouncementError(t, rec, http.StatusBadRequest, "некорректный идентификатор")
	})

	t.Run("не найдено get", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodGet, "/api/announcements/999", "")
		assertAnnouncementError(t, rec, http.StatusNotFound, "объявление не найдено")
	})

	t.Run("не найдено update", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/announcements/999", `{"title":"x"}`)
		assertAnnouncementError(t, rec, http.StatusNotFound, "объявление не найдено")
	})

	t.Run("не найдено delete", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodDelete, "/api/announcements/999", "")
		assertAnnouncementError(t, rec, http.StatusNotFound, "объявление не найдено")
	})

	t.Run("пустой заголовок", func(t *testing.T) {
		mux, db := newTestMux(t)
		mdID := insertMarkdown(t, db)
		rec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"","markdown_file_id":`+itoa(mdID)+`}`)
		assertAnnouncementError(t, rec, http.StatusBadRequest, "некорректные данные")
	})

	t.Run("оба поля content и markdown", func(t *testing.T) {
		mux, db := newTestMux(t)
		mdID := insertMarkdown(t, db)
		body := `{"title":"x","content":"y","markdown_file_id":` + itoa(mdID) + `}`
		rec := do(t, mux, http.MethodPost, "/api/announcements", body)
		assertAnnouncementError(t, rec, http.StatusBadRequest, "укажите что-то одно: content или markdown_file_id")
	})

	t.Run("ни одного поля", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"x"}`)
		assertAnnouncementError(t, rec, http.StatusBadRequest, "укажите content или markdown_file_id")
	})

	t.Run("неизвестный markdown", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"x","markdown_file_id":999}`)
		assertAnnouncementError(t, rec, http.StatusBadRequest, "некорректные данные")
	})
}

func TestAnnouncementsInternalErrorMasked(t *testing.T) {
	mux, db, dir := newTestMuxWithDir(t)
	if _, err := db.Exec("CREATE TRIGGER fail_secret BEFORE INSERT ON announcements BEGIN SELECT RAISE(ABORT, 'secret sql detail'); END"); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}
	rec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Новость","content":"текст"}`)
	assertAnnouncementError(t, rec, http.StatusInternalServerError, "internal error")
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("файлы после ошибки: entries=%v err=%v", entries, err)
	}
}

func assertAnnouncementError(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantMessage string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, wantStatus, rec.Body.String())
	}
	body := decode[map[string]string](t, rec)
	if len(body) != 1 || body["error"] != wantMessage {
		t.Fatalf("тело = %v, ожидается error=%q", body, wantMessage)
	}
}

func TestAnnouncementsListShapeUnchanged(t *testing.T) {
	mux, _, _ := newTestMuxWithDir(t)
	createRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Новость","description":"Описание","content":"# Текст"}`)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("статус создания = %d", createRec.Code)
	}
	created := decode[dto.AnnouncementDTO](t, createRec)
	if created.Content != nil {
		t.Fatalf("POST вернул content = %q", *created.Content)
	}
}
