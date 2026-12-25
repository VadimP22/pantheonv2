package projects

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	model "backend/model/projects"
)

var benchProjectsResponseSink []byte

type benchProjectsFakeService struct {
	projects    []*model.Project
	total       int64
	updatedAt   time.Time
	version     string
	nextVersion string
}

func (f *benchProjectsFakeService) ListPaged(limit, offset int, query string) ([]*model.Project, error) {
	if offset < 0 || offset >= len(f.projects) {
		return []*model.Project{}, nil
	}
	end := offset + limit
	if end > len(f.projects) {
		end = len(f.projects)
	}
	return f.projects[offset:end], nil
}

func (f *benchProjectsFakeService) Count(query string) (int64, error) {
	return f.total, nil
}

func (f *benchProjectsFakeService) ListPagedWithTotal(limit, offset int, query string) ([]*model.Project, int64, error) {
	items, err := f.ListPaged(limit, offset, query)
	return items, f.total, err
}

func (f *benchProjectsFakeService) CreateWithVersion(in model.CreateProjectInput) (model.Project, string, error) {
	return model.Project{
		ID:          int64(len(f.projects) + 1),
		Name:        in.Name,
		Description: in.Description,
		IconID:      in.IconID,
		Priority:    in.Priority,
		UpdatedAt:   f.updatedAt,
	}, f.version, nil
}

func (f *benchProjectsFakeService) Delete(int64) error {
	return nil
}

func (f *benchProjectsFakeService) GetByIDWithVersion(id int64) (model.Project, string, error) {
	if id >= 1 && int(id) <= len(f.projects) {
		return *f.projects[id-1], f.version, nil
	}
	return model.Project{}, f.version, nil
}

func (f *benchProjectsFakeService) Save(id int64, fields model.UpdateProjectInput, taskIDs *[]int64, expectedVersion *string) (model.Project, string, error) {
	p := *f.projects[0]
	p.ID = id
	if fields.Name != nil {
		p.Name = *fields.Name
	}
	if fields.Description != nil {
		p.Description = *fields.Description
	}
	if fields.IconID != nil {
		p.IconID = *fields.IconID
	}
	if fields.Priority != nil {
		p.Priority = *fields.Priority
	}
	if taskIDs != nil {
		p.TaskCount = int64(len(*taskIDs))
	}
	return p, f.nextVersion, nil
}

func benchNewProjectsMux(b *testing.B) *http.ServeMux {
	b.Helper()

	projects := make([]*model.Project, 300)
	updatedAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for i := range projects {
		projects[i] = &model.Project{
			ID:              int64(i + 1),
			Name:            fmt.Sprintf("Проект %d", i+1),
			Description:     fmt.Sprintf("Описание проекта %d", i+1),
			IconID:          "minecraft:chest",
			Priority:        i%3 + 1,
			UpdatedAt:       updatedAt,
			TaskCount:       int64(i % 5),
			ProgressPercent: int64((i * 7) % 101),
		}
	}
	fake := &benchProjectsFakeService{
		projects:    projects,
		total:       int64(len(projects)),
		updatedAt:   updatedAt,
		version:     "version-1",
		nextVersion: "version-2",
	}
	ctrl := &ProjectsController{svc: fake}
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux
}

func BenchmarkProjectsControllerList(b *testing.B) {
	mux := benchNewProjectsMux(b)
	cases := []struct {
		name   string
		target string
	}{
		{name: "по умолчанию", target: "/api/projects"},
		{name: "с фильтром и пагинацией", target: "/api/projects?page=2&page_size=50&query=project"},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				req := httptest.NewRequest(http.MethodGet, tc.target, nil)
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
				}
				benchProjectsResponseSink = rec.Body.Bytes()
			}
		})
	}
}

func BenchmarkProjectsControllerCreate(b *testing.B) {
	mux := benchNewProjectsMux(b)
	body := []byte(`{"name":"Проект","description":"Описание","icon_id":"minecraft:chest","priority":2}`)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/projects", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		benchProjectsResponseSink = rec.Body.Bytes()
	}
}

func BenchmarkProjectsControllerGetByID(b *testing.B) {
	mux := benchNewProjectsMux(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/projects/1", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchProjectsResponseSink = rec.Body.Bytes()
	}
}

func BenchmarkProjectsControllerUpdate(b *testing.B) {
	mux := benchNewProjectsMux(b)
	body := []byte(`{"name":"Новое имя","description":"Новое описание","icon_id":"minecraft:chest","priority":3,"task_ids":[1,2],"expected_version":"version-1"}`)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPut, "/api/projects/1", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchProjectsResponseSink = rec.Body.Bytes()
	}
}

func BenchmarkProjectsControllerReplaceTasks(b *testing.B) {
	mux := benchNewProjectsMux(b)
	body := []byte(`{"task_ids":[1,2,3],"expected_version":"version-1"}`)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPut, "/api/projects/1/tasks", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchProjectsResponseSink = rec.Body.Bytes()
	}
}
