package tasks

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"backend/dto"
	"backend/lib"
	model "backend/model/tasks"
	svc "backend/services/tasks"
)

const (
	tasksListPattern    = "GET /api/tasks"
	tasksCreatePattern  = "POST /api/tasks"
	tasksGetPattern     = "GET /api/tasks/{id}"
	tasksUpdatePattern  = "PUT /api/tasks/{id}"
	tasksDepositPattern = "POST /api/tasks/{id}/deposit"
	tasksDeletePattern  = "DELETE /api/tasks/{id}"
)

type tasksService interface {
	Create(in model.CreateTaskInput) (int64, error)
	GetByID(id int64) (model.Task, error)
	ListPaged(limit, offset int) ([]model.Task, error)
	ListPagedByUser(limit, offset int, userID int64) ([]model.Task, error)
	ListPagedByProject(projectID int64, limit, offset int) ([]model.Task, error)
	ListPagedByProjectAndUser(projectID, userID int64, limit, offset int) ([]model.Task, error)
	Count() (int64, error)
	CountByUser(userID int64) (int64, error)
	CountByProject(projectID int64) (int64, error)
	CountByProjectAndUser(projectID, userID int64) (int64, error)
	Update(id int64, in model.UpdateTaskInput) (model.Task, error)
	Deposit(id int64, count int64) (model.Task, error)
	Delete(id int64) error
}

type TasksController struct {
	svc tasksService
}

func New(s *svc.TasksService) *TasksController {
	return &TasksController{svc: s}
}

func (c *TasksController) Register(mux *http.ServeMux) {
	mux.HandleFunc(tasksListPattern, c.handleList)
	mux.HandleFunc(tasksCreatePattern, c.handleCreate)
	mux.HandleFunc(tasksGetPattern, c.handleGetByID)
	mux.HandleFunc(tasksUpdatePattern, c.handleUpdate)
	mux.HandleFunc(tasksDepositPattern, c.handleDeposit)
	mux.HandleFunc(tasksDeletePattern, c.handleDelete)
}

func (c *TasksController) handleCreate(w http.ResponseWriter, r *http.Request) {
	var in dto.CreateTaskInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}

	id, err := c.svc.Create(toCreateModel(in))
	if err != nil {
		writeServiceError(w, err)
		return
	}

	m, err := c.svc.GetByID(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusCreated, toDTO(m))
}

func parseMineFlag(r *http.Request) (bool, error) {
	values := r.URL.Query()
	if !values.Has("mine") {
		return false, nil
	}
	raw := values.Get("mine")
	switch raw {
	case "false", "0":
		return false, nil
	case "true", "1":
		return true, nil
	default:
		return false, fmt.Errorf("invalid mine: %q", raw)
	}
}

func parseProjectFilter(r *http.Request) (*int64, error) {
	values := r.URL.Query()
	if !values.Has("project_id") {
		return nil, nil
	}
	raw := values.Get("project_id")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 1 {
		return nil, fmt.Errorf("invalid project_id: %q", raw)
	}
	return &id, nil
}

func (c *TasksController) handleList(w http.ResponseWriter, r *http.Request) {
	page, pageSize, err := lib.ParseListQuery(r, lib.DefaultPage, lib.DefaultPageSize, lib.MaxPageSize)
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, fmt.Errorf("list tasks: %w", err))
		return
	}

	mine, err := parseMineFlag(r)
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, fmt.Errorf("list tasks: %w", err))
		return
	}

	projectID, err := parseProjectFilter(r)
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, fmt.Errorf("list tasks: %w", err))
		return
	}

	user, ok := lib.UserFromContext(r.Context())
	if !ok {
		lib.WriteError(w, http.StatusUnauthorized, errors.New("не авторизован"))
		return
	}

	offset := (page - 1) * pageSize
	var (
		items       []model.Task
		activeTotal int64
	)
	switch {
	case projectID != nil && mine:
		items, err = c.svc.ListPagedByProjectAndUser(*projectID, user.ID, pageSize, offset)
		if err != nil {
			writeTaskListError(w, "list project tasks", err)
			return
		}
		activeTotal, err = c.svc.CountByProjectAndUser(*projectID, user.ID)
		if err != nil {
			writeTaskListError(w, "count project tasks by user", err)
			return
		}
	case projectID != nil:
		items, err = c.svc.ListPagedByProject(*projectID, pageSize, offset)
		if err != nil {
			writeTaskListError(w, "list project tasks", err)
			return
		}
		activeTotal, err = c.svc.CountByProject(*projectID)
		if err != nil {
			writeTaskListError(w, "count project tasks", err)
			return
		}
	case mine:
		items, err = c.svc.ListPagedByUser(pageSize, offset, user.ID)
		if err != nil {
			writeTaskListError(w, "list my tasks", err)
			return
		}
		activeTotal, err = c.svc.CountByUser(user.ID)
		if err != nil {
			writeTaskListError(w, "count my tasks", err)
			return
		}
	default:
		items, err = c.svc.ListPaged(pageSize, offset)
		if err != nil {
			writeTaskListError(w, "list tasks", err)
			return
		}
		activeTotal, err = c.svc.Count()
		if err != nil {
			writeTaskListError(w, "count tasks", err)
			return
		}
	}

	totalAll := activeTotal
	if mine || projectID != nil {
		totalAll, err = c.svc.Count()
		if err != nil {
			writeTaskListError(w, "count tasks", err)
			return
		}
	}
	totalMine := activeTotal
	if !mine || projectID != nil {
		totalMine, err = c.svc.CountByUser(user.ID)
		if err != nil {
			writeTaskListError(w, "count my tasks", err)
			return
		}
	}
	writeTaskPage(w, items, activeTotal, totalAll, totalMine, page, pageSize)
}

