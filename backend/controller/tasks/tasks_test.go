package tasks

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
	tasksrepo "backend/repository/tasks"
	projectsvc "backend/services/projects"
	resourcesvc "backend/services/stockpile_resources"
	svc "backend/services/tasks"
)

func newTestMux(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	reg := regrepo.New(db)
	resources := resourcesvc.New(resourcesrepo.New(db), stockpilesrepo.New(db), reg)
	projects := projectsvc.New(projectsrepo.New(db))
	tasksSvc := svc.New(tasksrepo.New(db), resources, reg, projects)

	ctrl := New(tasksSvc)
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

func insertItem(t *testing.T, db *sql.DB, itemID, name string) {
	t.Helper()

	if _, err := db.Exec(
		`INSERT INTO item_localizations (lang, item_id, item_name) VALUES ('ru', ?, ?)`,
		itemID, name); err != nil {
		t.Fatalf("вставить предмет: %v", err)
	}
}

func insertStockpile(t *testing.T, db *sql.DB) int64 {
	t.Helper()

	res, err := db.Exec(
		`INSERT INTO stockpiles (name, dimension, icon_name, x, y, z) VALUES ('Склад', 'minecraft:overworld', 'minecraft:chest', 0, 64, 0)`)
	if err != nil {
		t.Fatalf("вставить склад: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id склада: %v", err)
	}
	return id
}

func insertTaskRow(t *testing.T, db *sql.DB, name string) int64 {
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

func insertParticipant(t *testing.T, db *sql.DB, taskID, userID int64) {
	t.Helper()

	if _, err := db.Exec(
		`INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)`, taskID, userID); err != nil {
		t.Fatalf("вставить участника: %v", err)
	}
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func createCheckbox(t *testing.T, mux http.Handler, db *sql.DB) int64 {
	t.Helper()

	insertItem(t, db, "minecraft:stick", "Палка")
	rec := do(t, mux, http.MethodPost, "/api/tasks", `{"name":"Чек","is_checkbox":true,"icon_item_name":"minecraft:stick"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("создать checkbox-задачу: статус %d", rec.Code)
	}
	return decode[dto.TaskDTO](t, rec).ID
}

func TestParseMineFlag(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		want    bool
		wantErr bool
	}{
		{"нет параметра", "", false, false},
		{"false", "mine=false", false, false},
		{"0", "mine=0", false, false},
		{"true", "mine=true", true, false},
		{"1", "mine=1", true, false},
		{"пустое значение", "mine=", false, true},
		{"мусор", "mine=maybe", false, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
			if tc.query != "" {
				req.URL.RawQuery = tc.query
			}

			got, err := parseMineFlag(req)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ожидалась ошибка, получено %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if got != tc.want {
				t.Fatalf("mine = %v, ожидается %v", got, tc.want)
			}
		})
	}
}

func TestParseDoneFilter(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		want    *bool
		wantErr bool
	}{
		{"нет параметра", "", nil, false},
		{"true", "done=true", ptrBool(true), false},
		{"false", "done=false", ptrBool(false), false},
		{"пустое значение", "done=", nil, true},
		{"единица", "done=1", nil, true},
		{"ноль", "done=0", nil, true},
		{"верхний регистр", "done=TRUE", nil, true},
		{"мусор", "done=maybe", nil, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
			if tc.query != "" {
				req.URL.RawQuery = tc.query
			}
			got, err := parseDoneFilter(req)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ожидалась ошибка, получено %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if tc.want == nil {
				if got != nil {
					t.Fatalf("ожидается nil, получено %v", *got)
				}
				return
			}
			if got == nil || *got != *tc.want {
				t.Fatalf("done = %v, ожидается %v", got, *tc.want)
			}
		})
	}
}

func ptrBool(v bool) *bool {
	return &v
}

func TestTasksListDoneFilter(t *testing.T) {
	mux, db := newTestMux(t)
	user := authmodel.User{ID: 7, Nickname: "neo"}
	openFirst := insertTaskRow(t, db, "открытая 1")
	insertTaskRow(t, db, "открытая 2")
	doneTask := insertTaskRow(t, db, "выполненная")
	deletedTask := insertTaskRow(t, db, "удалённая")
	if _, err := db.Exec("UPDATE tasks SET done = 1 WHERE id = ?", doneTask); err != nil {
		t.Fatalf("пометить выполненной: %v", err)
	}
	if _, err := db.Exec("UPDATE tasks SET deleted = 1 WHERE id = ?", deletedTask); err != nil {
		t.Fatalf("пометить удалённой: %v", err)
	}
	insertParticipant(t, db, openFirst, user.ID)
	insertParticipant(t, db, doneTask, user.ID)

	t.Run("done=false и пагинация", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?done=false&page=1&page_size=1", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается 200", rec.Code)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.Total != 2 || page.TotalAll != 3 || page.TotalMine != 2 || page.TotalPages != 2 {
			t.Fatalf("total=%d total_all=%d total_mine=%d total_pages=%d, ожидается 2/3/2/2",
				page.Total, page.TotalAll, page.TotalMine, page.TotalPages)
		}
		if len(page.Items) != 1 || page.Items[0].ID != openFirst || page.Items[0].Done {
			t.Fatalf("items=%+v, ожидается открытая задача %d", page.Items, openFirst)
		}
	})

	t.Run("done=true", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?done=true", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается 200", rec.Code)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.Total != 1 || page.TotalAll != 3 || page.TotalMine != 2 || page.TotalPages != 1 {
			t.Fatalf("total=%d total_all=%d total_mine=%d total_pages=%d, ожидается 1/3/2/1",
				page.Total, page.TotalAll, page.TotalMine, page.TotalPages)
		}
		if len(page.Items) != 1 || page.Items[0].ID != doneTask || !page.Items[0].Done {
			t.Fatalf("items=%+v, ожидается выполненная задача %d", page.Items, doneTask)
		}
	})

	t.Run("done и mine", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?done=false&mine=1", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается 200", rec.Code)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.Total != 1 || page.TotalAll != 3 || page.TotalMine != 2 || len(page.Items) != 1 || page.Items[0].ID != openFirst {
			t.Fatalf("page=%+v, ожидается только задача %d", page, openFirst)
		}
	})

	t.Run("невалидный done", func(t *testing.T) {
		for _, raw := range []string{"", "1", "0", "TRUE", "maybe"} {
			rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?done="+raw, "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("done=%q статус = %d, ожидается 400", raw, rec.Code)
			}
		}
	})

	t.Run("без done", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается 200", rec.Code)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.Total != 3 || page.TotalAll != 3 || page.TotalMine != 2 || len(page.Items) != 3 {
			t.Fatalf("page=%+v, ожидается 3 задачи и total_all=3/total_mine=2", page)
		}
	})
}

func TestTasksList(t *testing.T) {
	mux, _ := newTestMux(t)
	user := authmodel.User{ID: 1, Nickname: "neo"}

	t.Run("без пользователя", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/tasks", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("с пользователем", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.TotalAll != 0 || page.TotalMine != 0 {
			t.Fatalf("total_all=%d total_mine=%d, ожидается 0 и 0", page.TotalAll, page.TotalMine)
		}
		if page.Page != lib.DefaultPage || page.PageSize != lib.DefaultPageSize {
			t.Fatalf("page=%d page_size=%d, ожидается %d и %d",
				page.Page, page.PageSize, lib.DefaultPage, lib.DefaultPageSize)
		}
	})

	t.Run("битая пагинация", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?page=0", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("битый mine", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?mine=maybe", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("mine без участия", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?mine=1", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.TotalMine != 0 || len(page.Items) != 0 {
			t.Fatalf("total_mine=%d len(items)=%d, ожидается 0 и 0", page.TotalMine, len(page.Items))
		}
	})
}

func TestTasksListWithData(t *testing.T) {
	mux, db := newTestMux(t)
	user := authmodel.User{ID: 42, Nickname: "neo"}

	ids := make([]int64, 0, 5)
	for i := 0; i < 5; i++ {
		ids = append(ids, insertTaskRow(t, db, "Задача "+itoa(int64(i))))
	}
	insertParticipant(t, db, ids[0], user.ID)
	insertParticipant(t, db, ids[3], user.ID)

	t.Run("все задачи", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.TotalAll != 5 || page.TotalMine != 2 || page.Total != 5 {
			t.Fatalf("total_all=%d total_mine=%d total=%d, ожидается 5/2/5",
				page.TotalAll, page.TotalMine, page.Total)
		}
		if len(page.Items) != 5 {
			t.Fatalf("len(items)=%d, ожидается 5", len(page.Items))
		}
		if page.Page != 1 || page.PageSize != 6 || page.TotalPages != 1 {
			t.Fatalf("page=%d page_size=%d total_pages=%d, ожидается 1/6/1",
				page.Page, page.PageSize, page.TotalPages)
		}
	})

	t.Run("пагинация", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?page=2&page_size=2", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.TotalAll != 5 || page.TotalMine != 2 || page.TotalPages != 3 {
			t.Fatalf("total_all=%d total_mine=%d total_pages=%d, ожидается 5/2/3",
				page.TotalAll, page.TotalMine, page.TotalPages)
		}
		if page.Page != 2 || page.PageSize != 2 || len(page.Items) != 2 {
			t.Fatalf("page=%d page_size=%d len(items)=%d, ожидается 2/2/2",
				page.Page, page.PageSize, len(page.Items))
		}
	})

	t.Run("mine", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?mine=1", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.TotalAll != 5 || page.TotalMine != 2 || page.Total != 2 {
			t.Fatalf("total_all=%d total_mine=%d total=%d, ожидается 5/2/2",
				page.TotalAll, page.TotalMine, page.Total)
		}
		if len(page.Items) != 2 {
			t.Fatalf("len(items)=%d, ожидается 2", len(page.Items))
		}
		if page.Items[0].ID != ids[0] || page.Items[1].ID != ids[3] {
			t.Fatalf("items = [%d %d], ожидается [%d %d]",
				page.Items[0].ID, page.Items[1].ID, ids[0], ids[3])
		}
	})

	t.Run("mine пагинация", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?mine=1&page_size=1&page=2", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.TotalMine != 2 || page.TotalPages != 2 || page.Page != 2 {
			t.Fatalf("total_mine=%d total_pages=%d page=%d, ожидается 2/2/2",
				page.TotalMine, page.TotalPages, page.Page)
		}
		if len(page.Items) != 1 || page.Items[0].ID != ids[3] {
			t.Fatalf("items=%+v, ожидается одна задача id=%d", page.Items, ids[3])
		}
	})

	t.Run("mine без участия", func(t *testing.T) {
		other := authmodel.User{ID: 7, Nickname: "trinity"}
		rec := doAs(t, mux, other, http.MethodGet, "/api/tasks?mine=1", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.TotalMine != 0 || page.TotalAll != 5 || len(page.Items) != 0 {
			t.Fatalf("total_mine=%d total_all=%d len(items)=%d, ожидается 0/5/0",
				page.TotalMine, page.TotalAll, len(page.Items))
		}
	})
}

func TestTasksCreate(t *testing.T) {
	t.Run("checkbox", func(t *testing.T) {
		mux, db := newTestMux(t)
		insertItem(t, db, "minecraft:stick", "Палка")

		rec := do(t, mux, http.MethodPost, "/api/tasks", `{"name":"Чек","is_checkbox":true,"icon_item_name":"minecraft:stick"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		got := decode[dto.TaskDTO](t, rec)
		if got.ID == 0 || !got.IsCheckbox {
			t.Fatalf("ответ = %+v, ожидается непустой id и is_checkbox=true", got)
		}
	})

	t.Run("checkbox с неизвестным item_id", func(t *testing.T) {
		mux, db := newTestMux(t)
		insertItem(t, db, "minecraft:stick", "Палка")

		rec := do(t, mux, http.MethodPost, "/api/tasks",
			`{"name":"Чек","is_checkbox":true,"icon_item_name":"minecraft:stick","item_id":"minecraft:unknown"}`)
		requireErrorResponse(t, rec, http.StatusBadRequest, "Некорректные данные задачи")
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&count); err != nil {
			t.Fatalf("посчитать задачи: %v", err)
		}
		if count != 0 {
			t.Fatalf("задач = %d, ожидается 0", count)
		}
	})

	t.Run("checkbox с известным item_id", func(t *testing.T) {
		mux, db := newTestMux(t)
		insertItem(t, db, "minecraft:stick", "Палка")

		rec := do(t, mux, http.MethodPost, "/api/tasks",
			`{"name":"Чек","is_checkbox":true,"icon_item_name":"minecraft:stick","item_id":"minecraft:stick"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		got := decode[dto.TaskDTO](t, rec)
		if !got.IsCheckbox || got.ItemID != "minecraft:stick" {
			t.Fatalf("ответ = %+v, ожидаются checkbox и item_id=minecraft:stick", got)
		}
	})

	t.Run("ресурсная", func(t *testing.T) {
		mux, db := newTestMux(t)
		insertItem(t, db, "minecraft:stone", "Камень")
		stockID := insertStockpile(t, db)

		rec := do(t, mux, http.MethodPost, "/api/tasks", `{"name":"Копать","is_checkbox":false,"item_id":"minecraft:stone","stockpile_id":`+itoa(stockID)+`}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		got := decode[dto.TaskDTO](t, rec)
		if got.ID == 0 || got.ItemID != "minecraft:stone" {
			t.Fatalf("ответ = %+v, ожидается непустой id и item_id=minecraft:stone", got)
		}
	})

	t.Run("ресурсная с пробелами", func(t *testing.T) {
		mux, db := newTestMux(t)
		insertItem(t, db, "minecraft:stone", "Камень")
		stockID := insertStockpile(t, db)

		rec := do(t, mux, http.MethodPost, "/api/tasks",
			`{"name":"Копать","is_checkbox":false,"icon_item_name":"  ignored  ","item_id":"  minecraft:stone  ","stockpile_id":`+itoa(stockID)+`}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		got := decode[dto.TaskDTO](t, rec)
		if got.ItemID != "minecraft:stone" || got.IconItemName != "minecraft:stone" {
			t.Fatalf("ответ = %+v, ожидаются обрезанные item_id и icon_item_name", got)
		}
		requireStockpileName(t, got.StockpileName, "Склад")
	})

	tests := []struct {
		name string
		body string
	}{
		{"пустое имя", `{"name":"","is_checkbox":true,"icon_item_name":"minecraft:stick"}`},
		{"неизвестный предмет", `{"name":"x","is_checkbox":false,"item_id":"minecraft:nope","stockpile_id":1}`},
		{"ресурсная без склада", `{"name":"x","is_checkbox":false,"item_id":"minecraft:stone"}`},
		{"ресурсная без предмета", `{"name":"x","is_checkbox":false,"stockpile_id":1}`},
		{"ресурсная с неизвестным складом", `{"name":"x","is_checkbox":false,"item_id":"minecraft:stone","stockpile_id":999}`},
		{"checkbox с неизвестным складом", `{"name":"x","is_checkbox":true,"icon_item_name":"minecraft:stick","stockpile_id":999}`},
		{"нулевой проект", `{"name":"x","is_checkbox":true,"icon_item_name":"minecraft:stick","project_id":0}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux, db := newTestMux(t)
			insertItem(t, db, "minecraft:stick", "Палка")
			insertItem(t, db, "minecraft:stone", "Камень")

			rec := do(t, mux, http.MethodPost, "/api/tasks", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
		})
	}

	t.Run("битый json", func(t *testing.T) {
		mux, _ := newTestMux(t)
		rec := do(t, mux, http.MethodPost, "/api/tasks", `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestTasksGetByID(t *testing.T) {
	mux, db := newTestMux(t)
	id := createCheckbox(t, mux, db)

	t.Run("найдена", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/tasks/"+itoa(id), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.TaskDTO](t, rec)
		if got.ID != id {
			t.Fatalf("id = %d, ожидается %d", got.ID, id)
		}
	})

	t.Run("не найдена", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/tasks/999", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/tasks/abc", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestTasksUpdate(t *testing.T) {
	mux, db := newTestMux(t)
	id := createCheckbox(t, mux, db)

	t.Run("успешно", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/tasks/"+itoa(id), `{"name":"Новое"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.TaskDTO](t, rec)
		if got.Name != "Новое" {
			t.Fatalf("name = %q, ожидается Новое", got.Name)
		}
	})

	t.Run("не найдена", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/tasks/999", `{"name":"x"}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("пустое тело", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/tasks/"+itoa(id), `{}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("битый json", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/tasks/"+itoa(id), `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("неизвестный склад", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/tasks/"+itoa(id), `{"stockpile_id":999}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("частичное обновление типа resource", func(t *testing.T) {
		mux, db := newTestMux(t)
		insertItem(t, db, "minecraft:stone", "Камень")
		stockID := insertStockpile(t, db)
		rec := do(t, mux, http.MethodPost, "/api/tasks",
			`{"name":"Копать","is_checkbox":false,"item_id":"minecraft:stone","stockpile_id":`+itoa(stockID)+`}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("создать resource: статус %d", rec.Code)
		}
		resourceID := decode[dto.TaskDTO](t, rec).ID
		rec = do(t, mux, http.MethodPut, "/api/tasks/"+itoa(resourceID), `{"is_checkbox":false}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.TaskDTO](t, rec)
		if got.IsCheckbox || got.ItemID != "minecraft:stone" || got.IconItemName != "minecraft:stone" {
			t.Fatalf("ответ = %+v, поля resource должны сохраниться", got)
		}
	})

	t.Run("checkbox с неизвестным сохранённым item_id не переходит в ресурсную", func(t *testing.T) {
		mux, db := newTestMux(t)
		insertItem(t, db, "minecraft:stick", "Палка")
		stockID := insertStockpile(t, db)
		res, err := db.Exec(
			`INSERT INTO tasks (name, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, deleted)
			 VALUES ('legacy', 'minecraft:stick', 1, 0, 'minecraft:unknown', 0, 0, 0)`,
		)
		if err != nil {
			t.Fatalf("засеять checkbox: %v", err)
		}
		taskID, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("id checkbox: %v", err)
		}

		rec := do(t, mux, http.MethodPut, "/api/tasks/"+itoa(taskID),
			`{"is_checkbox":false,"stockpile_id":`+itoa(stockID)+`}`)
		requireErrorResponse(t, rec, http.StatusBadRequest, "Некорректные данные задачи")
		var isCheckbox int
		var itemID string
		var storedStockpile sql.NullInt64
		if err := db.QueryRow(
			"SELECT is_checkbox, item_id, stockpile_id FROM tasks WHERE id = ?", taskID,
		).Scan(&isCheckbox, &itemID, &storedStockpile); err != nil {
			t.Fatalf("прочитать задачу: %v", err)
		}
		if isCheckbox != 1 || itemID != "minecraft:unknown" || storedStockpile.Valid {
			t.Fatalf("после ошибки is_checkbox=%d item_id=%q stockpile=%v", isCheckbox, itemID, storedStockpile)
		}
	})

	t.Run("переход checkbox в ресурсную", func(t *testing.T) {
		mux, db := newTestMux(t)
		insertItem(t, db, "minecraft:stick", "Палка")
		rec := do(t, mux, http.MethodPost, "/api/tasks",
			`{"name":"Чек","is_checkbox":true,"icon_item_name":"minecraft:stick","item_id":"minecraft:stick"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("создать checkbox: статус %d", rec.Code)
		}
		taskID := decode[dto.TaskDTO](t, rec).ID
		stockID := insertStockpile(t, db)

		rec = do(t, mux, http.MethodPut, "/api/tasks/"+itoa(taskID),
			`{"is_checkbox":false,"stockpile_id":`+itoa(stockID)+`}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusOK, rec.Body.String())
		}
		got := decode[dto.TaskDTO](t, rec)
		if got.IsCheckbox || got.ItemID != "minecraft:stick" || got.IconItemName != "minecraft:stick" {
			t.Fatalf("ответ = %+v, ожидаются resource, item_id и синхронизированная иконка", got)
		}
		if got.StockpileID == nil || *got.StockpileID != stockID {
			t.Fatalf("stockpile_id = %v, ожидается %d", got.StockpileID, stockID)
		}
	})
}

func TestTasksUpdateProjectID(t *testing.T) {
	mux, db := newTestMux(t)
	id := createCheckbox(t, mux, db)

	res, err := db.Exec(
		`INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES ('проект', '', '', 1, '')`,
	)
	if err != nil {
		t.Fatalf("вставить проект: %v", err)
	}
	projectID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id проекта: %v", err)
	}

	t.Run("привязка", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/tasks/"+itoa(id), `{"project_id":`+itoa(projectID)+`}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.TaskDTO](t, rec)
		if got.ProjectID == nil || *got.ProjectID != projectID {
			t.Fatalf("project_id = %v, ожидается %d", got.ProjectID, projectID)
		}
	})

	t.Run("отвязка", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/tasks/"+itoa(id), `{"project_id":0}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.TaskDTO](t, rec)
		if got.ProjectID != nil {
			t.Fatalf("project_id = %v, ожидается nil", got.ProjectID)
		}
	})

	t.Run("неизвестный проект", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/tasks/"+itoa(id), `{"project_id":999}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("отрицательный проект", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/tasks/"+itoa(id), `{"project_id":-1}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("не найдена", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/tasks/999", `{"project_id":`+itoa(projectID)+`}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})
}

