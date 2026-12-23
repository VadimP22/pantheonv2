package stockpiles

import (
	"errors"
	"net/http"
	"time"

	"backend/dto"
	"backend/lib"
	model "backend/model/stockpiles"
	svc "backend/services/stockpiles"
)

const (
	stockpilesListPattern   = "GET /api/stockpiles"
	stockpilesCreatePattern = "POST /api/stockpiles"
	stockpilesGetPattern    = "GET /api/stockpiles/{id}"
	stockpilesUpdatePattern = "PUT /api/stockpiles/{id}"
	stockpilesDeletePattern = "DELETE /api/stockpiles/{id}"
)

type StockpilesController struct {
	svc *svc.StockpilesService
}

func New(s *svc.StockpilesService) *StockpilesController {
	return &StockpilesController{svc: s}
}

func (c *StockpilesController) Register(mux *http.ServeMux) {
	mux.HandleFunc(stockpilesListPattern, c.handleList)
	mux.HandleFunc(stockpilesCreatePattern, c.handleCreate)
	mux.HandleFunc(stockpilesGetPattern, c.handleGetByID)
	mux.HandleFunc(stockpilesUpdatePattern, c.handleUpdate)
	mux.HandleFunc(stockpilesDeletePattern, c.handleDelete)
}

func (c *StockpilesController) handleList(w http.ResponseWriter, r *http.Request) {
	page, pageSize, err := lib.ParseListQuery(r, lib.DefaultPage, lib.DefaultPageSize, lib.MaxPageSize)
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректные параметры пагинации"))
		return
	}

	offset := (page - 1) * pageSize
	items, total, err := c.svc.ListPagedWithTotal(pageSize, offset)
	if err != nil {
		writeStockpileListError(w, "list stockpiles", err)
		return
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}

	resp := dto.StockpilePageDTO{
		Items:      toDTOList(items),
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}
	lib.WriteJSON(w, http.StatusOK, resp)
}

func (c *StockpilesController) handleCreate(w http.ResponseWriter, r *http.Request) {
	var in dto.CreateStockpileInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректный JSON"))
		return
	}

	m, err := c.svc.Create(model.Stockpile{
		Name:      in.Name,
		Dimension: in.Dimension,
		IconName:  in.IconName,
		X:         in.X,
		Y:         in.Y,
		Z:         in.Z,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusCreated, toDTO(m))
}

func (c *StockpilesController) handleGetByID(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректный идентификатор склада"))
		return
	}

	m, err := c.svc.GetByID(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(m))
}

func (c *StockpilesController) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректный идентификатор склада"))
		return
	}

	var in dto.UpdateStockpileInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректный JSON"))
		return
	}

	m, err := c.svc.Update(id, toUpdateModel(in))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(m))
}

func (c *StockpilesController) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректный идентификатор склада"))
		return
	}

	if err := c.svc.Delete(id); err != nil {
		writeStockpileDeleteError(w, id, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeStockpileListError(w http.ResponseWriter, _ string, err error) {
	if errors.Is(err, svc.ErrConflict) {
		lib.WriteError(w, http.StatusConflict, errors.New("конфликт при чтении складов"))
		return
	}
	lib.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
}

func writeStockpileDeleteError(w http.ResponseWriter, _ int64, err error) {
	if errors.Is(err, svc.ErrConflict) {
		lib.WriteError(w, http.StatusConflict, errors.New("конфликт при удалении склада"))
		return
	}
	lib.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
}

func toDTOList(items []model.Stockpile) []dto.StockpileDTO {
	out := make([]dto.StockpileDTO, len(items))
	for i, m := range items {
		out[i] = toDTO(m)
	}
	return out
}

func toDTO(m model.Stockpile) dto.StockpileDTO {
	updatedAt := ""
	if !m.UpdatedAt.IsZero() {
		updatedAt = m.UpdatedAt.UTC().Format(time.RFC3339)
	}

	return dto.StockpileDTO{
		ID:            m.ID,
		Name:          m.Name,
		Dimension:     m.Dimension,
		IconName:      m.IconName,
		X:             m.X,
		Y:             m.Y,
		Z:             m.Z,
		UpdatedAt:     updatedAt,
		ItemCount:     m.ItemCount,
		ItemTypeCount: m.ItemTypeCount,
	}
}

func toUpdateModel(in dto.UpdateStockpileInputDTO) model.UpdateStockpileInput {
	return model.UpdateStockpileInput{
		Name:      in.Name,
		Dimension: in.Dimension,
		IconName:  in.IconName,
		X:         in.X,
		Y:         in.Y,
		Z:         in.Z,
	}
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svc.ErrNotFound):
		lib.WriteError(w, http.StatusNotFound, errors.New("склад не найден"))
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректные данные склада"))
	case errors.Is(err, svc.ErrConflict):
		lib.WriteError(w, http.StatusConflict, errors.New("конфликт при сохранении склада"))
	default:
		lib.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
	}
}
