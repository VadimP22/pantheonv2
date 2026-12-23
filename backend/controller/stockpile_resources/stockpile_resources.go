package stockpile_resources

import (
	"errors"
	"net/http"

	"backend/dto"
	"backend/lib"
	model "backend/model/stockpile_resources"
	svc "backend/services/stockpile_resources"
)

const (
	resourcesListPattern     = "GET /api/stockpiles/{id}/resources"
	resourcesDepositPattern  = "POST /api/stockpiles/{id}/resources/deposit"
	resourcesWithdrawPattern = "POST /api/stockpiles/{id}/resources/withdraw"
)

type StockpileResourcesController struct {
	svc *svc.StockpileResourcesService
}

func New(s *svc.StockpileResourcesService) *StockpileResourcesController {
	return &StockpileResourcesController{svc: s}
}

func (c *StockpileResourcesController) Register(mux *http.ServeMux) {
	mux.HandleFunc(resourcesListPattern, c.handleList)
	mux.HandleFunc(resourcesDepositPattern, c.handleDeposit)
	mux.HandleFunc(resourcesWithdrawPattern, c.handleWithdraw)
}

func (c *StockpileResourcesController) handleList(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректный идентификатор склада"))
		return
	}

	items, err := c.svc.ListByStockpile(id, r.URL.Query().Get("query"))
	if err != nil {
		writeServiceError(w, err)
		return
	}

	lib.WriteJSON(w, http.StatusOK, toDTOList(items))
}

func (c *StockpileResourcesController) handleDeposit(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректный идентификатор склада"))
		return
	}

	var in dto.ChangeStockpileResourceInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректный JSON"))
		return
	}

	m, err := c.svc.Deposit(id, in.ItemID, in.Count)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(m))
}

func (c *StockpileResourcesController) handleWithdraw(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректный идентификатор склада"))
		return
	}

	var in dto.ChangeStockpileResourceInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректный JSON"))
		return
	}

	if err := c.svc.Withdraw(id, in.ItemID, in.Count); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toDTOList(items []model.StockpileResource) []dto.StockpileResourceDTO {
	out := make([]dto.StockpileResourceDTO, len(items))
	for i, m := range items {
		out[i] = toDTO(m)
	}
	return out
}

func toDTO(m model.StockpileResource) dto.StockpileResourceDTO {
	return dto.StockpileResourceDTO{
		ID:          m.ID,
		StockpileID: m.StockpileID,
		ItemID:      m.ItemID,
		ItemCount:   m.ItemCount,
	}
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svc.ErrNotFound):
		lib.WriteError(w, http.StatusNotFound, errors.New("склад или ресурс не найден"))
	case errors.Is(err, svc.ErrInsufficient):
		lib.WriteError(w, http.StatusConflict, errors.New("недостаточно ресурсов для списания"))
	case errors.Is(err, svc.ErrConflict):
		lib.WriteError(w, http.StatusConflict, errors.New("конфликт при изменении ресурсов склада"))
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректные данные ресурса"))
	default:
		lib.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
	}
}
