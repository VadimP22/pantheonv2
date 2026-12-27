package tasks

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/dto"
	"backend/lib"
	authmodel "backend/model/auth"
	model "backend/model/tasks"
	svc "backend/services/tasks"
)

var (
	benchTasksResponseSink    []byte
	benchTasksStatusSink      int
	benchTasksTaskDTOSink     dto.TaskDTO
	benchTasksTaskDTOListSink []dto.TaskDTO
	benchTasksCreateModelSink model.CreateTaskInput
	benchTasksUpdateModelSink model.UpdateTaskInput
)

func benchTasksTaskFixture(b *testing.B) model.Task {
	b.Helper()

	stockpileID := int64(7)
	projectID := int64(3)
	return model.Task{
		ID:              42,
		Name:            "Задача",
		Description:     "Описание",
		IconItemName:    "minecraft:oak_log",
		IsCheckbox:      false,
		Done:            false,
		Deleted:         false,
		ItemID:          "minecraft:oak_log",
		ItemCount:       5,
		TargetItemCount: 10,
		StockpileID:     &stockpileID,
		StockpileName:   "Северный склад",
		ProjectID:       &projectID,
	}
}

func benchTasksTaskListFixture(b *testing.B, count int) []model.Task {
	b.Helper()

	items := make([]model.Task, 0, count)
	for i := 0; i < count; i++ {
		task := benchTasksTaskFixture(b)
		task.ID = int64(i + 1)
		if i%2 == 1 {
			task.StockpileID = nil
			task.StockpileName = ""
			task.ProjectID = nil
		}
		items = append(items, task)
	}
	return items
}

func benchTasksPageFixture(b *testing.B, count int, total int64) model.TaskPage {
	b.Helper()

	return model.TaskPage{
		Items:     benchTasksTaskListFixture(b, count),
		Total:     total,
		TotalAll:  total + 5,
		TotalMine: total / 2,
	}
}

func benchTasksDo(b *testing.B, h http.Handler, method, target, body string, user *authmodel.User, wantStatus int) *httptest.ResponseRecorder {
	b.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if user != nil {
		req = req.WithContext(lib.WithUser(req.Context(), *user))
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		b.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, wantStatus, rec.Body.String())
	}
	return rec
}

func BenchmarkTasksList(b *testing.B) {
	user := authmodel.User{ID: 7, Nickname: "neo"}
	cases := []struct {
		name       string
		target     string
		itemCount  int
		total      int64
		wantStatus int
	}{
		{
			name:       "без фильтров",
			target:     "/api/tasks",
			itemCount:  6,
			total:      12,
			wantStatus: http.StatusOK,
		},
		{
			name:       "фильтры и пагинация",
			target:     "/api/tasks?page=2&page_size=20&mine=1&project_id=7&done=false",
			itemCount:  20,
			total:      45,
			wantStatus: http.StatusOK,
		},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			page := benchTasksPageFixture(b, tc.itemCount, tc.total)
			fake := &fakeTasksService{
				listPage: func(int, int, int64, bool, *int64, *bool) (model.TaskPage, error) {
					return page, nil
				},
			}
			mux := newFakeMux(fake)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := benchTasksDo(b, mux, http.MethodGet, tc.target, "", &user, tc.wantStatus)
				benchTasksResponseSink = rec.Body.Bytes()
				benchTasksStatusSink = rec.Code
			}
		})
	}
}

func BenchmarkTasksCRUD(b *testing.B) {
	task := benchTasksTaskFixture(b)
	createBody := `{"name":"Задача","description":"Описание","is_checkbox":false,"item_id":"minecraft:oak_log","item_count":1,"target_item_count":10,"stockpile_id":7,"project_id":3}`
	updateBody := `{"name":"Обновлённая задача","description":"Описание","done":true,"item_count":5,"target_item_count":10,"stockpile_id":7,"project_id":3}`
	depositBody := `{"count":5}`

	fake := &fakeTasksService{
		create: func(model.CreateTaskInput) (model.Task, error) {
			return task, nil
		},
		getByID: func(int64) (model.Task, error) {
			return task, nil
		},
		update: func(int64, model.UpdateTaskInput) (model.Task, error) {
			return task, nil
		},
		deposit: func(int64, int64) (model.Task, error) {
			return task, nil
		},
		delete: func(int64) error {
			return nil
		},
	}
	mux := newFakeMux(fake)
	user := authmodel.User{ID: 7, Nickname: "neo"}

	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		wantStatus int
	}{
		{name: "создание", method: http.MethodPost, target: "/api/tasks", body: createBody, wantStatus: http.StatusCreated},
		{name: "получение", method: http.MethodGet, target: "/api/tasks/42", body: "", wantStatus: http.StatusOK},
		{name: "обновление", method: http.MethodPut, target: "/api/tasks/42", body: updateBody, wantStatus: http.StatusOK},
		{name: "пополнение", method: http.MethodPost, target: "/api/tasks/42/deposit", body: depositBody, wantStatus: http.StatusOK},
		{name: "удаление", method: http.MethodDelete, target: "/api/tasks/42", body: "", wantStatus: http.StatusNoContent},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := benchTasksDo(b, mux, tc.method, tc.target, tc.body, &user, tc.wantStatus)
				benchTasksResponseSink = rec.Body.Bytes()
				benchTasksStatusSink = rec.Code
			}
		})
	}
}

