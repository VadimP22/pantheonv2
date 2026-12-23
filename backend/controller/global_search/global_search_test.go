package global_search

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"backend/dto"
	"backend/internal/testdb"
	repoprojects "backend/repository/projects"
	repostockpiles "backend/repository/stockpiles"
	repotasks "backend/repository/tasks"
	svcglobalsearch "backend/services/global_search"
	svcprojects "backend/services/projects"
	svcstockpiles "backend/services/stockpiles"
	svctasks "backend/services/tasks"
)

func newTestMux(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	projects := svcprojects.New(repoprojects.New(db))
	tasks := svctasks.New(repotasks.New(db), nil, nil, projects)
	stockpiles := svcstockpiles.New(repostockpiles.New(db))
	ctrl := New(svcglobalsearch.New(projects, tasks, stockpiles))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, db
}

func do(t *testing.T, h http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/api/globalsearch", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder) dto.GlobalSearchResponseDTO {
	t.Helper()

	var res dto.GlobalSearchResponseDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("декодировать тело: %v (body=%q)", err, rec.Body.String())
	}
	return res
}

func assertErrorBody(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("декодировать ошибку: %v (body=%q)", err, rec.Body.String())
	}
	if len(body) != 1 || body["error"] != want {
		t.Fatalf("тело ошибки = %v, ожидается error=%q", body, want)
	}
}

func insertProject(t *testing.T, db *sql.DB, name, description, icon string, priority int) int64 {
	t.Helper()

	res, err := db.Exec(
		"INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES (?, ?, ?, ?, '')",
		name, description, icon, priority,
	)
	if err != nil {
		t.Fatalf("вставить проект: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id проекта: %v", err)
	}
	return id
}

func insertTask(t *testing.T, db *sql.DB, name, description, icon string, deleted int) int64 {
	t.Helper()

	res, err := db.Exec(
		`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, deleted)
		 VALUES (?, ?, ?, 1, 0, '', 0, 0, ?)`,
		name, description, icon, deleted,
	)
	if err != nil {
		t.Fatalf("вставить задачу: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id задачи: %v", err)
	}
	return id
}

func insertStockpile(t *testing.T, db *sql.DB, name, dimension, icon string) int64 {
	t.Helper()

	res, err := db.Exec(
		"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, 0, 0, 0, '')",
		name, dimension, icon,
	)
	if err != nil {
		t.Fatalf("вставить склад: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id склада: %v", err)
	}
	return id
}

func TestGlobalSearchSuccess(t *testing.T) {
	mux, db := newTestMux(t)

	projectID := insertProject(t, db, "Маркер проект", "описание", "minecraft:chest", 1)
	taskID := insertTask(t, db, "Маркер задача", "текст", "minecraft:pickaxe", 0)
	stockpileID := insertStockpile(t, db, "Маркер склад", "overworld", "minecraft:barrel")
	insertTask(t, db, "Маркер удалённая", "", "minecraft:stick", 1)

	rec := do(t, mux, `{"query":"  мАрКеР  "}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusOK, rec.Body.String())
	}
	res := decodeResponse(t, rec)
	if len(res.Sections) != 3 {
		t.Fatalf("секций = %d, ожидается 3", len(res.Sections))
	}

	wantIDs := []string{"projects", "tasks", "stockpiles"}
	wantTitles := []string{"Проекты", "Задачи", "Склады"}
	for i, section := range res.Sections {
		if section.ID != wantIDs[i] || section.Title != wantTitles[i] {
			t.Fatalf("секция[%d] = %+v", i, section)
		}
		if len(section.Results) != 1 {
			t.Fatalf("секция %q: результатов = %d, ожидается 1", section.ID, len(section.Results))
		}
	}

	project := res.Sections[0].Results[0]
	if project.ID != strconv.FormatInt(projectID, 10) || project.Kind != "project" ||
		project.Glyph != "minecraft:chest" || project.Title != "Маркер проект" ||
		project.Description != "описание" || project.Badge != "Низкий" || project.Meta != "" {
		t.Fatalf("результат проекта = %+v", project)
	}

	task := res.Sections[1].Results[0]
	if task.ID != strconv.FormatInt(taskID, 10) || task.Kind != "task" ||
		task.Glyph != "minecraft:pickaxe" || task.Title != "Маркер задача" ||
		task.Description != "текст" || task.Badge != "" || task.Meta != "" {
		t.Fatalf("результат задачи = %+v", task)
	}

	stockpile := res.Sections[2].Results[0]
	if stockpile.ID != strconv.FormatInt(stockpileID, 10) || stockpile.Kind != "stockpile" ||
		stockpile.Glyph != "minecraft:barrel" || stockpile.Title != "Маркер склад" ||
		stockpile.Description != "" || stockpile.Badge != "" || stockpile.Meta != "overworld" {
		t.Fatalf("результат склада = %+v", stockpile)
	}

	var raw struct {
		Sections []struct {
			Results []map[string]any `json:"results"`
		} `json:"sections"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("декодировать raw: %v", err)
	}
	if _, ok := raw.Sections[1].Results[0]["badge"]; ok {
		t.Fatal("badge задачи должен отсутствовать в JSON")
	}
	if _, ok := raw.Sections[2].Results[0]["description"]; !ok {
		t.Fatal("description склада должен присутствовать в JSON")
	}
	if _, ok := raw.Sections[2].Results[0]["badge"]; ok {
		t.Fatal("badge склада должен отсутствовать в JSON")
	}
}

