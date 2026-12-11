package projects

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
	repo "backend/repository/projects"
	svc "backend/services/projects"
)

// newTestMux собирает реальную проводку (repo -> svc -> контроллер) на in-memory БД.
func newTestMux(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	ctrl := New(svc.New(repo.New(db)))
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

// insertProject вставляет проект и возвращает его id.
func insertProject(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()

	res, err := db.Exec(
		`INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES (?, '', '', 1, '')`,
		name)
	if err != nil {
		t.Fatalf("вставить проект: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id проекта: %v", err)
	}
	return id
}

func TestProjectsList(t *testing.T) {
	mux, db := newTestMux(t)

	t.Run("пустая база", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/projects", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		page := decode[dto.ProjectPageDTO](t, rec)
		if page.Total != 0 {
			t.Fatalf("total = %d, ожидается 0", page.Total)
		}
	})

	t.Run("с фильтром по имени", func(t *testing.T) {
		insertProject(t, db, "Альфа")
		insertProject(t, db, "Бета")

		rec := do(t, mux, http.MethodGet, "/api/projects?query=Альфа", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		page := decode[dto.ProjectPageDTO](t, rec)
		if page.Total != 1 {
			t.Fatalf("total = %d, ожидается 1", page.Total)
		}
	})
}

func TestProjectsListBadQuery(t *testing.T) {
	mux, _ := newTestMux(t)

	rec := do(t, mux, http.MethodGet, "/api/projects?page_size=101", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
	}
}

func TestProjectsCreate(t *testing.T) {
	t.Run("успешное создание", func(t *testing.T) {
		mux, _ := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/projects", `{"name":"Проект","priority":2}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		got := decode[dto.ProjectDTO](t, rec)
		if got.ID == 0 || got.Name != "Проект" || got.Priority != 2 {
			t.Fatalf("ответ = %+v, ожидается непустой id и совпадающие поля", got)
		}
	})

	tests := []struct {
		name string
		body string
	}{
		{"пустое имя", `{"name":"","priority":1}`},
		{"priority=0", `{"name":"x","priority":0}`},
		{"priority=4", `{"name":"x","priority":4}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, _ := newTestMux(t)
			rec := do(t, mux, http.MethodPost, "/api/projects", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
		})
	}

	t.Run("битый json", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPost, "/api/projects", `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestProjectsGetByID(t *testing.T) {
	mux, db := newTestMux(t)
	id := insertProject(t, db, "Проект")

	t.Run("найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/projects/"+itoa(id), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.ProjectDTO](t, rec)
		if got.ID != id {
			t.Fatalf("id = %d, ожидается %d", got.ID, id)
		}
	})

	t.Run("не найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/projects/999", "")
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
		})
	}
}

// itoa переводит id в строку.
func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
