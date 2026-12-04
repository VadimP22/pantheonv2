// Package tasks реализует HTTP-контроллер для задач.
// Контроллер — единственное место, где модель преобразуется в DTO (и наоборот);
// параметры запроса разбираются здесь же. Реализация на стандартной net/http.
package tasks

import (
	"errors"
	"fmt"
	"net/http"

	"backend/dto"
	"backend/lib"
	model "backend/model/tasks"
	svc "backend/services/tasks"
)

// Паттерны маршрутов контроллера со служебным префиксом /api.
const (
	tasksListPattern    = "GET /api/tasks"
	tasksCreatePattern  = "POST /api/tasks"
	tasksGetPattern     = "GET /api/tasks/{id}"
	tasksUpdatePattern  = "PUT /api/tasks/{id}"
	tasksDepositPattern = "POST /api/tasks/{id}/deposit"
	tasksDeletePattern  = "DELETE /api/tasks/{id}"
)

// TasksController обрабатывает HTTP-запросы к ресурсу tasks.
type TasksController struct {
	svc *svc.TasksService
}

// New возвращает новый TasksController поверх предоставленного сервиса.
func New(s *svc.TasksService) *TasksController {
	return &TasksController{svc: s}
}

// Register регистрирует маршруты контроллера на переданном mux.
func (c *TasksController) Register(mux *http.ServeMux) {
	mux.HandleFunc(tasksListPattern, c.handleList)
	mux.HandleFunc(tasksCreatePattern, c.handleCreate)
	mux.HandleFunc(tasksGetPattern, c.handleGetByID)
	mux.HandleFunc(tasksUpdatePattern, c.handleUpdate)
	mux.HandleFunc(tasksDepositPattern, c.handleDeposit)
	mux.HandleFunc(tasksDeletePattern, c.handleDelete)
}

// handleCreate обрабатывает POST /api/tasks — создание записи.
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

// parseMineFlag разбирает query-параметр mine.
// Отсутствие параметра — режим «все задачи»; явное пустое значение — ошибка.
func parseMineFlag(r *http.Request) (bool, error) {
	values := r.URL.Query()
	if !values.Has("mine") {
		return false, nil
	}
	raw := values.Get("mine") // при повторных параметрах — первое значение
	switch raw {
	case "false", "0":
		return false, nil
	case "true", "1":
		return true, nil
	default:
		return false, fmt.Errorf("invalid mine: %q", raw)
	}
}

// handleList обрабатывает GET /api/tasks — страница задач с фильтром «мои задачи».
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
	if mine {
		items, err = c.svc.ListPagedByUser(pageSize, offset, user.ID)
	} else {
		items, err = c.svc.ListPaged(pageSize, offset)
	}
	if err != nil {
		lib.WriteError(w, http.StatusInternalServerError, fmt.Errorf("list tasks: %w", err))
		return
	}

	if mine {
		activeTotal, err = c.svc.CountByUser(user.ID)
		if err != nil {
			lib.WriteError(w, http.StatusInternalServerError, fmt.Errorf("count my tasks: %w", err))
			return
		}
		totalMine := activeTotal
		totalAll, err := c.svc.Count()
		if err != nil {
			lib.WriteError(w, http.StatusInternalServerError, fmt.Errorf("count tasks: %w", err))
			return
		}
		writeTaskPage(w, items, activeTotal, totalAll, totalMine, page, pageSize)
		return
	}

	activeTotal, err = c.svc.Count()
	if err != nil {
		lib.WriteError(w, http.StatusInternalServerError, fmt.Errorf("count tasks: %w", err))
		return
	}
	totalMine, err := c.svc.CountByUser(user.ID)
	if err != nil {
		lib.WriteError(w, http.StatusInternalServerError, fmt.Errorf("count my tasks: %w", err))
		return
	}
	writeTaskPage(w, items, activeTotal, activeTotal, totalMine, page, pageSize)
}

// writeTaskPage формирует ответ страницы задач с обоими счётчиками.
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

// handleGetByID обрабатывает GET /api/tasks/{id}.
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

// toDTO конвертирует модель в ответный DTO.
func toDTO(m model.Task) dto.TaskDTO {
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
		ProjectID:       m.ProjectID,
	}
}

// toDTOList конвертирует список моделей в список ответных DTO.
func toDTOList(items []model.Task) []dto.TaskDTO {
	out := make([]dto.TaskDTO, len(items))
	for i, m := range items {
		out[i] = toDTO(m)
	}
	return out
}

// toCreateModel конвертирует DTO создания задачи в модель создания.
// Единственная точка, где dto встречается с model; сервис dto не знает.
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

// toUpdateModel конвертирует DTO обновления в модель обновления.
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
	}
}

// handleUpdate обрабатывает PUT /api/tasks/{id} — частичное обновление.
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

// handleDeposit обрабатывает POST /api/tasks/{id}/deposit — пополнение ресурсной задачи.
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

// handleDelete обрабатывает DELETE /api/tasks/{id} — мягкое удаление задачи.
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

// writeServiceError сопоставляет ошибки сервиса с HTTP-статусами.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svc.ErrNotFound):
		lib.WriteError(w, http.StatusNotFound, err)
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, err)
	default:
		lib.WriteError(w, http.StatusInternalServerError, err)
	}
}
