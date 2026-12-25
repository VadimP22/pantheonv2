package projects

import (
	"errors"
	"fmt"
	"testing"

	model "backend/model/projects"
	repo "backend/repository/projects"
)

type errorProjectsRepository struct {
	err error
}

func (f *errorProjectsRepository) CreateWithVersion(*model.CreateProjectInput) (string, error) {
	return "", f.err
}

func (f *errorProjectsRepository) GetByIDWithVersion(int64) (*model.Project, string, error) {
	return nil, "", f.err
}

func (f *errorProjectsRepository) ListPaged(int, int, string) ([]*model.Project, error) {
	return nil, f.err
}

func (f *errorProjectsRepository) ListPagedWithTotal(int, int, string) ([]*model.Project, int64, error) {
	return nil, 0, f.err
}

func (f *errorProjectsRepository) Count(string) (int64, error) {
	return 0, f.err
}

func (f *errorProjectsRepository) Search(string) ([]*model.Project, error) {
	return nil, f.err
}

func (f *errorProjectsRepository) Update(int64, model.UpdateProjectInput) (bool, error) {
	return false, f.err
}

func (f *errorProjectsRepository) Save(int64, model.UpdateProjectInput, *[]int64, string) (*model.Project, string, error) {
	return nil, "", f.err
}

func (f *errorProjectsRepository) ReplaceTasks(int64, []int64) error {
	return f.err
}

func (f *errorProjectsRepository) LinkTask(int64, int64) error {
	return f.err
}

func (f *errorProjectsRepository) Delete(int64) (bool, error) {
	return false, f.err
}

func newClosedService(t *testing.T) *ProjectsService {
	t.Helper()
	svc, db := newServiceWithDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}
	return svc
}

func TestCreateWithVersionRepositoryError(t *testing.T) {
	svc := newClosedService(t)
	got, version, err := svc.CreateWithVersion(model.CreateProjectInput{Name: "проект", Priority: 1})
	if err == nil {
		t.Fatal("CreateWithVersion: ожидалась ошибка репозитория")
	}
	if got != (model.Project{}) || version != "" {
		t.Fatalf("CreateWithVersion вернул проект %+v, версию %q, ожидались нулевые значения", got, version)
	}
	if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict) {
		t.Fatalf("CreateWithVersion: ошибка не должна маппиться в sentinel сервиса: %v", err)
	}
}

func TestGetByIDWithVersionRepositoryError(t *testing.T) {
	svc := newClosedService(t)
	got, version, err := svc.GetByIDWithVersion(1)
	if err == nil {
		t.Fatal("GetByIDWithVersion: ожидалась ошибка репозитория")
	}
	if got != (model.Project{}) || version != "" {
		t.Fatalf("GetByIDWithVersion вернул проект %+v, версию %q, ожидались нулевые значения", got, version)
	}
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict) {
		t.Fatalf("GetByIDWithVersion: ошибка не должна маппиться в sentinel сервиса: %v", err)
	}
}

func TestListPagedRepositoryError(t *testing.T) {
	svc := newClosedService(t)
	items, err := svc.ListPaged(10, 0, "запрос")
	if err == nil {
		t.Fatal("ListPaged: ожидалась ошибка репозитория")
	}
	if items != nil {
		t.Fatalf("ListPaged вернул %+v, ожидался nil", items)
	}
}

func TestListPagedWithTotalRepositoryError(t *testing.T) {
	svc := newClosedService(t)
	items, total, err := svc.ListPagedWithTotal(10, 0, "запрос")
	if err == nil {
		t.Fatal("ListPagedWithTotal: ожидалась ошибка репозитория")
	}
	if items != nil || total != 0 {
		t.Fatalf("ListPagedWithTotal вернул items=%+v total=%d, ожидались nil и 0", items, total)
	}
	if errors.Is(err, ErrConflict) {
		t.Fatalf("ListPagedWithTotal: ошибка не должна маппиться в ErrConflict: %v", err)
	}
}

func TestCountRepositoryError(t *testing.T) {
	svc := newClosedService(t)
	total, err := svc.Count("запрос")
	if err == nil {
		t.Fatal("Count: ожидалась ошибка репозитория")
	}
	if total != 0 {
		t.Fatalf("Count вернул %d, ожидался 0", total)
	}
}

func TestUpdateRepositoryError(t *testing.T) {
	svc := newClosedService(t)
	got, err := svc.Update(1, model.UpdateProjectInput{Name: ptr("x")})
	if err == nil {
		t.Fatal("Update: ожидалась ошибка репозитория")
	}
	if got != (model.Project{}) {
		t.Fatalf("Update вернул проект %+v, ожидался нулевой", got)
	}
	if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict) {
		t.Fatalf("Update: ошибка не должна маппиться в sentinel сервиса: %v", err)
	}
}

