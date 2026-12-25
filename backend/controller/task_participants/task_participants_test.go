package task_participants

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"backend/dto"
	"backend/internal/testdb"
	"backend/lib"
	authmodel "backend/model/auth"
	regrepo "backend/repository/item_registry"
	projectsrepo "backend/repository/projects"
	resourcesrepo "backend/repository/stockpile_resources"
	stockpilesrepo "backend/repository/stockpiles"
	partrepo "backend/repository/task_participants"
	tasksrepo "backend/repository/tasks"
	projectsvc "backend/services/projects"
	resourcesvc "backend/services/stockpile_resources"
	partsvc "backend/services/task_participants"
	tasksvc "backend/services/tasks"
)

func newTestMux(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	reg := regrepo.New(db)
	resources := resourcesvc.New(resourcesrepo.New(db), stockpilesrepo.New(db), reg)
	projects := projectsvc.New(projectsrepo.New(db))
	tasksSvc := tasksvc.New(tasksrepo.New(db), resources, reg, projects)
	partsSvc := partsvc.New(partrepo.New(db), tasksSvc)

	ctrl := New(partsSvc)
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, db
}

func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func doAs(t *testing.T, h http.Handler, user authmodel.User, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req = req.WithContext(lib.WithUser(req.Context(), user))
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

func assertErrorBody(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()

	body := decode[map[string]string](t, rec)
	if len(body) != 1 || body["error"] != want {
		t.Fatalf("тело ошибки = %v, ожидается error=%q", body, want)
	}
}

func decodeErrorMessage(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()

	body := decode[map[string]string](t, rec)
	if len(body) != 1 {
		t.Fatalf("тело ошибки = %v, ожидается одно поле error", body)
	}
	msg, ok := body["error"]
	if !ok {
		t.Fatalf("в теле нет ключа error: %v", body)
	}
	return msg
}

func insertTask(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()

	res, err := db.Exec(
		`INSERT INTO tasks (name, icon_item_name, is_checkbox) VALUES (?, '', 0)`, name)
	if err != nil {
		t.Fatalf("вставить задачу: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id задачи: %v", err)
	}
	return id
}

func insertUser(t *testing.T, db *sql.DB, id int64) {
	t.Helper()

	if _, err := db.Exec(
		`INSERT INTO users (id, nickname, password_hash, created_at) VALUES (?, ?, 'x', '2026-01-01T00:00:00Z')`,
		id, "user-"+strconv.FormatInt(id, 10),
	); err != nil {
		t.Fatalf("вставить пользователя: %v", err)
	}
}

func markTaskDeleted(t *testing.T, db *sql.DB, taskID int64) {
	t.Helper()

	if _, err := db.Exec(`UPDATE tasks SET deleted = 1 WHERE id = ?`, taskID); err != nil {
		t.Fatalf("пометить задачу удалённой: %v", err)
	}
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

type fakeParticipantsService struct {
	count int64
	is    bool
	err   error
}

func (f *fakeParticipantsService) Count(int64) (int64, error) {
	return f.count, f.err
}

func (f *fakeParticipantsService) IsParticipant(int64, int64) (bool, error) {
	return f.is, f.err
}

func (f *fakeParticipantsService) Join(int64, int64) error {
	return f.err
}

func (f *fakeParticipantsService) Leave(int64, int64) error {
	return f.err
}

func TestParticipantsCount(t *testing.T) {
	mux, db := newTestMux(t)
	insertUser(t, db, 1)
	taskID := insertTask(t, db, "Задача")
	user := authmodel.User{ID: 1, Nickname: "neo"}

	t.Run("пусто", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/tasks/"+itoa(taskID)+"/participants/count", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.ParticipantCountDTO](t, rec)
		if got.Count != 0 {
			t.Fatalf("count = %d, ожидается 0", got.Count)
		}
	})

	t.Run("после join", func(t *testing.T) {
		if rec := doAs(t, mux, user, http.MethodPost, "/api/tasks/"+itoa(taskID)+"/participants", ""); rec.Code != http.StatusNoContent {
			t.Fatalf("join: статус %d", rec.Code)
		}
		rec := do(t, mux, http.MethodGet, "/api/tasks/"+itoa(taskID)+"/participants/count", "")
		got := decode[dto.ParticipantCountDTO](t, rec)
		if got.Count != 1 {
			t.Fatalf("count = %d, ожидается 1", got.Count)
		}
	})

	t.Run("задача не найдена", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/tasks/999/participants/count", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		msg := decodeErrorMessage(t, rec)
		if msg != "задача не найдена" || !strings.Contains(msg, "не найдена") {
			t.Fatalf("error = %q, ожидается %q с подстрокой %q", msg, "задача не найдена", "не найдена")
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/tasks/abc/participants/count", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		assertErrorBody(t, rec, "некорректный идентификатор")
	})

	t.Run("осиротевшая строка", func(t *testing.T) {
		orphanTask := insertTask(t, db, "Осиротевшая")
		if _, err := db.Exec(
			`INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)`, orphanTask, 999,
		); err != nil {
			t.Fatalf("вставить осиротевшую строку: %v", err)
		}
		rec := do(t, mux, http.MethodGet, "/api/tasks/"+itoa(orphanTask)+"/participants/count", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.ParticipantCountDTO](t, rec)
		if got.Count != 0 {
			t.Fatalf("count = %d, ожидается 0", got.Count)
		}
	})

	t.Run("удалённая задача", func(t *testing.T) {
		deletedTask := insertTask(t, db, "Удалённая")
		if _, err := db.Exec(
			`INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)`, deletedTask, 999,
		); err != nil {
			t.Fatalf("вставить осиротевшую строку: %v", err)
		}
		markTaskDeleted(t, db, deletedTask)
		rec := do(t, mux, http.MethodGet, "/api/tasks/"+itoa(deletedTask)+"/participants/count", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		assertErrorBody(t, rec, "задача не найдена")
	})
}

func TestParticipantsMe(t *testing.T) {
	mux, db := newTestMux(t)
	insertUser(t, db, 1)
	taskID := insertTask(t, db, "Задача")
	user := authmodel.User{ID: 1, Nickname: "neo"}
	meURL := "/api/tasks/" + itoa(taskID) + "/participants/me"

	t.Run("без пользователя", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, meURL, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		assertErrorBody(t, rec, "не авторизован")
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks/abc/participants/me", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		assertErrorBody(t, rec, "некорректный идентификатор")
	})

	t.Run("не участник", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, meURL, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.ParticipantStatusDTO](t, rec)
		if got.IsParticipant {
			t.Fatal("is_participant = true, ожидается false")
		}
	})

	t.Run("участник", func(t *testing.T) {
		if rec := doAs(t, mux, user, http.MethodPost, "/api/tasks/"+itoa(taskID)+"/participants", ""); rec.Code != http.StatusNoContent {
			t.Fatalf("join: статус %d", rec.Code)
		}
		rec := doAs(t, mux, user, http.MethodGet, meURL, "")
		got := decode[dto.ParticipantStatusDTO](t, rec)
		if !got.IsParticipant {
			t.Fatal("is_participant = false, ожидается true")
		}
	})

	t.Run("отсутствующий пользователь и осиротевшая строка", func(t *testing.T) {
		orphanURL := "/api/tasks/" + itoa(taskID) + "/participants/me"
		if _, err := db.Exec(
			`INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)`, taskID, 2,
		); err != nil {
			t.Fatalf("вставить осиротевшую строку: %v", err)
		}
		missingUser := authmodel.User{ID: 2, Nickname: "missing"}
		rec := doAs(t, mux, missingUser, http.MethodGet, orphanURL, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.ParticipantStatusDTO](t, rec)
		if got.IsParticipant {
			t.Fatal("is_participant = true, ожидается false")
		}
	})

	t.Run("задача не найдена", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks/999/participants/me", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		assertErrorBody(t, rec, taskNotFoundMessage)
	})

	t.Run("удалённая задача", func(t *testing.T) {
		deletedTask := insertTask(t, db, "Удалённая")
		markTaskDeleted(t, db, deletedTask)
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks/"+itoa(deletedTask)+"/participants/me", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		assertErrorBody(t, rec, taskNotFoundMessage)
	})
}

