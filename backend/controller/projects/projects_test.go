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
	model "backend/model/projects"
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

func jsonBody(t *testing.T, value any) string {
	t.Helper()

	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("сериализовать json: %v", err)
	}
	return string(data)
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

func getProjectVersion(t *testing.T, h http.Handler, id int64) string {
	t.Helper()

	rec := do(t, h, http.MethodGet, "/api/projects/"+itoa(id), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("получить проект: статус = %d, ожидается %d", rec.Code, http.StatusOK)
	}
	p := decode[dto.ProjectDTO](t, rec)
	if p.Version == "" {
		t.Fatal("версия проекта пуста")
	}
	return p.Version
}

func currentUpdatedAt(t *testing.T, db *sql.DB, id int64) string {
	t.Helper()

	var updatedAt string
	if err := db.QueryRow("SELECT updated_at FROM projects WHERE id = ?", id).Scan(&updatedAt); err != nil {
		t.Fatalf("прочитать updated_at: %v", err)
	}
	return updatedAt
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
	assertErrorBody(t, rec, "некорректные параметры запроса")
}

func TestProjectsCreate(t *testing.T) {
	t.Run("успешное создание", func(t *testing.T) {
		mux, _ := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/projects", `{"name":"Проект","priority":2}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		got := decode[dto.ProjectDTO](t, rec)
		if got.ID == 0 || got.Name != "Проект" || got.Priority != 2 || got.Version == "" {
			t.Fatalf("ответ = %+v, ожидается непустой id, version и совпадающие поля", got)
		}
		getRec := do(t, mux, http.MethodGet, "/api/projects/"+itoa(got.ID), "")
		if getRec.Code != http.StatusOK {
			t.Fatalf("GET после создания: статус = %d", getRec.Code)
		}
		fetched := decode[dto.ProjectDTO](t, getRec)
		if fetched.Version != got.Version {
			t.Fatalf("версия создания = %q, версия GET = %q", got.Version, fetched.Version)
		}
	})

	tests := []struct {
		name string
		body string
	}{
		{"пустое имя", `{"name":"","priority":1}`},
		{"пробельное имя", `{"name":"   ","priority":1}`},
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
			assertErrorBody(t, rec, "некорректные данные проекта")
		})
	}

	t.Run("битый json", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPost, "/api/projects", `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		assertErrorBody(t, rec, "некорректное тело запроса")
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
		if got.ID != id || got.Version == "" {
			t.Fatalf("id = %d, version = %q, ожидается id %d и непустая версия", got.ID, got.Version, id)
		}
	})

	t.Run("не найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/projects/999", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		msg := decodeErrorMessage(t, rec)
		if msg != "проект не найден" || !strings.Contains(msg, "не найден") {
			t.Fatalf("error = %q, ожидается %q с подстрокой %q", msg, "проект не найден", "не найден")
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodGet, "/api/projects/abc", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

type fakeProjectsService struct {
	projects           []*model.Project
	total              int64
	listWithTotalErr   error
	listWithTotalCalls int
}

func (f *fakeProjectsService) ListPagedWithTotal(int, int, string) ([]*model.Project, int64, error) {
	f.listWithTotalCalls++
	if f.listWithTotalErr != nil {
		return nil, 0, f.listWithTotalErr
	}
	return f.projects, f.total, nil
}

func (f *fakeProjectsService) CreateWithVersion(model.CreateProjectInput) (model.Project, string, error) {
	return model.Project{}, "", errors.New("unexpected create")
}

func (f *fakeProjectsService) GetByIDWithVersion(int64) (model.Project, string, error) {
	return model.Project{}, "", errors.New("unexpected get")
}

func (f *fakeProjectsService) Save(int64, model.UpdateProjectInput, *[]int64, *string) (model.Project, string, error) {
	return model.Project{}, "", errors.New("unexpected save")
}

func (f *fakeProjectsService) Delete(int64) error {
	return errors.New("unexpected delete")
}

func TestProjectsListWithTotalError(t *testing.T) {
	fake := &fakeProjectsService{
		projects:         []*model.Project{{ID: 1, Name: "Проект"}},
		listWithTotalErr: errors.New("SQLITE error: boom"),
	}
	ctrl := &ProjectsController{svc: fake}
	mux := http.NewServeMux()
	ctrl.Register(mux)

	rec := do(t, mux, http.MethodGet, "/api/projects", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
	}
	raw := rec.Body.String()
	body := decode[map[string]string](t, rec)
	if len(body) != 1 || body["error"] != "internal error" {
		t.Fatalf("тело = %v, ожидается только internal error", body)
	}
	for _, forbidden := range []string{"SQLITE", "boom", "items"} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("в теле найдено %q: %q", forbidden, raw)
		}
	}
	if fake.listWithTotalCalls != 1 {
		t.Fatalf("ListPagedWithTotal вызван %d раз, ожидается 1", fake.listWithTotalCalls)
	}
}

func TestProjectsListConflict(t *testing.T) {
	fake := &fakeProjectsService{
		listWithTotalErr: fmt.Errorf("%w: detail", svc.ErrConflict),
	}
	ctrl := &ProjectsController{svc: fake}
	mux := http.NewServeMux()
	ctrl.Register(mux)

	rec := do(t, mux, http.MethodGet, "/api/projects", "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
	}
	assertErrorBody(t, rec, "конфликт версий проекта")
	if fake.listWithTotalCalls != 1 {
		t.Fatalf("ListPagedWithTotal вызван %d раз, ожидается 1", fake.listWithTotalCalls)
	}
}

func TestProjectsDatabaseErrors(t *testing.T) {
	tests := []struct {
		name   string
		method string
		target string
		body   string
	}{
		{"список", http.MethodGet, "/api/projects", ""},
		{"создание", http.MethodPost, "/api/projects", `{"name":"Проект","priority":1}`},
		{"получение", http.MethodGet, "/api/projects/1", ""},
		{"обновление", http.MethodPut, "/api/projects/1", `{"description":"новое"}`},
		{"замена задач", http.MethodPut, "/api/projects/1/tasks", `{"task_ids":[],"expected_version":"v"}`},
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
		name        string
		err         error
		want        int
		wantMessage string
		forbidden   []string
	}{
		{"не найдено", svc.ErrNotFound, http.StatusNotFound, "проект не найден", nil},
		{"обёрнутое не найдено", fmt.Errorf("%w: detail", svc.ErrNotFound), http.StatusNotFound, "проект не найден", []string{"detail", "projects:"}},
		{"невалидный ввод", svc.ErrInvalidInput, http.StatusBadRequest, "некорректные данные проекта", nil},
		{"обёрнутый невалидный ввод", fmt.Errorf("%w: detail", svc.ErrInvalidInput), http.StatusBadRequest, "некорректные данные проекта", []string{"detail", "projects:"}},
		{"конфликт", svc.ErrConflict, http.StatusConflict, "конфликт версий проекта", nil},
		{"обёрнутый конфликт", fmt.Errorf("%w: detail", svc.ErrConflict), http.StatusConflict, "конфликт версий проекта", []string{"detail", "projects:"}},
		{"непредвиденная", errors.New("boom"), http.StatusInternalServerError, "internal error", []string{"boom"}},
		{"sql-подобная", errors.New("SQLITE_ERROR: no such table: projects"), http.StatusInternalServerError, "internal error", []string{"SQLITE", "SQL", "no such table"}},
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
			for _, forbidden := range tc.forbidden {
				if strings.Contains(raw, forbidden) {
					t.Fatalf("в теле найдено %q: %q", forbidden, raw)
				}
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
		"SELECT COUNT(*) FROM project_tasks WHERE project_id = ? AND deleted = 0", projectID,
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
			got.Priority != 1 || got.TaskCount != 1 || got.UpdatedAt == "" || got.Version == "" {
			t.Fatalf("ответ = %+v, ожидается обновлённый проект с агрегатами и версией", got)
		}
	})

	tests := []struct {
		name        string
		body        string
		wantMessage string
	}{
		{"пустое тело", `{}`, projectsInvalidInputMessage},
		{"пустое имя", `{"name":""}`, projectsInvalidInputMessage},
		{"пробельное имя", `{"name":"   "}`, projectsInvalidInputMessage},
		{"priority=0", `{"priority":0}`, projectsInvalidInputMessage},
		{"priority=4", `{"priority":4}`, projectsInvalidInputMessage},
		{"битый json", `{`, projectsInvalidBodyMessage},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, db := newTestMux(t)
			id := insertProject(t, db, "Проект")
			rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id), tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
			assertErrorBody(t, rec, tc.wantMessage)
		})
	}

	t.Run("невалидный id", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/projects/abc", `{"name":"x"}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		assertErrorBody(t, rec, "некорректный идентификатор проекта")
	})

	t.Run("не найден", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/projects/999", `{"name":"x"}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		msg := decodeErrorMessage(t, rec)
		if msg != "проект не найден" || !strings.Contains(msg, "не найден") {
			t.Fatalf("error = %q, ожидается %q с подстрокой %q", msg, "проект не найден", "не найден")
		}
	})
}