func TestSaveRepositoryError(t *testing.T) {
	svc := newClosedService(t)
	got, version, err := svc.Save(1, model.UpdateProjectInput{Name: ptr("x")}, nil, nil)
	if err == nil {
		t.Fatal("Save: ожидалась ошибка репозитория")
	}
	if got != (model.Project{}) || version != "" {
		t.Fatalf("Save вернул проект %+v, версию %q, ожидались нулевые значения", got, version)
	}
	if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict) {
		t.Fatalf("Save: ошибка не должна маппиться в sentinel сервиса: %v", err)
	}
}

func TestReplaceTasksRepositoryError(t *testing.T) {
	svc := newClosedService(t)
	got, err := svc.ReplaceTasks(1, []int64{})
	if err == nil {
		t.Fatal("ReplaceTasks: ожидалась ошибка репозитория")
	}
	if got != (model.Project{}) {
		t.Fatalf("ReplaceTasks вернул проект %+v, ожидался нулевой", got)
	}
	if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict) {
		t.Fatalf("ReplaceTasks: ошибка не должна маппиться в sentinel сервиса: %v", err)
	}
}

func TestLinkTaskRepositoryError(t *testing.T) {
	svc := newClosedService(t)
	err := svc.LinkTask(1, 1)
	if err == nil {
		t.Fatal("LinkTask: ожидалась ошибка репозитория")
	}
	if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict) {
		t.Fatalf("LinkTask: ошибка не должна маппиться в sentinel сервиса: %v", err)
	}
}

func TestRepositorySentinelMapping(t *testing.T) {
	tests := []struct {
		name    string
		repoErr error
		wantErr error
		call    func(*ProjectsService) (model.Project, string, error)
	}{
		{
			name:    "GetByIDWithVersion: обёрнутый ErrVersionConflict",
			repoErr: fmt.Errorf("repo: %w", repo.ErrVersionConflict),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				return s.GetByIDWithVersion(1)
			},
		},
		{
			name:    "GetByIDWithVersion: обёрнутый ErrConcurrentUpdate",
			repoErr: fmt.Errorf("repo: %w", repo.ErrConcurrentUpdate),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				return s.GetByIDWithVersion(1)
			},
		},
		{
			name:    "Update: ErrNoUpdateFields",
			repoErr: repo.ErrNoUpdateFields,
			wantErr: ErrInvalidInput,
			call: func(s *ProjectsService) (model.Project, string, error) {
				project, err := s.Update(1, model.UpdateProjectInput{Name: ptr("x")})
				return project, "", err
			},
		},
		{
			name:    "Update: обёрнутый ErrVersionConflict",
			repoErr: fmt.Errorf("repo: %w", repo.ErrVersionConflict),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				project, err := s.Update(1, model.UpdateProjectInput{Name: ptr("x")})
				return project, "", err
			},
		},
		{
			name:    "Save: ErrNoUpdateFields",
			repoErr: repo.ErrNoUpdateFields,
			wantErr: ErrInvalidInput,
			call: func(s *ProjectsService) (model.Project, string, error) {
				return s.Save(1, model.UpdateProjectInput{Name: ptr("x")}, nil, nil)
			},
		},
		{
			name:    "Save: обёрнутый ErrVersionConflict",
			repoErr: fmt.Errorf("repo: %w", repo.ErrVersionConflict),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				return s.Save(1, model.UpdateProjectInput{Name: ptr("x")}, nil, nil)
			},
		},
		{
			name:    "Save: обёрнутый ErrConcurrentUpdate",
			repoErr: fmt.Errorf("repo: %w", repo.ErrConcurrentUpdate),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				return s.Save(1, model.UpdateProjectInput{Name: ptr("x")}, nil, nil)
			},
		},
		{
			name:    "ReplaceTasks: обёрнутый ErrVersionConflict",
			repoErr: fmt.Errorf("repo: %w", repo.ErrVersionConflict),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				project, err := s.ReplaceTasks(1, []int64{})
				return project, "", err
			},
		},
		{
			name:    "ReplaceTasks: обёрнутый ErrConcurrentUpdate",
			repoErr: fmt.Errorf("repo: %w", repo.ErrConcurrentUpdate),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				project, err := s.ReplaceTasks(1, []int64{})
				return project, "", err
			},
		},
		{
			name:    "LinkTask: обёрнутый ErrVersionConflict",
			repoErr: fmt.Errorf("repo: %w", repo.ErrVersionConflict),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				err := s.LinkTask(1, 1)
				return model.Project{}, "", err
			},
		},
		{
			name:    "LinkTask: обёрнутый ErrConcurrentUpdate",
			repoErr: fmt.Errorf("repo: %w", repo.ErrConcurrentUpdate),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				err := s.LinkTask(1, 1)
				return model.Project{}, "", err
			},
		},
		{
			name:    "CreateWithVersion: обёрнутый ErrConcurrentUpdate",
			repoErr: fmt.Errorf("repo: %w", repo.ErrConcurrentUpdate),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				return s.CreateWithVersion(model.CreateProjectInput{Name: "проект", Priority: 1})
			},
		},
		{
			name:    "ListPaged: обёрнутый ErrConcurrentUpdate",
			repoErr: fmt.Errorf("repo: %w", repo.ErrConcurrentUpdate),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				_, err := s.ListPaged(10, 0, "")
				return model.Project{}, "", err
			},
		},
		{
			name:    "Count: обёрнутый ErrConcurrentUpdate",
			repoErr: fmt.Errorf("repo: %w", repo.ErrConcurrentUpdate),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				_, err := s.Count("")
				return model.Project{}, "", err
			},
		},
		{
			name:    "Search: обёрнутый ErrVersionConflict",
			repoErr: fmt.Errorf("repo: %w", repo.ErrVersionConflict),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				_, err := s.Search("")
				return model.Project{}, "", err
			},
		},
		{
			name:    "ListPagedWithTotal: обёрнутый ErrConcurrentUpdate",
			repoErr: fmt.Errorf("repo: %w", repo.ErrConcurrentUpdate),
			wantErr: ErrConflict,
			call: func(s *ProjectsService) (model.Project, string, error) {
				_, _, err := s.ListPagedWithTotal(10, 0, "")
				return model.Project{}, "", err
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &ProjectsService{repo: &errorProjectsRepository{err: tc.repoErr}}
			got, version, err := tc.call(svc)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, ожидается %v", err, tc.wantErr)
			}
			if got != (model.Project{}) || version != "" {
				t.Fatalf("вернулись проект %+v и версия %q, ожидались нулевые значения", got, version)
			}
		})
	}
}

