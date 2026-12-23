package item_completions

import (
	"errors"
	"net/http"

	"backend/dto"
	"backend/lib"
	svc "backend/services/item_completions"
)

const itemCompletionsPattern = "POST /api/itemcompletions"

type ItemCompletionsController struct {
	svc *svc.ItemCompletionsService
}

func New(s *svc.ItemCompletionsService) *ItemCompletionsController {
	return &ItemCompletionsController{svc: s}
}

func (c *ItemCompletionsController) Register(mux *http.ServeMux) {
	mux.HandleFunc(itemCompletionsPattern, c.handleCompletions)
}

func (c *ItemCompletionsController) handleCompletions(w http.ResponseWriter, r *http.Request) {
	var in dto.ItemCompletionInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректный JSON"))
		return
	}

	items, err := c.svc.CompletionsWithNames(in.Query, in.Limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(items))
}

func toDTO(items []svc.ItemCompletion) dto.ItemCompletionDTO {
	ids := make([]string, len(items))
	names := make(map[string]string, len(items))
	for i, item := range items {
		ids[i] = item.ItemID
		if item.ItemName != "" {
			names[item.ItemID] = item.ItemName
		}
	}
	return dto.ItemCompletionDTO{Items: ids, Count: len(ids), ItemNames: names}
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, errors.New("некорректный запрос автодополнения"))
	case errors.Is(err, svc.ErrConflict):
		lib.WriteError(w, http.StatusConflict, errors.New("конфликт при получении подсказок"))
	default:
		lib.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
	}
}
