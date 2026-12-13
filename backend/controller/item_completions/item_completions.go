package item_completions

import (
	"errors"
	"fmt"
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
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}

	ids, err := c.svc.Completions(in.Query, in.Limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(ids))
}

func toDTO(ids []string) dto.ItemCompletionDTO {
	return dto.ItemCompletionDTO{Items: ids, Count: len(ids)}
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, err)
	default:
		lib.WriteError(w, http.StatusInternalServerError, fmt.Errorf("item_completions: %w", err))
	}
}