func TestGlobalSearchEmptyBodySerialization(t *testing.T) {
	mux, _ := newTestMux(t)

	rec := do(t, mux, `{"query":"нет совпадений"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), `"sections":[]`) {
		t.Fatalf("тело = %q, ожидается sections: []", rec.Body.String())
	}
	res := decodeResponse(t, rec)
	if res.Sections == nil || len(res.Sections) != 0 {
		t.Fatalf("секции = %+v, ожидается пустой не-nil слайс", res.Sections)
	}
}

func TestGlobalSearchCategories(t *testing.T) {
	mux, db := newTestMux(t)
	insertProject(t, db, "Маркер проект", "", "i", 1)
	insertTask(t, db, "Маркер задача", "", "i", 0)
	insertStockpile(t, db, "Маркер склад", "overworld", "i")

	cases := []struct {
		name string
		body string
		want []string
	}{
		{"пустой массив — все категории", `{"query":"маркер","categories":[]}`, []string{"projects", "tasks", "stockpiles"}},
		{"только задачи", `{"query":"маркер","categories":["tasks"]}`, []string{"tasks"}},
		{"дубликаты", `{"query":"маркер","categories":["tasks","tasks","projects"]}`, []string{"projects", "tasks"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, mux, tc.body)
			if rec.Code != http.StatusOK {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
			}
			res := decodeResponse(t, rec)
			got := make([]string, 0, len(res.Sections))
			for _, section := range res.Sections {
				got = append(got, section.ID)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("секции = %v, ожидается %v", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("секции = %v, ожидается %v", got, tc.want)
				}
			}
		})
	}
}

func TestGlobalSearchBadRequest(t *testing.T) {
	mux, _ := newTestMux(t)

	cases := []struct {
		name string
		body string
	}{
		{"невалидный JSON", `{"query":`},
		{"пустая строка", `{"query":""}`},
		{"пробелы", `{"query":"   "}`},
		{"неизвестная категория", `{"query":"маркер","categories":["unknown"]}`},
		{"отсутствует query", `{}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, mux, tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
			assertErrorBody(t, rec, globalSearchInvalidMessage)
		})
	}
}

func TestGlobalSearchInternalError(t *testing.T) {
	db := testdb.New(t)
	projects := svcprojects.New(repoprojects.New(db))
	tasks := svctasks.New(repotasks.New(db), nil, nil, projects)
	stockpiles := svcstockpiles.New(repostockpiles.New(db))
	ctrl := New(svcglobalsearch.New(projects, tasks, stockpiles))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	rec := do(t, mux, `{"query":"маркер"}`)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, http.StatusInternalServerError, rec.Body.String())
	}
	assertErrorBody(t, rec, internalErrorMessage)
}

func TestGlobalSearchSectionLimit(t *testing.T) {
	mux, db := newTestMux(t)

	projectIDs := make([]int64, 0, 150)
	for i := 0; i < 150; i++ {
		projectIDs = append(projectIDs, insertProject(t, db, fmt.Sprintf("Массовый %03d", i), "", "i", 1))
	}

	rec := do(t, mux, `{"query":"массовый","categories":["projects"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
	}
	res := decodeResponse(t, rec)
	if len(res.Sections) != 1 || len(res.Sections[0].Results) != 50 {
		t.Fatalf("результаты = %d секций, ожидается 50 результатов в одной секции", len(res.Sections))
	}
	for i, result := range res.Sections[0].Results {
		want := strconv.FormatInt(projectIDs[i], 10)
		if result.ID != want {
			t.Fatalf("results[%d].ID = %q, ожидается %q", i, result.ID, want)
		}
	}
}
