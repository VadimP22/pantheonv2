// Package item_completions реализует HTTP-контроллер автодополнения имён
// предметов. Контроллер — единственное место, где результат сервиса
// преобразуется в DTO; тело запроса разбирается здесь же.
package item_completions

import (
	"errors"
	"fmt"
	"net/http"

	"backend/dto"
	"backend/lib"
	svc "backend/services/item_completions"
)

// Паттерн маршрута контроллера со служебным префиксом /api.
const itemCompletionsPattern = "POST /api/itemcompletions"

// ItemCompletionsController обрабатывает HTTP-запросы автодополнения имён предметов.
type ItemCompletionsController struct {
	svc *svc.ItemCompletionsService
}

// New возвращает новый ItemCompletionsController поверх предоставленного сервиса автодополнения.
func New(s *svc.ItemCompletionsService) *ItemCompletionsController {
	return &ItemCompletionsController{svc: s}
}

// Register регистрирует маршрут контроллера на переданном mux.
func (c *ItemCompletionsController) Register(mux *http.ServeMux) {
	mux.HandleFunc(itemCompletionsPattern, c.handleCompletions)
}

// handleCompletions обрабатывает POST /api/itemcompletions — автодополнение
// имён предметов: тело {query,limit} → {items: канонические item_id в порядке
// ранжирования, count: len(items)}; пустой результат — 200 с пустым списком.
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

// toDTO конвертирует список item_id в ответный DTO; count == len(items).
func toDTO(ids []string) dto.ItemCompletionDTO {
	return dto.ItemCompletionDTO{Items: ids, Count: len(ids)}
}

// writeServiceError сопоставляет ошибки сервиса с HTTP-статусами.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, err)
	default:
		lib.WriteError(w, http.StatusInternalServerError, fmt.Errorf("item_completions: %w", err))
	}
}
