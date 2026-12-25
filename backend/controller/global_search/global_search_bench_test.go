package global_search

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/internal/benchdb"
	repoprojects "backend/repository/projects"
	repostockpiles "backend/repository/stockpiles"
	repotasks "backend/repository/tasks"
	svcglobalsearch "backend/services/global_search"
	svcprojects "backend/services/projects"
	svcstockpiles "backend/services/stockpiles"
	svctasks "backend/services/tasks"
)

var benchGlobalSearchResponseBodySink []byte

func benchNewGlobalSearchMux(b *testing.B) (*http.ServeMux, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	projects := svcprojects.New(repoprojects.New(db))
	tasks := svctasks.New(repotasks.New(db), nil, nil, projects)
	stockpiles := svcstockpiles.New(repostockpiles.New(db))
	ctrl := New(svcglobalsearch.New(projects, tasks, stockpiles))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, db
}

func benchSeedGlobalSearch(b *testing.B, db *sql.DB) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида глобального поиска: %v", err)
	}
	defer tx.Rollback()

	const now = "2026-01-01T00:00:00Z"

	projectIDs := make([]int64, 0, 200)
	for i := 0; i < 200; i++ {
		name := fmt.Sprintf("Проект %d", i+1)
		if i%10 == 0 {
			name = "Маркер " + name
		}
		res, err := tx.Exec(
			"INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES (?, ?, ?, ?, ?)",
			name, fmt.Sprintf("Описание проекта %d", i+1), "minecraft:chest", i%3+1, now,
		)
		if err != nil {
			b.Fatalf("вставить проект %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id проекта %d: %v", i, err)
		}
		projectIDs = append(projectIDs, id)
	}

	dimensions := []string{"overworld", "nether", "end"}
	stockpileIDs := make([]int64, 0, 100)
	for i := 0; i < 100; i++ {
		name := fmt.Sprintf("Склад %d", i+1)
		if i%10 == 0 {
			name = "Маркер " + name
		}
		res, err := tx.Exec(
			"INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
			name, dimensions[i%len(dimensions)], "minecraft:chest", i, i*2, i*3, now,
		)
		if err != nil {
			b.Fatalf("вставить склад %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id склада %d: %v", i, err)
		}
		stockpileIDs = append(stockpileIDs, id)
		for j := 0; j < 5; j++ {
			if _, err := tx.Exec(
				"INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, ?, ?)",
				id, fmt.Sprintf("minecraft:item_%d", j), int64((j+1)*10),
			); err != nil {
				b.Fatalf("вставить ресурс %d склада %d: %v", j, i, err)
			}
		}
	}

	for i := 0; i < 600; i++ {
		deleted := 0
		if i%10 == 9 {
			deleted = 1
		}
		name := fmt.Sprintf("Задача %d", i+1)
		if i%10 == 0 {
			name = "Маркер " + name
		}
		res, err := tx.Exec(
			`INSERT INTO tasks (name, description, icon_item_name, is_checkbox, done, item_id, item_count, target_item_count, stockpile_id, deleted)
			 VALUES (?, ?, ?, 0, 0, ?, ?, ?, ?, ?)`,
			name, fmt.Sprintf("Собрать ресурсы для проекта %d", i%200+1), "minecraft:stone",
			"minecraft:oak_log", int64(i%10), int64(100), stockpileIDs[i%len(stockpileIDs)], deleted,
		)
		if err != nil {
			b.Fatalf("вставить задачу %d: %v", i, err)
		}
		taskID, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id задачи %d: %v", i, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)",
			projectIDs[i%len(projectIDs)], taskID,
		); err != nil {
			b.Fatalf("связать задачу %d: %v", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид глобального поиска: %v", err)
	}
}

func benchGlobalSearchDo(b *testing.B, h http.Handler, body string) *httptest.ResponseRecorder {
	b.Helper()

	req := httptest.NewRequest(http.MethodPost, "/api/globalsearch", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func BenchmarkGlobalSearchPost(b *testing.B) {
	mux, db := benchNewGlobalSearchMux(b)
	benchSeedGlobalSearch(b, db)

	cases := []struct {
		name string
		body string
		want int
	}{
		{name: "все категории", body: `{"query":"маркер"}`, want: http.StatusOK},
		{name: "только склады", body: `{"query":"склад","categories":["stockpiles"]}`, want: http.StatusOK},
		{name: "нет совпадений", body: `{"query":"нет-такого-значения"}`, want: http.StatusOK},
		{name: "некорректный запрос", body: `{"query":"маркер","categories":["unknown"]}`, want: http.StatusBadRequest},
		{name: "некорректный JSON", body: `{"query":`, want: http.StatusBadRequest},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := benchGlobalSearchDo(b, mux, tc.body)
				if rec.Code != tc.want {
					b.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, tc.want, rec.Body.String())
				}
				benchGlobalSearchResponseBodySink = rec.Body.Bytes()
			}
		})
	}
}
