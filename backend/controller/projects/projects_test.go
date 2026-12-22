package projects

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
	repo "backend/repository/projects"
	svc "backend/services/projects"
)

func newTestMux(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	ctrl := New(svc.New(repo.New(db)))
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

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil {
		t.Fatalf("декодировать тело: %v (body=%q)", err, rec.Body.String())
	}
	return v
}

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

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func insertTask(t *testing.T, db *sql.DB, name string, deleted bool) int64 {
	t.Helper()

	deletedFlag := 0
	if deleted {
		deletedFlag = 1
	}
	res, err := db.Exec(
		`INSERT INTO tasks (name, icon_item_name, item_count, target_item_count, deleted) VALUES (?, 'minecraft:stick', 0, 0, ?)`,
		name, deletedFlag,
	)
	if err != nil {
		t.Fatalf("вставить задачу: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id задачи: %v", err)
	}
	return id
}

func linkTaskToProject(t *testing.T, db *sql.DB, projectID, taskID int64) {
	t.Helper()

	if _, err := db.Exec(
		"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
		projectID, taskID,
	); err != nil {
		t.Fatalf("связать задачу %d с проектом %d: %v", taskID, projectID, err)
	}
}

func countProjectTaskLinks(t *testing.T, db *sql.DB, projectID int64) int {
	t.Helper()

	var count int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM project_tasks WHERE project_id = ?", projectID,
	).Scan(&count); err != nil {
		t.Fatalf("посчитать связи проекта: %v", err)
	}
	return count
}

func TestProjectsUpdate(t *testing.T) {
	t.Run("частичное обновление", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		taskID := insertTask(t, db, "Задача", false)
		linkTaskToProject(t, db, id, taskID)

		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id), `{"description":"новое описание"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.ProjectDTO](t, rec)
		if got.ID != id || got.Name != "Проект" || got.Description != "новое описание" ||
			got.Priority != 1 || got.TaskCount != 1 || got.UpdatedAt == "" {
			t.Fatalf("ответ = %+v, ожидается обновлённый проект с агрегатами", got)
		}
	})

	tests := []struct {
		name string
		body string
	}{
		{"пустое тело", `{}`},
		{"пустое имя", `{"name":""}`},
		{"priority=0", `{"priority":0}`},
		{"priority=4", `{"priority":4}`},
		{"битый json", `{`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, db := newTestMux(t)
			id := insertProject(t, db, "Проект")
			rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id), tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
		})
	}

	t.Run("невалидный id", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/projects/abc", `{"name":"x"}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("не найден", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/projects/999", `{"name":"x"}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})
}

func TestProjectsReplaceTasks(t *testing.T) {
	t.Run("привязка задач", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		a := insertTask(t, db, "A", false)
		b := insertTask(t, db, "B", false)

		body := fmt.Sprintf(`{"task_ids":[%d,%d]}`, a, b)
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", body)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		got := decode[dto.ProjectDTO](t, rec)
		if got.ID != id || got.TaskCount != 2 || got.UpdatedAt == "" {
			t.Fatalf("ответ = %+v, ожидается проект с 2 задачами", got)
		}
		if countProjectTaskLinks(t, db, id) != 2 {
			t.Fatalf("связей = %d, ожидается 2", countProjectTaskLinks(t, db, id))
		}
	})

	t.Run("замена набора", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		a := insertTask(t, db, "A", false)
		b := insertTask(t, db, "B", false)
		c := insertTask(t, db, "C", false)
		linkTaskToProject(t, db, id, a)
		linkTaskToProject(t, db, id, b)

		body := fmt.Sprintf(`{"task_ids":[%d,%d]}`, b, c)
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", body)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.ProjectDTO](t, rec)
		if got.TaskCount != 2 {
			t.Fatalf("TaskCount = %d, ожидается 2", got.TaskCount)
		}
		if countProjectTaskLinks(t, db, id) != 2 {
			t.Fatalf("связей = %d, ожидается 2", countProjectTaskLinks(t, db, id))
		}
	})

	t.Run("пустой набор отвязывает все", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		taskID := insertTask(t, db, "A", false)
		linkTaskToProject(t, db, id, taskID)

		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", `{"task_ids":[]}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.ProjectDTO](t, rec)
		if got.TaskCount != 0 {
			t.Fatalf("TaskCount = %d, ожидается 0", got.TaskCount)
		}
		if countProjectTaskLinks(t, db, id) != 0 {
			t.Fatalf("связей = %d, ожидается 0", countProjectTaskLinks(t, db, id))
		}
	})

	t.Run("идемпотентность", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		taskID := insertTask(t, db, "A", false)
		body := fmt.Sprintf(`{"task_ids":[%d]}`, taskID)

		first := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", body)
		if first.Code != http.StatusOK {
			t.Fatalf("первый статус = %d, ожидается %d", first.Code, http.StatusOK)
		}
		second := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", body)
		if second.Code != http.StatusOK {
			t.Fatalf("повторный статус = %d, ожидается %d", second.Code, http.StatusOK)
		}
		got := decode[dto.ProjectDTO](t, second)
		if got.TaskCount != 1 || countProjectTaskLinks(t, db, id) != 1 {
			t.Fatalf("TaskCount = %d, связей = %d, ожидается 1", got.TaskCount, countProjectTaskLinks(t, db, id))
		}
	})

	tests := []struct {
		name string
		body string
	}{
		{"без task_ids", `{}`},
		{"task_ids null", `{"task_ids":null}`},
		{"битый json", `{`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, db := newTestMux(t)
			id := insertProject(t, db, "Проект")
			rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
		})
	}

	t.Run("невалидный id", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/projects/abc/tasks", `{"task_ids":[]}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("несуществующий проект", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/projects/999/tasks", `{"task_ids":[]}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("задача другого проекта", func(t *testing.T) {
		mux, db := newTestMux(t)
		p1 := insertProject(t, db, "p1")
		p2 := insertProject(t, db, "p2")
		foreign := insertTask(t, db, "Чужая", false)
		linkTaskToProject(t, db, p2, foreign)

		body := fmt.Sprintf(`{"task_ids":[%d]}`, foreign)
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(p1)+"/tasks", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("неизвестная задача", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", `{"task_ids":[999]}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("удалённая задача", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		deleted := insertTask(t, db, "Удалённая", true)
		body := fmt.Sprintf(`{"task_ids":[%d]}`, deleted)
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}