func TestParticipantsJoin(t *testing.T) {
	mux, db := newTestMux(t)
	insertUser(t, db, 1)
	taskID := insertTask(t, db, "Задача")
	user := authmodel.User{ID: 1, Nickname: "neo"}
	joinURL := "/api/tasks/" + itoa(taskID) + "/participants"

	t.Run("join", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodPost, joinURL, "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
	})

	t.Run("повторный join идемпотентен", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodPost, joinURL, "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
	})

	t.Run("задача не найдена", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodPost, "/api/tasks/999/participants", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		assertErrorBody(t, rec, "задача не найдена")
	})

	t.Run("удалённая задача", func(t *testing.T) {
		deletedTask := insertTask(t, db, "Удалённая")
		markTaskDeleted(t, db, deletedTask)
		rec := doAs(t, mux, user, http.MethodPost, "/api/tasks/"+itoa(deletedTask)+"/participants", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		assertErrorBody(t, rec, "задача не найдена")
	})

	t.Run("отсутствующий пользователь", func(t *testing.T) {
		missingUser := authmodel.User{ID: 2, Nickname: "missing"}
		rec := doAs(t, mux, missingUser, http.MethodPost, joinURL, "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		assertErrorBody(t, rec, "некорректные данные участника")
	})

	t.Run("удалённая задача и отсутствующий пользователь", func(t *testing.T) {
		deletedTask := insertTask(t, db, "Удалённая-2")
		markTaskDeleted(t, db, deletedTask)
		missingUser := authmodel.User{ID: 2, Nickname: "missing"}
		rec := doAs(t, mux, missingUser, http.MethodPost, "/api/tasks/"+itoa(deletedTask)+"/participants", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		assertErrorBody(t, rec, taskNotFoundMessage)
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodPost, "/api/tasks/abc/participants", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		assertErrorBody(t, rec, "некорректный идентификатор")
	})

	t.Run("без пользователя", func(t *testing.T) {
		rec := do(t, mux, http.MethodPost, joinURL, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "не авторизован" {
			t.Fatalf("error = %q, ожидается %q", body["error"], "не авторизован")
		}
	})
}

func TestParticipantsLeave(t *testing.T) {
	mux, db := newTestMux(t)
	insertUser(t, db, 1)
	taskID := insertTask(t, db, "Задача")
	user := authmodel.User{ID: 1, Nickname: "neo"}
	joinURL := "/api/tasks/" + itoa(taskID) + "/participants"

	if rec := doAs(t, mux, user, http.MethodPost, joinURL, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("подготовить join: статус %d", rec.Code)
	}

	t.Run("leave", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodDelete, joinURL, "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
	})

	t.Run("повторный leave идемпотентен", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodDelete, joinURL, "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
	})

	t.Run("задача не найдена", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodDelete, "/api/tasks/999/participants", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		assertErrorBody(t, rec, taskNotFoundMessage)
	})

	t.Run("удалённая задача", func(t *testing.T) {
		deletedTask := insertTask(t, db, "Удалённая")
		markTaskDeleted(t, db, deletedTask)
		rec := doAs(t, mux, user, http.MethodDelete, "/api/tasks/"+itoa(deletedTask)+"/participants", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		assertErrorBody(t, rec, taskNotFoundMessage)
	})

	t.Run("отсутствующий пользователь на живой задаче", func(t *testing.T) {
		missingUser := authmodel.User{ID: 2, Nickname: "missing"}
		rec := doAs(t, mux, missingUser, http.MethodDelete, joinURL, "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodDelete, "/api/tasks/abc/participants", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		assertErrorBody(t, rec, "некорректный идентификатор")
	})

	t.Run("без пользователя", func(t *testing.T) {
		rec := do(t, mux, http.MethodDelete, joinURL, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "не авторизован" {
			t.Fatalf("error = %q, ожидается %q", body["error"], "не авторизован")
		}
	})
}

func TestParticipantsConflict(t *testing.T) {
	user := authmodel.User{ID: 1, Nickname: "neo"}
	tests := []struct {
		name     string
		method   string
		target   string
		withUser bool
	}{
		{"количество участников", http.MethodGet, "/api/tasks/1/participants/count", false},
		{"статус участия", http.MethodGet, "/api/tasks/1/participants/me", true},
		{"вступление", http.MethodPost, "/api/tasks/1/participants", true},
		{"выход", http.MethodDelete, "/api/tasks/1/participants", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := New(nil)
			ctrl.svc = &fakeParticipantsService{err: fmt.Errorf("%w: detail", partsvc.ErrConflict)}
			mux := http.NewServeMux()
			ctrl.Register(mux)

			var rec *httptest.ResponseRecorder
			if tc.withUser {
				rec = doAs(t, mux, user, tc.method, tc.target, "")
			} else {
				rec = do(t, mux, tc.method, tc.target, "")
			}
			if rec.Code != http.StatusConflict {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
			}
			assertErrorBody(t, rec, "конфликт при обновлении участников")
		})
	}
}

func TestParticipantsInternalError(t *testing.T) {
	mux, db := newTestMux(t)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}
	user := authmodel.User{ID: 1, Nickname: "neo"}

	tests := []struct {
		name      string
		method    string
		target    string
		withUser  bool
		wantError string
	}{
		{"количество участников", http.MethodGet, "/api/tasks/1/participants/count", false, "internal error"},
		{"статус участия", http.MethodGet, "/api/tasks/1/participants/me", true, "internal error"},
		{"вступление", http.MethodPost, "/api/tasks/1/participants", true, "internal error"},
		{"выход", http.MethodDelete, "/api/tasks/1/participants", true, "internal error"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var rec *httptest.ResponseRecorder
			if tc.withUser {
				rec = doAs(t, mux, user, tc.method, tc.target, "")
			} else {
				rec = do(t, mux, tc.method, tc.target, "")
			}
			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
			}
			raw := rec.Body.String()
			body := decode[map[string]string](t, rec)
			if len(body) != 1 || body["error"] != tc.wantError {
				t.Fatalf("тело = %v, ожидается error=%q", body, tc.wantError)
			}
			lower := strings.ToLower(raw)
			for _, forbidden := range []string{"sql", "closed", "participants:", "count participants", "check participant", "add participant", "remove participant"} {
				if strings.Contains(lower, forbidden) || strings.Contains(raw, forbidden) {
					t.Fatalf("в теле найдено %q: %q", forbidden, raw)
				}
			}
		})
	}
}

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		want        int
		wantMessage string
	}{
		{"не найдено", partsvc.ErrNotFound, http.StatusNotFound, "задача не найдена"},
		{"невалидный ввод", partsvc.ErrInvalidInput, http.StatusBadRequest, "некорректные данные участника"},
		{"конфликт", partsvc.ErrConflict, http.StatusConflict, "конфликт при обновлении участников"},
		{"обёрнутый конфликт", fmt.Errorf("%w: detail", partsvc.ErrConflict), http.StatusConflict, "конфликт при обновлении участников"},
		{"непредвиденная", errors.New("boom"), http.StatusInternalServerError, "internal error"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeServiceError(rec, tc.err)

			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, tc.want)
			}
			raw := rec.Body.String()
			assertErrorBody(t, rec, tc.wantMessage)
			if strings.Contains(raw, "boom") || strings.Contains(raw, "task_participants:") {
				t.Fatalf("тело содержит внутреннюю ошибку: %s", raw)
			}
		})
	}
}

func TestParticipantsInternalErrorBody(t *testing.T) {
	mux, db := newTestMux(t)
	user := authmodel.User{ID: 1, Nickname: "neo"}
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	rec := doAs(t, mux, user, http.MethodPost, "/api/tasks/1/participants", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
	}
	assertErrorBody(t, rec, "internal error")
}
