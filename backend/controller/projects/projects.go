package projects

import (
	"errors"
	"fmt"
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
)

type ProjectsController struct {
	svc *svcprojects.ProjectsService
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
}

func (c *ProjectsController) handleList(w http.ResponseWriter, r *http.Request) {
	page, pageSize, err := lib.ParseListQuery(r, lib.DefaultPage, lib.DefaultPageSize, lib.MaxPageSize)
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, fmt.Errorf("invalid list query: %w", err))
		return
	}
	query := r.URL.Query().Get("query")
	offset := (page - 1) * pageSize
	itemsPtr, err := c.svc.ListPaged(pageSize, offset, query)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	items := make([]model.Project, len(itemsPtr))
	for i, p := range itemsPtr {
		items[i] = *p
	}
	total, err := c.svc.Count(query)
	if err != nil {
		writeServiceError(w, err)
		return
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
		lib.WriteError(w, http.StatusBadRequest, fmt.Errorf("invalid body: %w", err))
		return
	}
	m, err := c.svc.Create(toCreateModel(in))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusCreated, toDTO(m))
}

func (c *ProjectsController) handleGetByID(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}
	p, err := c.svc.GetByID(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(p))
}

func (c *ProjectsController) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}
	var in dto.UpdateProjectInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, fmt.Errorf("invalid body: %w", err))
		return
	}
	m, err := c.svc.Update(id, toUpdateModel(in))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(m))
}

func (c *ProjectsController) handleReplaceTasks(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}
	var in dto.ReplaceProjectTasksInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, fmt.Errorf("invalid body: %w", err))
		return
	}
	var taskIDs []int64
	if in.TaskIDs != nil {
		taskIDs = *in.TaskIDs
	}
	m, err := c.svc.ReplaceTasks(id, taskIDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(m))
}

func writeServiceError(w http.ResponseWriter, err error) {
	if errors.Is(err, svcprojects.ErrNotFound) {
		lib.WriteError(w, http.StatusNotFound, fmt.Errorf("%w", svcprojects.ErrNotFound))
		return
	}
	if errors.Is(err, svcprojects.ErrInvalidInput) {
		lib.WriteError(w, http.StatusBadRequest, fmt.Errorf("%w", svcprojects.ErrInvalidInput))
		return
	}
	lib.WriteError(w, http.StatusInternalServerError, fmt.Errorf("internal error"))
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
