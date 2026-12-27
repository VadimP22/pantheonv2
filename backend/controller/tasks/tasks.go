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

	messageInvalidBody       = "некорректное тело запроса"
	messageInvalidID         = "некорректный идентификатор"
	messageInvalidListParams = "Некорректные параметры запроса"
	messageNotFound          = "Задача не найдена"
	messageInvalidInput      = "Некорректные данные задачи"
	messageConflict          = "Конфликт при изменении задачи"
	messageListConflict      = "Не удалось получить список задач из-за конфликта"
	messageInternal          = "internal error"
)

type tasksService interface {
	Create(in model.CreateTaskInput) (model.Task, error)
	GetByID(id int64) (model.Task, error)
	ListPage(limit, offset int, userID int64, mine bool, projectID *int64, done *bool) (model.TaskPage, error)
	Update(id int64, in model.UpdateTaskInput) (model.Task, error)
	Deposit(id int64, count int64, userID ...int64) (model.Task, error)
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
		lib.WriteError(w, http.StatusBadRequest, errors.New(messageInvalidBody))
		return
	}

	m, err := c.svc.Create(toCreateModel(in))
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

func parseDoneFilter(r *http.Request) (*bool, error) {
	values := r.URL.Query()
	if !values.Has("done") {
		return nil, nil
	}
	switch values.Get("done") {
	case "true":
		v := true
		return &v, nil
	case "false":
		v := false
		return &v, nil
	default:
		return nil, fmt.Errorf("invalid done: %q", values.Get("done"))
	}
}

func (c *TasksController) handleList(w http.ResponseWriter, r *http.Request) {
	page, pageSize, err := lib.ParseListQuery(r, lib.DefaultPage, lib.DefaultPageSize, lib.MaxPageSize)
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(messageInvalidListParams))
		return
	}

	mine, err := parseMineFlag(r)
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(messageInvalidListParams))
		return
	}

	projectID, err := parseProjectFilter(r)
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(messageInvalidListParams))
		return
	}

	done, err := parseDoneFilter(r)
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(messageInvalidListParams))
		return
	}

	user, ok := lib.UserFromContext(r.Context())
	if !ok {
		lib.WriteError(w, http.StatusUnauthorized, errors.New("не авторизован"))
		return
	}

	offset := (page - 1) * pageSize
	pageData, err := c.svc.ListPage(pageSize, offset, user.ID, mine, projectID, done)
	if err != nil {
		writeTaskListError(w, err)
		return
	}
	writeTaskPage(w, pageData, page, pageSize)
}

func writeTaskListError(w http.ResponseWriter, err error) {
	if errors.Is(err, svc.ErrConflict) {
		lib.WriteError(w, http.StatusConflict, errors.New(messageListConflict))
		return
	}
	lib.WriteError(w, http.StatusInternalServerError, errors.New(messageInternal))
}

func writeTaskPage(w http.ResponseWriter, pageData model.TaskPage, page, pageSize int) {
	totalPages := 0
	if pageData.Total > 0 {
		totalPages = int((pageData.Total + int64(pageSize) - 1) / int64(pageSize))
	}
	lib.WriteJSON(w, http.StatusOK, dto.TaskPageDTO{
		Items:      toDTOList(pageData.Items),
		Total:      pageData.Total,
		TotalAll:   pageData.TotalAll,
		TotalMine:  pageData.TotalMine,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

func (c *TasksController) handleGetByID(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(messageInvalidID))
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
	var stockpileName *string
	if m.StockpileID != nil {
		name := m.StockpileName
		stockpileName = &name
	}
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
		StockpileName:   stockpileName,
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
		lib.WriteError(w, http.StatusBadRequest, errors.New(messageInvalidID))
		return
	}

	var in dto.UpdateTaskInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(messageInvalidBody))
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
		lib.WriteError(w, http.StatusBadRequest, errors.New(messageInvalidID))
		return
	}

	var in dto.DepositTaskInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(messageInvalidBody))
		return
	}

	user, ok := lib.UserFromContext(r.Context())
	if !ok {
		lib.WriteError(w, http.StatusUnauthorized, errors.New("не авторизован"))
		return
	}

	m, err := c.svc.Deposit(id, in.Count, user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(m))
}

func (c *TasksController) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(messageInvalidID))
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
		lib.WriteError(w, http.StatusNotFound, errors.New(messageNotFound))
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, errors.New(messageInvalidInput))
	case errors.Is(err, svc.ErrConflict):
		lib.WriteError(w, http.StatusConflict, errors.New(messageConflict))
	default:
		lib.WriteError(w, http.StatusInternalServerError, errors.New(messageInternal))
	}
}
