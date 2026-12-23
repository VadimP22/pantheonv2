package tasks

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/dto"
	authmodel "backend/model/auth"
)

func insertProjectRow(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()
	res, err := db.Exec(
		`INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES (?, '', '', 1, '')`,
		name,
	)
	if err != nil {
		t.Fatalf("вставить проект: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id проекта: %v", err)
	}
	return id
}

func linkTaskRow(t *testing.T, db *sql.DB, projectID, taskID int64) {
	t.Helper()
	if _, err := db.Exec(
		`INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)`,
		projectID, taskID,
	); err != nil {
		t.Fatalf("связать задачу: %v", err)
	}
}

func TestParseProjectFilter(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		want    int64
		wantSet bool
		wantErr bool
	}{
		{"нет параметра", "", 0, false, false},
		{"единица", "project_id=1", 1, true, false},
		{"сорок два", "project_id=42", 42, true, false},
		{"пустое значение", "project_id=", 0, false, true},
		{"ноль", "project_id=0", 0, false, true},
		{"отрицательное", "project_id=-1", 0, false, true},
		{"строка", "project_id=abc", 0, false, true},
		{"дробное", "project_id=1.5", 0, false, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
			req.URL.RawQuery = tc.query
			got, err := parseProjectFilter(req)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ожидалась ошибка, получено %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if !tc.wantSet {
				if got != nil {
					t.Fatalf("ожидается nil, получено %d", *got)
				}
				return
			}
			if got == nil || *got != tc.want {
				t.Fatalf("project_id = %v, ожидается %d", got, tc.want)
			}
		})
	}
}

func TestTasksListProjectFilter(t *testing.T) {
	mux, db := newTestMux(t)
	user := authmodel.User{ID: 42, Nickname: "neo"}
	firstProject := insertProjectRow(t, db, "Первый")
	secondProject := insertProjectRow(t, db, "Второй")

	first := insertTaskRow(t, db, "первая")
	second := insertTaskRow(t, db, "вторая")
	foreign := insertTaskRow(t, db, "чужая")
	insertTaskRow(t, db, "без проекта")
	deleted := insertTaskRow(t, db, "удалённая")
	if _, err := db.Exec("UPDATE tasks SET deleted = 1 WHERE id = ?", deleted); err != nil {
		t.Fatalf("пометить удалённой: %v", err)
	}
	linkTaskRow(t, db, firstProject, first)
	linkTaskRow(t, db, firstProject, second)
	linkTaskRow(t, db, firstProject, deleted)
	linkTaskRow(t, db, secondProject, foreign)
	insertParticipant(t, db, first, user.ID)
	insertParticipant(t, db, foreign, user.ID)

	t.Run("фильтр по проекту", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?project_id="+itoa(firstProject), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается 200", rec.Code)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.Total != 2 || page.TotalAll != 4 || page.TotalMine != 2 || page.TotalPages != 1 {
			t.Fatalf("total=%d total_all=%d total_mine=%d total_pages=%d, ожидается 2/4/2/1",
				page.Total, page.TotalAll, page.TotalMine, page.TotalPages)
		}
		if len(page.Items) != 2 || page.Items[0].ID != first || page.Items[1].ID != second {
			t.Fatalf("items = %+v, ожидается [%d %d]", page.Items, first, second)
		}
	})

	t.Run("проект и mine", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?project_id="+itoa(firstProject)+"&mine=1", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается 200", rec.Code)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.Total != 1 || page.TotalAll != 4 || page.TotalMine != 2 || page.TotalPages != 1 {
			t.Fatalf("total=%d total_all=%d total_mine=%d total_pages=%d, ожидается 1/4/2/1",
				page.Total, page.TotalAll, page.TotalMine, page.TotalPages)
		}
		if len(page.Items) != 1 || page.Items[0].ID != first {
			t.Fatalf("items = %+v, ожидается [%d]", page.Items, first)
		}
	})

	t.Run("пагинация проекта", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet,
			"/api/tasks?project_id="+itoa(firstProject)+"&page=2&page_size=1", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается 200", rec.Code)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.Total != 2 || page.TotalPages != 2 || page.Page != 2 || len(page.Items) != 1 || page.Items[0].ID != second {
			t.Fatalf("page = %+v, ожидается total=2 total_pages=2 page=2 item=%d", page, second)
		}
	})

	t.Run("неизвестный проект", func(t *testing.T) {
		rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?project_id=999", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается 200", rec.Code)
		}
		page := decode[dto.TaskPageDTO](t, rec)
		if page.Total != 0 || page.TotalAll != 4 || page.TotalMine != 2 || page.TotalPages != 0 || len(page.Items) != 0 {
			t.Fatalf("page = %+v, ожидается пустая выборка и глобальные итоги", page)
		}
	})

	t.Run("невалидный project_id", func(t *testing.T) {
		for _, raw := range []string{"", "0", "-1", "abc"} {
			rec := doAs(t, mux, user, http.MethodGet, "/api/tasks?project_id="+raw, "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("project_id=%q статус = %d, ожидается 400", raw, rec.Code)
			}
		}
	})
}