func TestTasksDeposit(t *testing.T) {
	mux, db := newTestMux(t)
	user := authmodel.User{ID: 11, Nickname: "neo"}
	stockID := insertStockpile(t, db)
	insertItem(t, db, "minecraft:stone", "Камень")

	rec := do(t, mux, http.MethodPost, "/api/tasks", `{"name":"Копать","is_checkbox":false,"item_id":"minecraft:stone","stockpile_id":`+itoa(stockID)+`}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("создать ресурсную задачу: статус %d", rec.Code)
	}
	id := decode[dto.TaskDTO](t, rec).ID
	base := "/api/tasks/" + itoa(id) + "/deposit"

	t.Run("пополнение", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodPost, base, `{"count":5}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.TaskDTO](t, rec)
		if got.ItemCount != 5 {
			t.Fatalf("item_count = %d, ожидается 5", got.ItemCount)
		}

		var resourceCount int64
		if err := db.QueryRow(
			`SELECT item_count FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?`,
			stockID, "minecraft:stone").Scan(&resourceCount); err != nil {
			t.Fatalf("прочитать ресурс склада: %v", err)
		}
		if resourceCount != 5 {
			t.Fatalf("ресурс склада = %d, ожидается 5", resourceCount)
		}

		var participants int
		if err := db.QueryRow(
			`SELECT COUNT(*) FROM task_participants WHERE task_id = ? AND user_id = ? AND deleted = 0`,
			id, user.ID).Scan(&participants); err != nil {
			t.Fatalf("посчитать участников: %v", err)
		}
		if participants != 1 {
			t.Fatalf("участников = %d, ожидается 1", participants)
		}
	})

	t.Run("повторное пополнение не дублирует участника", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodPost, base, `{"count":2}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		var participants int
		if err := db.QueryRow(
			`SELECT COUNT(*) FROM task_participants WHERE task_id = ? AND user_id = ? AND deleted = 0`,
			id, user.ID).Scan(&participants); err != nil {
			t.Fatalf("посчитать участников: %v", err)
		}
		if participants != 1 {
			t.Fatalf("участников = %d, ожидается 1", participants)
		}
	})

	t.Run("без пользователя", func(t *testing.T) {
		rec := do(t, mux, http.MethodPost, base, `{"count":1}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
		}
		requireErrorMessage(t, rec, "не авторизован")
	})

	t.Run("нулевое количество", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodPost, base, `{"count":0}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("checkbox-задача", func(t *testing.T) {
		checkboxID := createCheckbox(t, mux, db)
		rec := doAs(t, mux, user, http.MethodPost, "/api/tasks/"+itoa(checkboxID)+"/deposit", `{"count":1}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("задача не найдена", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodPost, "/api/tasks/999/deposit", `{"count":1}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("у задачи отсутствует строка склада", func(t *testing.T) {
		legacyID := insertTaskRow(t, db, "legacy")
		if _, err := db.Exec(
			"UPDATE tasks SET item_id = ?, stockpile_id = ? WHERE id = ?",
			"minecraft:stone", int64(999), legacyID,
		); err != nil {
			t.Fatalf("подготовить задачу: %v", err)
		}
		rec := doAs(t, mux, user, http.MethodPost, "/api/tasks/"+itoa(legacyID)+"/deposit", `{"count":1}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("битый json", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodPost, base, `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestTasksDelete(t *testing.T) {
	mux, db := newTestMux(t)
	id := createCheckbox(t, mux, db)

	t.Run("удаление", func(t *testing.T) {
		rec := do(t, mux, http.MethodDelete, "/api/tasks/"+itoa(id), "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
	})

	t.Run("повторное удаление", func(t *testing.T) {
		rec := do(t, mux, http.MethodDelete, "/api/tasks/"+itoa(id), "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := do(t, mux, http.MethodDelete, "/api/tasks/abc", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		want    int
		message string
	}{
		{"не найдено", svc.ErrNotFound, http.StatusNotFound, "Задача не найдена"},
		{"невалидный ввод", svc.ErrInvalidInput, http.StatusBadRequest, "Некорректные данные задачи"},
		{"конфликт", svc.ErrConflict, http.StatusConflict, "Конфликт при изменении задачи"},
		{"непредвиденная", errors.New("boom"), http.StatusInternalServerError, "internal error"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeServiceError(rec, tc.err)

			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, tc.want)
			}
			body := decode[map[string]string](t, rec)
			if body["error"] != tc.message {
				t.Fatalf("error = %q, ожидается %q", body["error"], tc.message)
			}
			if strings.Contains(body["error"], "tasks:") || strings.Contains(body["error"], "boom") {
				t.Fatalf("в ответ утекли внутренние детали: %q", body["error"])
			}
		})
	}
}

func TestWriteTaskListError(t *testing.T) {
	t.Run("конфликт", func(t *testing.T) {
		rec := httptest.NewRecorder()
		writeTaskListError(rec, svc.ErrConflict)
		if rec.Code != http.StatusConflict {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusConflict)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "Не удалось получить список задач из-за конфликта" {
			t.Fatalf("error = %q", body["error"])
		}
	})

	t.Run("обычная ошибка", func(t *testing.T) {
		rec := httptest.NewRecorder()
		writeTaskListError(rec, errors.New("boom"))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusInternalServerError)
		}
		body := decode[map[string]string](t, rec)
		if body["error"] != "internal error" {
			t.Fatalf("error = %q, ожидается internal error", body["error"])
		}
	})
}

func requireErrorMessage(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()
	body := decode[map[string]string](t, rec)
	if body["error"] != want {
		t.Fatalf("error = %q, ожидается %q", body["error"], want)
	}
}

func TestTasksErrorResponses(t *testing.T) {
	mux, db := newTestMux(t)
	user := authmodel.User{ID: 42, Nickname: "neo"}
	insertItem(t, db, "minecraft:stick", "Палка")
	rec := do(t, mux, http.MethodPost, "/api/tasks", `{"name":"Чек","is_checkbox":true,"icon_item_name":"minecraft:stick"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("создать задачу: статус %d", rec.Code)
	}
	id := decode[dto.TaskDTO](t, rec).ID

	t.Run("битый json", func(t *testing.T) {
		checks := []struct {
			method string
			target string
		}{
			{http.MethodPost, "/api/tasks"},
			{http.MethodPut, "/api/tasks/" + itoa(id)},
			{http.MethodPost, "/api/tasks/" + itoa(id) + "/deposit"},
		}
		for _, tc := range checks {
			rec := do(t, mux, tc.method, tc.target, `{`)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s %s: статус = %d, ожидается 400", tc.method, tc.target, rec.Code)
			}
			requireErrorMessage(t, rec, "некорректное тело запроса")
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		checks := []struct {
			method string
			target string
			body   string
		}{
			{http.MethodGet, "/api/tasks/abc", ""},
			{http.MethodPut, "/api/tasks/abc", `{"name":"x"}`},
			{http.MethodDelete, "/api/tasks/abc", ""},
			{http.MethodPost, "/api/tasks/abc/deposit", `{"count":1}`},
		}
		for _, tc := range checks {
			rec := do(t, mux, tc.method, tc.target, tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s %s: статус = %d, ожидается 400", tc.method, tc.target, rec.Code)
			}
			requireErrorMessage(t, rec, "некорректный идентификатор")
		}
	})

	t.Run("некорректные параметры списка", func(t *testing.T) {
		for _, target := range []string{"/api/tasks?page=0", "/api/tasks?mine=maybe", "/api/tasks?project_id=0"} {
			rec := doAs(t, mux, user, http.MethodGet, target, "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: статус = %d, ожидается 400", target, rec.Code)
			}
			requireErrorMessage(t, rec, "Некорректные параметры запроса")
		}
	})

	t.Run("не авторизован", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/tasks", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("статус = %d, ожидается 401", rec.Code)
		}
		requireErrorMessage(t, rec, "не авторизован")
	})

	t.Run("задача не найдена", func(t *testing.T) {
		checks := []struct {
			method string
			target string
			body   string
		}{
			{http.MethodGet, "/api/tasks/999", ""},
			{http.MethodPut, "/api/tasks/999", `{"name":"x"}`},
			{http.MethodDelete, "/api/tasks/999", ""},
			{http.MethodPost, "/api/tasks/999/deposit", `{"count":1}`},
		}
		for _, tc := range checks {
			rec := doAs(t, mux, user, tc.method, tc.target, tc.body)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("%s %s: статус = %d, ожидается 404", tc.method, tc.target, rec.Code)
			}
			requireErrorMessage(t, rec, "Задача не найдена")
		}
	})

	t.Run("некорректные данные", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodPost, "/api/tasks/"+itoa(id)+"/deposit", `{"count":0}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается 400", rec.Code)
		}
		requireErrorMessage(t, rec, "Некорректные данные задачи")
	})
}
