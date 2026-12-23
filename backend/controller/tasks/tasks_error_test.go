package tasks

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	authmodel "backend/model/auth"
	model "backend/model/tasks"
	svc "backend/services/tasks"
)

type fakeTasksService struct {
	create                    func(model.CreateTaskInput) (int64, error)
	getByID                   func(int64) (model.Task, error)
	listPaged                 func(int, int) ([]model.Task, error)
	listPagedByUser           func(int, int, int64) ([]model.Task, error)
	listPagedByProject        func(int64, int, int) ([]model.Task, error)
	listPagedByProjectAndUser func(int64, int64, int, int) ([]model.Task, error)
	count                     func() (int64, error)
	countByUser               func(int64) (int64, error)
	countByProject            func(int64) (int64, error)
	countByProjectAndUser     func(int64, int64) (int64, error)
	update                    func(int64, model.UpdateTaskInput) (model.Task, error)
	deposit                   func(int64, int64) (model.Task, error)
	delete                    func(int64) error
}

func (f *fakeTasksService) Create(in model.CreateTaskInput) (int64, error) {
	if f.create == nil {
		panic("unexpected Create call")
	}
	return f.create(in)
}

func (f *fakeTasksService) GetByID(id int64) (model.Task, error) {
	if f.getByID == nil {
		panic("unexpected GetByID call")
	}
	return f.getByID(id)
}

func (f *fakeTasksService) ListPaged(limit, offset int) ([]model.Task, error) {
	if f.listPaged != nil {
		return f.listPaged(limit, offset)
	}
	return nil, nil
}

func (f *fakeTasksService) ListPagedByUser(limit, offset int, userID int64) ([]model.Task, error) {
	if f.listPagedByUser != nil {
		return f.listPagedByUser(limit, offset, userID)
	}
	return nil, nil
}

func (f *fakeTasksService) ListPagedByProject(projectID int64, limit, offset int) ([]model.Task, error) {
	if f.listPagedByProject != nil {
		return f.listPagedByProject(projectID, limit, offset)
	}
	return nil, nil
}

func (f *fakeTasksService) ListPagedByProjectAndUser(projectID, userID int64, limit, offset int) ([]model.Task, error) {
	if f.listPagedByProjectAndUser != nil {
		return f.listPagedByProjectAndUser(projectID, userID, limit, offset)
	}
	return nil, nil
}

func (f *fakeTasksService) Count() (int64, error) {
	if f.count != nil {
		return f.count()
	}
	return 0, nil
}

func (f *fakeTasksService) CountByUser(userID int64) (int64, error) {
	if f.countByUser != nil {
		return f.countByUser(userID)
	}
	return 0, nil
}

func (f *fakeTasksService) CountByProject(projectID int64) (int64, error) {
	if f.countByProject != nil {
		return f.countByProject(projectID)
	}
	return 0, nil
}

func (f *fakeTasksService) CountByProjectAndUser(projectID, userID int64) (int64, error) {
	if f.countByProjectAndUser != nil {
		return f.countByProjectAndUser(projectID, userID)
	}
	return 0, nil
}

func (f *fakeTasksService) Update(id int64, in model.UpdateTaskInput) (model.Task, error) {
	if f.update == nil {
		panic("unexpected Update call")
	}
	return f.update(id, in)
}

func (f *fakeTasksService) Deposit(id int64, count int64) (model.Task, error) {
	if f.deposit == nil {
		panic("unexpected Deposit call")
	}
	return f.deposit(id, count)
}

func (f *fakeTasksService) Delete(id int64) error {
	if f.delete == nil {
		panic("unexpected Delete call")
	}
	return f.delete(id)
}

func newFakeMux(fake tasksService) *http.ServeMux {
	mux := http.NewServeMux()
	(&TasksController{svc: fake}).Register(mux)
	return mux
}

func requireErrorResponse(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantError string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, wantStatus, rec.Body.String())
	}
	body := decode[map[string]string](t, rec)
	if body["error"] != wantError {
		t.Fatalf("error = %q, ожидается %q", body["error"], wantError)
	}
}