func requireStockpileName(t *testing.T, got *string, want string) {
	t.Helper()
	if got == nil || *got != want {
		t.Fatalf("stockpile_name = %v, ожидается %q", got, want)
	}
}

func TestTasksStockpileNameResponse(t *testing.T) {
	mux, db := newTestMux(t)
	insertItem(t, db, "minecraft:stone", "Камень")
	stockpileID := insertStockpile(t, db)

	rec := do(t, mux, http.MethodPost, "/api/tasks",
		`{"name":"Копать","is_checkbox":false,"item_id":"minecraft:stone","stockpile_id":`+itoa(stockpileID)+`}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("статус = %d, ожидается 201", rec.Code)
	}
	created := decode[dto.TaskDTO](t, rec)
	requireStockpileName(t, created.StockpileName, "Склад")

	rec = do(t, mux, http.MethodGet, "/api/tasks/"+itoa(created.ID), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("статус GET = %d", rec.Code)
	}
	got := decode[dto.TaskDTO](t, rec)
	requireStockpileName(t, got.StockpileName, "Склад")

	rec = doAs(t, mux, authmodel.User{ID: 1, Nickname: "neo"}, http.MethodGet, "/api/tasks", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("статус списка = %d", rec.Code)
	}
	page := decode[dto.TaskPageDTO](t, rec)
	if len(page.Items) != 1 {
		t.Fatalf("len(items) = %d, ожидается 1", len(page.Items))
	}
	requireStockpileName(t, page.Items[0].StockpileName, "Склад")

	if _, err := db.Exec("UPDATE stockpiles SET name = '' WHERE id = ?", stockpileID); err != nil {
		t.Fatalf("очистить имя склада: %v", err)
	}
	rec = do(t, mux, http.MethodPost, "/api/tasks",
		`{"name":"Пустой склад","is_checkbox":false,"item_id":"minecraft:stone","stockpile_id":`+itoa(stockpileID)+`}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("статус пустого склада = %d, ожидается 201", rec.Code)
	}
	emptyName := decode[dto.TaskDTO](t, rec)
	requireStockpileName(t, emptyName.StockpileName, "")
}

func TestTasksStockpileNameNilWithoutStockpile(t *testing.T) {
	mux, db := newTestMux(t)
	insertItem(t, db, "minecraft:stick", "Палка")

	rec := do(t, mux, http.MethodPost, "/api/tasks",
		`{"name":"Чек","is_checkbox":true,"icon_item_name":"minecraft:stick"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("статус = %d, ожидается 201", rec.Code)
	}
	created := decode[dto.TaskDTO](t, rec)
	if created.StockpileID != nil || created.StockpileName != nil {
		t.Fatalf("created = %+v, ожидаются nil stockpile_id и stockpile_name", created)
	}

	rec = do(t, mux, http.MethodGet, "/api/tasks/"+itoa(created.ID), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("статус GET = %d", rec.Code)
	}
	got := decode[dto.TaskDTO](t, rec)
	if got.StockpileID != nil || got.StockpileName != nil {
		t.Fatalf("got = %+v, ожидаются nil stockpile_id и stockpile_name", got)
	}

	rec = doAs(t, mux, authmodel.User{ID: 1, Nickname: "neo"}, http.MethodGet, "/api/tasks", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("статус списка = %d", rec.Code)
	}
	page := decode[dto.TaskPageDTO](t, rec)
	if len(page.Items) != 1 {
		t.Fatalf("len(items) = %d, ожидается 1", len(page.Items))
	}
	if page.Items[0].StockpileID != nil || page.Items[0].StockpileName != nil {
		t.Fatalf("item = %+v, ожидаются nil stockpile_id и stockpile_name", page.Items[0])
	}
}
