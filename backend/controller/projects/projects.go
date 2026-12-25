package projects

import (
	"errors"
	"net/http"
	"time"

	"backend/dto"
	"backend/lib"
	model "backend/model/projects"
	svcprojects "backend/services/projects"
)

const (
	projectsListPattern         = "GET /api/projects"
	projectsCreatePattern       = "POST /api/projects"
	projectsGetPattern          = "GET /api/projects/{id}"
	projectsUpdatePattern       = "PUT /api/projects/{id}"
	projectsReplaceTasksPattern = "PUT /api/projects/{id}/tasks"
	projectsDeletePattern       = "DELETE /api/projects/{id}"

	projectsNotFoundMessage     = "проект не найден"
	projectsInvalidInputMessage = "некорректные данные проекта"
	projectsConflictMessage     = "конфликт версий проекта"
	projectsInvalidQueryMessage = "некорректные параметры запроса"
	projectsInvalidBodyMessage  = "некорректное тело запроса"
	projectsInvalidIDMessage    = "некорректный идентификатор проекта"
	internalErrorMessage        = "internal error"
)

type projectsService interface {
	ListPagedWithTotal(limit, offset int, query string) ([]*model.Project, int64, error)
	CreateWithVersion(in model.CreateProjectInput) (model.Project, string, error)
	GetByIDWithVersion(id int64) (model.Project, string, error)
	Save(id int64, fields model.UpdateProjectInput, taskIDs *[]int64, expectedVersion *string) (model.Project, string, error)
	Delete(id int64) error
}

type ProjectsController struct {
	svc projectsService
}

func New(s *svcprojects.ProjectsService) *ProjectsController {
	return &ProjectsController{svc: s}
}

func (c *ProjectsController) Register(mux *http.ServeMux) {
	mux.HandleFunc(projectsListPattern, c.handleList)
	mux.HandleFunc(projectsCreatePattern, c.handleCreate)
	mux.HandleFunc(projectsGetPattern, c.handleGetByID)
	mux.HandleFunc(projectsUpdatePattern, c.handleUpdate)
	mux.HandleFunc(projectsReplaceTasksPattern, c.handleReplaceTasks)
	mux.HandleFunc(projectsDeletePattern, c.handleDelete)
}

func (c *ProjectsController) handleList(w http.ResponseWriter, r *http.Request) {
	page, pageSize, err := lib.ParseListQuery(r, lib.DefaultPage, lib.DefaultPageSize, lib.MaxPageSize)
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(projectsInvalidQueryMessage))
		return
	}
	query := r.URL.Query().Get("query")
	offset := (page - 1) * pageSize
	itemsPtr, total, err := c.svc.ListPagedWithTotal(pageSize, offset, query)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	items := make([]model.Project, len(itemsPtr))
	for i, p := range itemsPtr {
		items[i] = *p
	}
	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}
	lib.WriteJSON(w, http.StatusOK, toDTOList(items, total, page, pageSize, totalPages))
}

func (c *ProjectsController) handleCreate(w http.ResponseWriter, r *http.Request) {
	var in dto.CreateProjectInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(projectsInvalidBodyMessage))
		return
	}
	p, version, err := c.svc.CreateWithVersion(toCreateModel(in))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusCreated, toDTOWithVersion(p, version))
}

func (c *ProjectsController) handleGetByID(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(projectsInvalidIDMessage))
		return
	}
	p, version, err := c.svc.GetByIDWithVersion(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTOWithVersion(p, version))
}

func (c *ProjectsController) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(projectsInvalidIDMessage))
		return
	}
	var in dto.UpdateProjectInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(projectsInvalidBodyMessage))
		return
	}
	m, version, err := c.svc.Save(id, toUpdateModel(in), in.TaskIDs, in.ExpectedVersion)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTOWithVersion(m, version))
}

func (c *ProjectsController) handleReplaceTasks(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(projectsInvalidIDMessage))
		return
	}
	var in dto.ReplaceProjectTasksInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(projectsInvalidBodyMessage))
		return
	}
	m, version, err := c.svc.Save(id, model.UpdateProjectInput{}, in.TaskIDs, in.ExpectedVersion)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTOWithVersion(m, version))
}

func (c *ProjectsController) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(projectsInvalidIDMessage))
		return
	}
	if err := c.svc.Delete(id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svcprojects.ErrNotFound):
		lib.WriteError(w, http.StatusNotFound, errors.New(projectsNotFoundMessage))
	case errors.Is(err, svcprojects.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, errors.New(projectsInvalidInputMessage))
	case errors.Is(err, svcprojects.ErrConflict):
		lib.WriteError(w, http.StatusConflict, errors.New(projectsConflictMessage))
	default:
		lib.WriteError(w, http.StatusInternalServerError, errors.New(internalErrorMessage))
	}
}

func toDTOWithVersion(m model.Project, version string) dto.ProjectDTO {
	out := toDTO(m)
	out.Version = version
	return out
}

func toDTO(m model.Project) dto.ProjectDTO {
	updatedAt := m.UpdatedAt.Format(time.RFC3339)
	if m.UpdatedAt.IsZero() {
		updatedAt = ""
	}
	return dto.ProjectDTO{
		ID:              m.ID,
		Name:            m.Name,
		Description:     m.Description,
		IconID:          m.IconID,
		Priority:        m.Priority,
		TaskCount:       m.TaskCount,
		ProgressPercent: m.ProgressPercent,
		UpdatedAt:       updatedAt,
	}
}

func toDTOList(items []model.Project, total int64, page, pageSize, totalPages int) dto.ProjectPageDTO {
	out := make([]dto.ProjectDTO, len(items))
	for i, p := range items {
		out[i] = toDTO(p)
	}
	return dto.ProjectPageDTO{
		Items:      out,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}
}

func toCreateModel(in dto.CreateProjectInputDTO) model.CreateProjectInput {
	return model.CreateProjectInput{
		Name:        in.Name,
		Description: in.Description,
		IconID:      in.IconID,
		Priority:    in.Priority,
	}
}

func toUpdateModel(in dto.UpdateProjectInputDTO) model.UpdateProjectInput {
	return model.UpdateProjectInput{
		Name:        in.Name,
		Description: in.Description,
		IconID:      in.IconID,
		Priority:    in.Priority,
	}
}
