package task_participants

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

// newTestMux собирает реальную проводку участников задач на in-memory БД.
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

// do отправляет запрос через mux и возвращает recorder.
func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// doAs отправляет запрос с аутентифицированным пользователем в контексте.
func doAs(t *testing.T, h http.Handler, user authmodel.User, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req = req.WithContext(lib.WithUser(req.Context(), user))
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

// insertTask вставляет задачу напрямую и возвращает её id.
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

// itoa переводит id в строку.
func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func TestParticipantsCount(t *testing.T) {
	mux, db := newTestMux(t)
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
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/tasks/abc/participants/count", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestParticipantsMe(t *testing.T) {
	mux, db := newTestMux(t)
	taskID := insertTask(t, db, "Задача")
	user := authmodel.User{ID: 1, Nickname: "neo"}
	meURL := "/api/tasks/" + itoa(taskID) + "/participants/me"

	t.Run("без пользователя", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, meURL, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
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
}

func TestParticipantsJoin(t *testing.T) {
	mux, db := newTestMux(t)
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
	})
}

func TestParticipantsLeave(t *testing.T) {
	mux, db := newTestMux(t)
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
	})
}

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"не найдено", partsvc.ErrNotFound, http.StatusNotFound},
		{"невалидный ввод", partsvc.ErrInvalidInput, http.StatusBadRequest},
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