func TestSaveValidationEdgeCases(t *testing.T) {
	svc := newService(t)
	tests := []struct {
		name            string
		fields          model.UpdateProjectInput
		expectedVersion *string
	}{
		{"пустое имя", model.UpdateProjectInput{Name: ptr("")}, nil},
		{"priority = 0", model.UpdateProjectInput{Priority: ptr(0)}, nil},
		{"priority > 3", model.UpdateProjectInput{Priority: ptr(4)}, nil},
		{"пустая expected_version без задач", model.UpdateProjectInput{Name: ptr("x")}, ptr("")},
		{"пробельная expected_version без задач", model.UpdateProjectInput{Name: ptr("x")}, ptr("   ")},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, version, err := svc.Save(1, tc.fields, nil, tc.expectedVersion)
			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("err = %v, ожидается ErrInvalidInput", err)
			}
			if got != (model.Project{}) || version != "" {
				t.Fatalf("Save вернул проект %+v, версию %q, ожидались нулевые значения", got, version)
			}
		})
	}
}

func TestSaveProjectNotFound(t *testing.T) {
	svc := newService(t)
	got, version, err := svc.Save(999, model.UpdateProjectInput{Name: ptr("x")}, nil, nil)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, ожидается ErrNotFound", err)
	}
	if got != (model.Project{}) || version != "" {
		t.Fatalf("Save вернул проект %+v, версию %q, ожидались нулевые значения", got, version)
	}
}

func TestSaveTaskInAnotherProject(t *testing.T) {
	svc, db := newServiceWithDB(t)
	p1, err := svc.Create(model.CreateProjectInput{Name: "p1", Priority: 1})
	if err != nil {
		t.Fatalf("Create p1: %v", err)
	}
	p2, err := svc.Create(model.CreateProjectInput{Name: "p2", Priority: 1})
	if err != nil {
		t.Fatalf("Create p2: %v", err)
	}
	taskID := seedTaskWithCounts(t, db, 0, 0, false)
	if err := svc.LinkTask(p2.ID, taskID); err != nil {
		t.Fatalf("LinkTask p2: %v", err)
	}
	_, version, err := svc.GetByIDWithVersion(p1.ID)
	if err != nil {
		t.Fatalf("GetByIDWithVersion p1: %v", err)
	}

	got, newVersion, err := svc.Save(
		p1.ID,
		model.UpdateProjectInput{Name: ptr("новое")},
		&[]int64{taskID},
		&version,
	)
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("err = %v, ожидается ErrInvalidInput", err)
	}
	if got != (model.Project{}) || newVersion != "" {
		t.Fatalf("Save вернул проект %+v, версию %q, ожидались нулевые значения", got, newVersion)
	}

	current, err := svc.GetByID(p1.ID)
	if err != nil {
		t.Fatalf("GetByID p1: %v", err)
	}
	if current.Name != p1.Name || current.TaskCount != 0 {
		t.Fatalf("проект изменился после ошибки: %+v", current)
	}
}

func TestLinkTaskProjectNotFound(t *testing.T) {
	svc, db := newServiceWithDB(t)
	taskID := seedTaskWithCounts(t, db, 0, 0, false)

	if err := svc.LinkTask(999, taskID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, ожидается ErrNotFound", err)
	}
}