func TestProjectsInternalErrorBody(t *testing.T) {
	mux, db := newTestMux(t)
	id := insertProject(t, db, "Проект")
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	rec := do(t, mux, http.MethodGet, "/api/projects/"+itoa(id), "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
	}
	assertErrorBody(t, rec, "internal error")
}

func TestProjectsReplaceTasks(t *testing.T) {
	t.Run("привязка задач", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		a := insertTask(t, db, "A", false)
		b := insertTask(t, db, "B", false)
		version := getProjectVersion(t, mux, id)

		body := jsonBody(t, map[string]any{"task_ids": []int64{a, b}, "expected_version": version})
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", body)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		got := decode[dto.ProjectDTO](t, rec)
		if got.ID != id || got.TaskCount != 2 || got.UpdatedAt == "" || got.Version == "" || got.Version == version {
			t.Fatalf("ответ = %+v, ожидается проект с 2 задачами и новой версией", got)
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
		version := getProjectVersion(t, mux, id)

		body := jsonBody(t, map[string]any{"task_ids": []int64{b, c}, "expected_version": version})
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
		version := getProjectVersion(t, mux, id)

		body := jsonBody(t, map[string]any{"task_ids": []int64{}, "expected_version": version})
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", body)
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
		version := getProjectVersion(t, mux, id)

		firstBody := jsonBody(t, map[string]any{"task_ids": []int64{taskID}, "expected_version": version})
		first := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", firstBody)
		if first.Code != http.StatusOK {
			t.Fatalf("первый статус = %d, ожидается %d", first.Code, http.StatusOK)
		}
		firstProject := decode[dto.ProjectDTO](t, first)
		secondBody := jsonBody(t, map[string]any{"task_ids": []int64{taskID}, "expected_version": firstProject.Version})
		second := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", secondBody)
		if second.Code != http.StatusOK {
			t.Fatalf("повторный статус = %d, ожидается %d", second.Code, http.StatusOK)
		}
		got := decode[dto.ProjectDTO](t, second)
		if got.TaskCount != 1 || countProjectTaskLinks(t, db, id) != 1 {
			t.Fatalf("TaskCount = %d, связей = %d, ожидается 1", got.TaskCount, countProjectTaskLinks(t, db, id))
		}
	})

	tests := []struct {
		name        string
		body        string
		wantMessage string
	}{
		{"без task_ids", `{}`, projectsInvalidInputMessage},
		{"task_ids null", `{"task_ids":null}`, projectsInvalidInputMessage},
		{"битый json", `{`, projectsInvalidBodyMessage},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, db := newTestMux(t)
			id := insertProject(t, db, "Проект")
			rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
			assertErrorBody(t, rec, tc.wantMessage)
		})
	}

	t.Run("невалидный id", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/projects/abc/tasks", `{"task_ids":[]}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		assertErrorBody(t, rec, projectsInvalidIDMessage)
	})

	t.Run("несуществующий проект", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPut, "/api/projects/999/tasks", `{"task_ids":[],"expected_version":"v"}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
		assertErrorBody(t, rec, projectsNotFoundMessage)
	})

	t.Run("задача другого проекта", func(t *testing.T) {
		mux, db := newTestMux(t)
		p1 := insertProject(t, db, "p1")
		p2 := insertProject(t, db, "p2")
		foreign := insertTask(t, db, "Чужая", false)
		linkTaskToProject(t, db, p2, foreign)
		version := getProjectVersion(t, mux, p1)

		body := jsonBody(t, map[string]any{"task_ids": []int64{foreign}, "expected_version": version})
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(p1)+"/tasks", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		assertErrorBody(t, rec, projectsInvalidInputMessage)
	})

	t.Run("неизвестная задача", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		version := getProjectVersion(t, mux, id)
		body := jsonBody(t, map[string]any{"task_ids": []int64{999}, "expected_version": version})
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		assertErrorBody(t, rec, projectsInvalidInputMessage)
	})

	t.Run("удалённая задача", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		deleted := insertTask(t, db, "Удалённая", true)
		version := getProjectVersion(t, mux, id)
		body := jsonBody(t, map[string]any{"task_ids": []int64{deleted}, "expected_version": version})
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		assertErrorBody(t, rec, projectsInvalidInputMessage)
	})

	t.Run("без expected_version", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		taskID := insertTask(t, db, "A", false)
		body := jsonBody(t, map[string]any{"task_ids": []int64{taskID}})
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		assertErrorBody(t, rec, projectsInvalidInputMessage)
	})

	t.Run("устаревшая версия", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		a := insertTask(t, db, "A", false)
		b := insertTask(t, db, "B", false)
		linkTaskToProject(t, db, id, a)
		oldVersion := getProjectVersion(t, mux, id)
		firstBody := jsonBody(t, map[string]any{"task_ids": []int64{a, b}, "expected_version": oldVersion})
		first := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", firstBody)
		if first.Code != http.StatusOK {
			t.Fatalf("первое изменение: статус = %d", first.Code)
		}

		staleBody := jsonBody(t, map[string]any{"task_ids": []int64{a}, "expected_version": oldVersion})
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id)+"/tasks", staleBody)
		if rec.Code != http.StatusConflict {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
		}
		if body := rec.Body.String(); strings.Contains(body, "SQLITE") || strings.Contains(body, "UNIQUE") || strings.Contains(body, "projects: conflict") {
			t.Fatalf("неожиданное тело конфликта: %s", body)
		}
		assertErrorBody(t, rec, "конфликт версий проекта")
		if countProjectTaskLinks(t, db, id) != 2 {
			t.Fatalf("связей = %d, ожидается 2", countProjectTaskLinks(t, db, id))
		}
	})
}

func TestProjectsCombinedUpdate(t *testing.T) {
	t.Run("поля и задачи одной транзакцией", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		a := insertTask(t, db, "A", false)
		b := insertTask(t, db, "B", false)
		linkTaskToProject(t, db, id, a)
		if _, err := db.Exec("UPDATE projects SET updated_at = '2000-01-01T00:00:00Z' WHERE id = ?", id); err != nil {
			t.Fatalf("выставить старое updated_at: %v", err)
		}
		version := getProjectVersion(t, mux, id)
		body := jsonBody(t, map[string]any{
			"name":             "Новое имя",
			"description":      "Новое описание",
			"priority":         3,
			"task_ids":         []int64{b},
			"expected_version": version,
		})
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id), body)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		got := decode[dto.ProjectDTO](t, rec)
		if got.Name != "Новое имя" || got.Description != "Новое описание" || got.Priority != 3 ||
			got.TaskCount != 1 || got.Version == "" || got.Version == version || got.UpdatedAt == "" {
			t.Fatalf("ответ = %+v", got)
		}
		if currentUpdatedAt(t, db, id) == "2000-01-01T00:00:00Z" {
			t.Fatal("updated_at не обновился")
		}
		if countProjectTaskLinks(t, db, id) != 1 {
			t.Fatalf("связей = %d, ожидается 1", countProjectTaskLinks(t, db, id))
		}
		var linked int64
		if err := db.QueryRow("SELECT task_id FROM project_tasks WHERE project_id = ? AND deleted = 0", id).Scan(&linked); err != nil {
			t.Fatalf("прочитать связь: %v", err)
		}
		if linked != b {
			t.Fatalf("привязана задача %d, ожидается %d", linked, b)
		}
	})

	t.Run("ошибка задачи откатывает поля", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		a := insertTask(t, db, "A", false)
		linkTaskToProject(t, db, id, a)
		if _, err := db.Exec("UPDATE projects SET description = 'старое', updated_at = '2000-01-01T00:00:00Z' WHERE id = ?", id); err != nil {
			t.Fatalf("подготовить проект: %v", err)
		}
		version := getProjectVersion(t, mux, id)
		body := jsonBody(t, map[string]any{
			"name":             "Должно откатиться",
			"description":      "новое",
			"task_ids":         []int64{a, 999},
			"expected_version": version,
		})
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id), body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		var name, description, updatedAt string
		if err := db.QueryRow("SELECT name, description, updated_at FROM projects WHERE id = ?", id).Scan(&name, &description, &updatedAt); err != nil {
			t.Fatalf("прочитать проект: %v", err)
		}
		if name != "Проект" || description != "старое" || updatedAt != "2000-01-01T00:00:00Z" {
			t.Fatalf("проект изменился после отката: name=%q description=%q updated_at=%q", name, description, updatedAt)
		}
		if countProjectTaskLinks(t, db, id) != 1 {
			t.Fatalf("связи изменились после отката: %d", countProjectTaskLinks(t, db, id))
		}
	})

	t.Run("устаревшая версия не меняет проект", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		a := insertTask(t, db, "A", false)
		linkTaskToProject(t, db, id, a)
		oldVersion := getProjectVersion(t, mux, id)
		first := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id), `{"description":"первое"}`)
		if first.Code != http.StatusOK {
			t.Fatalf("первое обновление: статус = %d", first.Code)
		}
		if _, err := db.Exec("UPDATE projects SET updated_at = '2000-01-01T00:00:00Z' WHERE id = ?", id); err != nil {
			t.Fatalf("выставить старое updated_at: %v", err)
		}
		body := jsonBody(t, map[string]any{
			"name":             "Второе",
			"task_ids":         []int64{},
			"expected_version": oldVersion,
		})
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id), body)
		if rec.Code != http.StatusConflict {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
		}
		if body := rec.Body.String(); strings.Contains(body, "SQLITE") || strings.Contains(body, "UNIQUE") || strings.Contains(body, "projects: conflict") {
			t.Fatalf("неожиданное тело конфликта: %s", body)
		}
		assertErrorBody(t, rec, "конфликт версий проекта")
		var name, description string
		if err := db.QueryRow("SELECT name, description FROM projects WHERE id = ?", id).Scan(&name, &description); err != nil {
			t.Fatalf("прочитать проект: %v", err)
		}
		if name != "Проект" || description != "первое" {
			t.Fatalf("проект изменился после конфликта: name=%q description=%q", name, description)
		}
		if currentUpdatedAt(t, db, id) != "2000-01-01T00:00:00Z" {
			t.Fatalf("updated_at изменился после конфликта: %q", currentUpdatedAt(t, db, id))
		}
		if countProjectTaskLinks(t, db, id) != 1 {
			t.Fatalf("связи изменились после конфликта: %d", countProjectTaskLinks(t, db, id))
		}
	})

	t.Run("без expected_version при task_ids", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id), `{"name":"Новое","task_ids":[]}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		var name string
		if err := db.QueryRow("SELECT name FROM projects WHERE id = ?", id).Scan(&name); err != nil {
			t.Fatalf("прочитать имя: %v", err)
		}
		if name != "Проект" {
			t.Fatalf("имя изменилось: %q", name)
		}
	})

	t.Run("поля без task_ids с неверной версией", func(t *testing.T) {
		mux, db := newTestMux(t)
		id := insertProject(t, db, "Проект")
		rec := do(t, mux, http.MethodPut, "/api/projects/"+itoa(id), `{"name":"Новое","expected_version":"неверная"}`)
		if rec.Code != http.StatusConflict {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
		}
		assertErrorBody(t, rec, "конфликт версий проекта")
		var name string
		if err := db.QueryRow("SELECT name FROM projects WHERE id = ?", id).Scan(&name); err != nil {
			t.Fatalf("прочитать имя: %v", err)
		}
		if name != "Проект" {
			t.Fatalf("имя изменилось: %q", name)
		}
	})
}