func writeTaskListError(w http.ResponseWriter, context string, err error) {
	wrapped := fmt.Errorf("%s: %w", context, err)
	if errors.Is(err, svc.ErrConflict) {
		lib.WriteError(w, http.StatusConflict, wrapped)
		return
	}
	lib.WriteError(w, http.StatusInternalServerError, wrapped)
}

func writeTaskPage(w http.ResponseWriter, items []model.Task, total, totalAll, totalMine int64, page, pageSize int) {
	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}
	lib.WriteJSON(w, http.StatusOK, dto.TaskPageDTO{
		Items:      toDTOList(items),
		Total:      total,
		TotalAll:   totalAll,
		TotalMine:  totalMine,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

func (c *TasksController) handleGetByID(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}

	m, err := c.svc.GetByID(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(m))
}

func toDTO(m model.Task) dto.TaskDTO {
	stockpileName := m.StockpileName
	return dto.TaskDTO{
		ID:              m.ID,
		Name:            m.Name,
		Description:     m.Description,
		IconItemName:    m.IconItemName,
		IsCheckbox:      m.IsCheckbox,
		Done:            m.Done,
		Deleted:         m.Deleted,
		ItemID:          m.ItemID,
		ItemCount:       m.ItemCount,
		TargetItemCount: m.TargetItemCount,
		StockpileID:     m.StockpileID,
		StockpileName:   &stockpileName,
		ProjectID:       m.ProjectID,
	}
}

func toDTOList(items []model.Task) []dto.TaskDTO {
	out := make([]dto.TaskDTO, len(items))
	for i, m := range items {
		out[i] = toDTO(m)
	}
	return out
}

func toCreateModel(in dto.CreateTaskInputDTO) model.CreateTaskInput {
	return model.CreateTaskInput{
		Name:            in.Name,
		Description:     in.Description,
		IconItemName:    in.IconItemName,
		IsCheckbox:      in.IsCheckbox,
		ItemID:          in.ItemID,
		ItemCount:       in.ItemCount,
		TargetItemCount: in.TargetItemCount,
		StockpileID:     in.StockpileID,
		ProjectID:       in.ProjectID,
	}
}

func toUpdateModel(in dto.UpdateTaskInputDTO) model.UpdateTaskInput {
	return model.UpdateTaskInput{
		Name:            in.Name,
		Description:     in.Description,
		IconItemName:    in.IconItemName,
		IsCheckbox:      in.IsCheckbox,
		Done:            in.Done,
		ItemID:          in.ItemID,
		ItemCount:       in.ItemCount,
		TargetItemCount: in.TargetItemCount,
		StockpileID:     in.StockpileID,
		ProjectID:       in.ProjectID,
	}
}

func (c *TasksController) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}

	var in dto.UpdateTaskInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}

	m, err := c.svc.Update(id, toUpdateModel(in))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(m))
}

func (c *TasksController) handleDeposit(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}

	var in dto.DepositTaskInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}

	m, err := c.svc.Deposit(id, in.Count)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(m))
}

func (c *TasksController) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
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
	case errors.Is(err, svc.ErrNotFound):
		lib.WriteError(w, http.StatusNotFound, err)
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, err)
	case errors.Is(err, svc.ErrConflict):
		lib.WriteError(w, http.StatusConflict, err)
	default:
		lib.WriteError(w, http.StatusInternalServerError, err)
	}
}