func TestTasksInvalidIDErrors(t *testing.T) {
	mux, _ := newTestMux(t)
	tests := []struct {
		name   string
		method string
		target string
		body   string
	}{
		{"обновление с некорректным id", http.MethodPut, "/api/tasks/abc", `{"name":"x"}`},
		{"пополнение с некорректным id", http.MethodPost, "/api/tasks/abc/deposit", `{"count":1}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, mux, tc.method, tc.target, tc.body)
			requireErrorResponse(t, rec, http.StatusBadRequest, "некорректный идентификатор")
		})
	}
}

func TestTasksClosedDatabaseErrors(t *testing.T) {
	tests := []struct {
		name      string
		method    string
		target    string
		body      string
		wantError string
	}{
		{
			"создание",
			http.MethodPost,
			"/api/tasks",
			`{"name":"Чек","is_checkbox":true,"icon_item_name":"minecraft:stick"}`,
			`check item "minecraft:stick": check item exists item="minecraft:stick": sql: database is closed`,
		},
		{"получение", http.MethodGet, "/api/tasks/1", "", "sql: database is closed"},
		{"обновление", http.MethodPut, "/api/tasks/1", `{"name":"Новое"}`, "sql: database is closed"},
		{"пополнение", http.MethodPost, "/api/tasks/1/deposit", `{"count":1}`, "tasks: deposit 1: sql: database is closed"},
		{"удаление", http.MethodDelete, "/api/tasks/1", "", "tasks: delete 1: sql: database is closed"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, db := newTestMux(t)
			if err := db.Close(); err != nil {
				t.Fatalf("закрыть БД: %v", err)
			}
			rec := do(t, mux, tc.method, tc.target, tc.body)
			requireErrorResponse(t, rec, http.StatusInternalServerError, tc.wantError)
		})
	}
}

func TestTasksHandlerConflictErrors(t *testing.T) {
	conflictErr := fmt.Errorf("wrapped: %w", svc.ErrConflict)
	tests := []struct {
		name   string
		method string
		target string
		body   string
		setup  func(*fakeTasksService)
	}{
		{
			"получение",
			http.MethodGet,
			"/api/tasks/1",
			"",
			func(f *fakeTasksService) {
				f.getByID = func(int64) (model.Task, error) { return model.Task{}, conflictErr }
			},
		},
		{
			"обновление",
			http.MethodPut,
			"/api/tasks/1",
			`{"name":"x"}`,
			func(f *fakeTasksService) {
				f.update = func(int64, model.UpdateTaskInput) (model.Task, error) { return model.Task{}, conflictErr }
			},
		},
		{
			"пополнение",
			http.MethodPost,
			"/api/tasks/1/deposit",
			`{"count":1}`,
			func(f *fakeTasksService) {
				f.deposit = func(int64, int64) (model.Task, error) { return model.Task{}, conflictErr }
			},
		},
		{
			"удаление",
			http.MethodDelete,
			"/api/tasks/1",
			"",
			func(f *fakeTasksService) {
				f.delete = func(int64) error { return conflictErr }
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeTasksService{}
			tc.setup(fake)
			rec := do(t, newFakeMux(fake), tc.method, tc.target, tc.body)
			requireErrorResponse(t, rec, http.StatusConflict, "wrapped: tasks: conflict")
		})
	}
}

func TestTasksCreatePostCreateFailure(t *testing.T) {
	var gotID int64
	var getCalls int
	fake := &fakeTasksService{
		create: func(model.CreateTaskInput) (int64, error) { return 42, nil },
		getByID: func(id int64) (model.Task, error) {
			getCalls++
			gotID = id
			return model.Task{}, errors.New("boom")
		},
	}

	rec := do(t, newFakeMux(fake), http.MethodPost, "/api/tasks",
		`{"name":"Чек","is_checkbox":true,"icon_item_name":"minecraft:stick"}`)
	requireErrorResponse(t, rec, http.StatusInternalServerError, "boom")
	if getCalls != 1 || gotID != 42 {
		t.Fatalf("GetByID вызовов=%d id=%d, ожидается 1 и 42", getCalls, gotID)
	}
}

func TestTasksListServiceErrors(t *testing.T) {
	conflictErr := fmt.Errorf("wrapped: %w", svc.ErrConflict)
	boomErr := errors.New("boom")

	tests := []struct {
		name       string
		query      string
		setup      func(*fakeTasksService, error)
		err        error
		wantStatus int
		wantError  string
	}{
		{
			"проект и mine: ошибка списка",
			"?project_id=1&mine=1",
			func(f *fakeTasksService, err error) {
				f.listPagedByProjectAndUser = func(int64, int64, int, int) ([]model.Task, error) { return nil, err }
			},
			conflictErr,
			http.StatusConflict,
			"list project tasks: wrapped: tasks: conflict",
		},
		{
			"проект и mine: ошибка счётчика по проекту и пользователю",
			"?project_id=1&mine=1",
			func(f *fakeTasksService, err error) {
				f.countByProjectAndUser = func(int64, int64) (int64, error) { return 0, err }
			},
			boomErr,
			http.StatusInternalServerError,
			"count project tasks by user: boom",
		},
		{
			"проект и mine: ошибка общего счётчика",
			"?project_id=1&mine=1",
			func(f *fakeTasksService, err error) {
				f.count = func() (int64, error) { return 0, err }
			},
			conflictErr,
			http.StatusConflict,
			"count tasks: wrapped: tasks: conflict",
		},
		{
			"проект и mine: ошибка счётчика пользователя",
			"?project_id=1&mine=1",
			func(f *fakeTasksService, err error) {
				f.countByUser = func(int64) (int64, error) { return 0, err }
			},
			boomErr,
			http.StatusInternalServerError,
			"count my tasks: boom",
		},
		{
			"проект: ошибка списка",
			"?project_id=1",
			func(f *fakeTasksService, err error) {
				f.listPagedByProject = func(int64, int, int) ([]model.Task, error) { return nil, err }
			},
			boomErr,
			http.StatusInternalServerError,
			"list project tasks: boom",
		},
		{
			"проект: ошибка счётчика проекта",
			"?project_id=1",
			func(f *fakeTasksService, err error) {
				f.countByProject = func(int64) (int64, error) { return 0, err }
			},
			conflictErr,
			http.StatusConflict,
			"count project tasks: wrapped: tasks: conflict",
		},
		{
			"проект: ошибка общего счётчика",
			"?project_id=1",
			func(f *fakeTasksService, err error) {
				f.count = func() (int64, error) { return 0, err }
			},
			boomErr,
			http.StatusInternalServerError,
			"count tasks: boom",
		},
		{
			"проект: ошибка счётчика пользователя",
			"?project_id=1",
			func(f *fakeTasksService, err error) {
				f.countByUser = func(int64) (int64, error) { return 0, err }
			},
			conflictErr,
			http.StatusConflict,
			"count my tasks: wrapped: tasks: conflict",
		},
		{
			"mine: ошибка списка",
			"?mine=1",
			func(f *fakeTasksService, err error) {
				f.listPagedByUser = func(int, int, int64) ([]model.Task, error) { return nil, err }
			},
			conflictErr,
			http.StatusConflict,
			"list my tasks: wrapped: tasks: conflict",
		},
		{
			"mine: ошибка счётчика пользователя",
			"?mine=1",
			func(f *fakeTasksService, err error) {
				f.countByUser = func(int64) (int64, error) { return 0, err }
			},
			boomErr,
			http.StatusInternalServerError,
			"count my tasks: boom",
		},
		{
			"mine: ошибка общего счётчика",
			"?mine=1",
			func(f *fakeTasksService, err error) {
				f.count = func() (int64, error) { return 0, err }
			},
			conflictErr,
			http.StatusConflict,
			"count tasks: wrapped: tasks: conflict",
		},
		{
			"по умолчанию: ошибка списка",
			"",
			func(f *fakeTasksService, err error) {
				f.listPaged = func(int, int) ([]model.Task, error) { return nil, err }
			},
			boomErr,
			http.StatusInternalServerError,
			"list tasks: boom",
		},
		{
			"по умолчанию: ошибка общего счётчика",
			"",
			func(f *fakeTasksService, err error) {
				f.count = func() (int64, error) { return 0, err }
			},
			conflictErr,
			http.StatusConflict,
			"count tasks: wrapped: tasks: conflict",
		},
		{
			"по умолчанию: ошибка счётчика пользователя",
			"",
			func(f *fakeTasksService, err error) {
				f.countByUser = func(int64) (int64, error) { return 0, err }
			},
			boomErr,
			http.StatusInternalServerError,
			"count my tasks: boom",
		},
	}

	user := authmodel.User{ID: 7, Nickname: "neo"}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeTasksService{}
			tc.setup(fake, tc.err)
			rec := doAs(t, newFakeMux(fake), user, http.MethodGet, "/api/tasks"+tc.query, "")
			requireErrorResponse(t, rec, tc.wantStatus, tc.wantError)
		})
	}
}
