package item_registry

import (
	"errors"
	"net/http"

	"backend/dto"
	"backend/lib"
	model "backend/model/item_registry"
	svc "backend/services/item_registry"
)

const itemRegistryGetPattern = "GET /api/loc/{lang}/{item}"

type ItemRegistryController struct {
	svc *svc.ItemRegistryService
}

func New(s *svc.ItemRegistryService) *ItemRegistryController {
	return &ItemRegistryController{svc: s}
}

func (c *ItemRegistryController) Register(mux *http.ServeMux) {
	mux.HandleFunc(itemRegistryGetPattern, c.handleGetByItemID)
}

func (c *ItemRegistryController) handleGetByItemID(w http.ResponseWriter, r *http.Request) {
	lang := r.PathValue("lang")
	item := r.PathValue("item")

	m, err := c.svc.GetByItemID(lang, item)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	lib.WriteJSON(w, http.StatusOK, toDTO(m))
}

func toDTO(m model.ItemLocalization) dto.ItemLocalizationDTO {
	return dto.ItemLocalizationDTO{
		ID:       m.ID,
		Lang:     m.Lang,
		ItemID:   m.ItemID,
		ItemName: m.ItemName,
	}
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svc.ErrNotFound):
		lib.WriteError(w, http.StatusNotFound, errors.New("предмет не найден"))
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректный язык или предмет"))
	case errors.Is(err, svc.ErrConflict):
		lib.WriteError(w, http.StatusConflict, errors.New("конфликт при получении данных предмета"))
	default:
		lib.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
	}
}