func BenchmarkTasksDTOConversions(b *testing.B) {
	task := benchTasksTaskFixture(b)
	tasks := benchTasksTaskListFixture(b, 50)

	createStockpileID := int64(7)
	createProjectID := int64(3)
	createIn := dto.CreateTaskInputDTO{
		Name:            "Задача",
		Description:     "Описание",
		IconItemName:    "minecraft:stick",
		IsCheckbox:      true,
		ItemID:          "",
		ItemCount:       0,
		TargetItemCount: 0,
		StockpileID:     &createStockpileID,
		ProjectID:       &createProjectID,
	}

	name := "Обновлённая задача"
	description := "Описание"
	iconItemName := "minecraft:stick"
	isCheckbox := false
	done := true
	itemID := "minecraft:oak_log"
	itemCount := int64(5)
	targetItemCount := int64(10)
	updateStockpileID := int64(7)
	updateProjectID := int64(3)
	updateIn := dto.UpdateTaskInputDTO{
		Name:            &name,
		Description:     &description,
		IconItemName:    &iconItemName,
		IsCheckbox:      &isCheckbox,
		Done:            &done,
		ItemID:          &itemID,
		ItemCount:       &itemCount,
		TargetItemCount: &targetItemCount,
		StockpileID:     &updateStockpileID,
		ProjectID:       &updateProjectID,
	}

	b.Run("задача в DTO", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			benchTasksTaskDTOSink = toDTO(task)
		}
	})

	b.Run("список в DTO", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			benchTasksTaskDTOListSink = toDTOList(tasks)
		}
	})

	b.Run("DTO создания в модель", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			benchTasksCreateModelSink = toCreateModel(createIn)
		}
	})

	b.Run("DTO обновления в модель", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			benchTasksUpdateModelSink = toUpdateModel(updateIn)
		}
	})
}

func BenchmarkTasksErrorBranches(b *testing.B) {
	user := authmodel.User{ID: 7, Nickname: "neo"}
	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		user       *authmodel.User
		wantStatus int
		setup      func(*fakeTasksService)
	}{
		{
			name:       "некорректный идентификатор",
			method:     http.MethodGet,
			target:     "/api/tasks/abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "некорректное тело",
			method:     http.MethodPost,
			target:     "/api/tasks",
			body:       "{",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "некорректная пагинация",
			method:     http.MethodGet,
			target:     "/api/tasks?page=0",
			user:       &user,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "некорректный mine",
			method:     http.MethodGet,
			target:     "/api/tasks?mine=maybe",
			user:       &user,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "некорректный project_id",
			method:     http.MethodGet,
			target:     "/api/tasks?project_id=0",
			user:       &user,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "некорректный done",
			method:     http.MethodGet,
			target:     "/api/tasks?done=maybe",
			user:       &user,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "не авторизован",
			method:     http.MethodGet,
			target:     "/api/tasks",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "задача не найдена",
			method:     http.MethodGet,
			target:     "/api/tasks/42",
			wantStatus: http.StatusNotFound,
			setup: func(f *fakeTasksService) {
				f.getByID = func(int64) (model.Task, error) {
					return model.Task{}, svc.ErrNotFound
				}
			},
		},
		{
			name:       "некорректные данные",
			method:     http.MethodPut,
			target:     "/api/tasks/42",
			body:       `{"name":"x"}`,
			wantStatus: http.StatusBadRequest,
			setup: func(f *fakeTasksService) {
				f.update = func(int64, model.UpdateTaskInput) (model.Task, error) {
					return model.Task{}, svc.ErrInvalidInput
				}
			},
		},
		{
			name:       "конфликт при изменении",
			method:     http.MethodDelete,
			target:     "/api/tasks/42",
			wantStatus: http.StatusConflict,
			setup: func(f *fakeTasksService) {
				f.delete = func(int64) error {
					return svc.ErrConflict
				}
			},
		},
		{
			name:       "конфликт списка",
			method:     http.MethodGet,
			target:     "/api/tasks",
			user:       &user,
			wantStatus: http.StatusConflict,
			setup: func(f *fakeTasksService) {
				f.listPage = func(int, int, int64, bool, *int64, *bool) (model.TaskPage, error) {
					return model.TaskPage{}, svc.ErrConflict
				}
			},
		},
		{
			name:       "внутренняя ошибка",
			method:     http.MethodGet,
			target:     "/api/tasks/42",
			wantStatus: http.StatusInternalServerError,
			setup: func(f *fakeTasksService) {
				f.getByID = func(int64) (model.Task, error) {
					return model.Task{}, errors.New("boom")
				}
			},
		},
		{
			name:       "внутренняя ошибка списка",
			method:     http.MethodGet,
			target:     "/api/tasks",
			user:       &user,
			wantStatus: http.StatusInternalServerError,
			setup: func(f *fakeTasksService) {
				f.listPage = func(int, int, int64, bool, *int64, *bool) (model.TaskPage, error) {
					return model.TaskPage{}, errors.New("boom")
				}
			},
		},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			fake := &fakeTasksService{}
			if tc.setup != nil {
				tc.setup(fake)
			}
			mux := newFakeMux(fake)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := benchTasksDo(b, mux, tc.method, tc.target, tc.body, tc.user, tc.wantStatus)
				benchTasksResponseSink = rec.Body.Bytes()
				benchTasksStatusSink = rec.Code
			}
		})
	}
}
