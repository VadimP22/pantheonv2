package tasks

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/dto"
	authmodel "backend/model/auth"
	model "backend/model/tasks"
	svc "backend/services/tasks"
)

type fakeTasksService struct {
	create   func(model.CreateTaskInput) (model.Task, error)
	getByID  func(int64) (model.Task, error)
	listPage func(int, int, int64, bool, *int64, *bool) (model.TaskPage, error)
	update   func(int64, model.UpdateTaskInput) (model.Task, error)
	deposit  func(int64, int64) (model.Task, error)
	delete   func(int64) error
}

func (f *fakeTasksService) Create(in model.CreateTaskInput) (model.Task, error) {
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

func (f *fakeTasksService) ListPage(limit, offset int, userID int64, mine bool, projectID *int64, done *bool) (model.TaskPage, error) {
	if f.listPage != nil {
		return f.listPage(limit, offset, userID, mine, projectID, done)
	}
	return model.TaskPage{}, nil
}

func (f *fakeTasksService) Update(id int64, in model.UpdateTaskInput) (model.Task, error) {
	if f.update == nil {
		panic("unexpected Update call")
	}
	return f.update(id, in)
}

func (f *fakeTasksService) Deposit(id int64, count int64, userID ...int64) (model.Task, error) {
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
		name   string
		method string
		target string
		body   string
	}{
		{
			"создание",
			http.MethodPost,
			"/api/tasks",
			`{"name":"Чек","is_checkbox":true,"icon_item_name":"minecraft:stick"}`,
		},
		{"получение", http.MethodGet, "/api/tasks/1", ""},
		{"обновление", http.MethodPut, "/api/tasks/1", `{"name":"Новое"}`},
		{"пополнение", http.MethodPost, "/api/tasks/1/deposit", `{"count":1}`},
		{"удаление", http.MethodDelete, "/api/tasks/1", ""},
	}

	user := authmodel.User{ID: 7, Nickname: "neo"}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, db := newTestMux(t)
			if err := db.Close(); err != nil {
				t.Fatalf("закрыть БД: %v", err)
			}
			rec := doAs(t, mux, user, tc.method, tc.target, tc.body)
			requireErrorResponse(t, rec, http.StatusInternalServerError, "internal error")
		})
	}
}

func TestTasksHandlerConflictErrors(t *testing.T) {
	conflictErr := fmt.Errorf("wrapped: %w", svc.ErrConflict)
	type conflictCase struct {
		name   string
		method string
		target string
		body   string
		setup  func(*fakeTasksService)
	}
	tests := []conflictCase{
		{
			"создание",
			http.MethodPost,
			"/api/tasks",
			`{"name":"Чек","is_checkbox":true,"icon_item_name":"minecraft:stick"}`,
			func(f *fakeTasksService) {
				f.create = func(model.CreateTaskInput) (model.Task, error) { return model.Task{}, conflictErr }
			},
		},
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

	user := authmodel.User{ID: 7, Nickname: "neo"}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeTasksService{}
			tc.setup(fake)
			rec := doAs(t, newFakeMux(fake), user, tc.method, tc.target, tc.body)
			requireErrorResponse(t, rec, http.StatusConflict, "Конфликт при изменении задачи")
		})
	}
}

func TestTasksCreateReturnsServiceSnapshotWithoutGetByID(t *testing.T) {
	var getCalls int
	fake := &fakeTasksService{
		create: func(model.CreateTaskInput) (model.Task, error) {
			return model.Task{ID: 42, Name: "Чек", IconItemName: "minecraft:stick", IsCheckbox: true}, nil
		},
		getByID: func(int64) (model.Task, error) {
			getCalls++
			return model.Task{}, errors.New("boom")
		},
	}

	rec := do(t, newFakeMux(fake), http.MethodPost, "/api/tasks",
		`{"name":"Чек","is_checkbox":true,"icon_item_name":"minecraft:stick"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	got := decode[dto.TaskDTO](t, rec)
	if got.ID != 42 || got.Name != "Чек" || !got.IsCheckbox || got.IconItemName != "minecraft:stick" {
		t.Fatalf("ответ = %+v, ожидается снимок созданной задачи", got)
	}
	if getCalls != 0 {
		t.Fatalf("GetByID вызовов = %d, ожидается 0", getCalls)
	}
}

func TestTasksListServiceErrors(t *testing.T) {
	conflictErr := fmt.Errorf("wrapped: %w", svc.ErrConflict)
	boomErr := errors.New("boom")

	tests := []struct {
		name       string
		query      string
		err        error
		wantStatus int
		wantError  string
	}{
		{
			"проект и mine: конфликт списка",
			"?project_id=1&mine=1",
			conflictErr,
			http.StatusConflict,
			"Не удалось получить список задач из-за конфликта",
		},
		{
			"проект и mine: внутренняя ошибка",
			"?project_id=1&mine=1",
			boomErr,
			http.StatusInternalServerError,
			"internal error",
		},
		{
			"проект: конфликт списка",
			"?project_id=1",
			conflictErr,
			http.StatusConflict,
			"Не удалось получить список задач из-за конфликта",
		},
		{
			"проект: внутренняя ошибка",
			"?project_id=1",
			boomErr,
			http.StatusInternalServerError,
			"internal error",
		},
		{
			"mine: конфликт списка",
			"?mine=1",
			conflictErr,
			http.StatusConflict,
			"Не удалось получить список задач из-за конфликта",
		},
		{
			"mine: внутренняя ошибка",
			"?mine=1",
			boomErr,
			http.StatusInternalServerError,
			"internal error",
		},
		{
			"по умолчанию: конфликт списка",
			"",
			conflictErr,
			http.StatusConflict,
			"Не удалось получить список задач из-за конфликта",
		},
		{
			"по умолчанию: внутренняя ошибка",
			"",
			boomErr,
			http.StatusInternalServerError,
			"internal error",
		},
	}

	user := authmodel.User{ID: 7, Nickname: "neo"}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeTasksService{
				listPage: func(int, int, int64, bool, *int64, *bool) (model.TaskPage, error) {
					return model.TaskPage{}, tc.err
				},
			}
			rec := doAs(t, newFakeMux(fake), user, http.MethodGet, "/api/tasks"+tc.query, "")
			requireErrorResponse(t, rec, tc.wantStatus, tc.wantError)
		})
	}
}
