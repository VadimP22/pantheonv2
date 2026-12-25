package markdown_files

import (
	"errors"
	"net/http"

	"backend/dto"
	"backend/lib"
	model "backend/model/markdown_files"
	svc "backend/services/markdown_files"
)

const (
	markdownFilesCreatePattern = "POST /api/markdownfiles"
	markdownFilesGetPattern    = "GET /api/markdownfiles/{id}"
	markdownFilesUpdatePattern = "PUT /api/markdownfiles/{id}"

	msgInternalError    = "internal error"
	msgInvalidID        = "некорректный идентификатор"
	msgInvalidRequest   = "некорректный запрос"
	msgInvalidData      = "некорректные данные"
	msgConflict         = "конфликт изменений, повторите попытку"
	msgMarkdownNotFound = "markdown-файл не найден"
	msgContentRequired  = "поле content обязательно"
)

type MarkdownFilesController struct {
	svc *svc.MarkdownFileService
}

func New(s *svc.MarkdownFileService) *MarkdownFilesController {
	return &MarkdownFilesController{svc: s}
}

func (c *MarkdownFilesController) Register(mux *http.ServeMux) {
	mux.HandleFunc(markdownFilesCreatePattern, c.handleCreate)
	mux.HandleFunc(markdownFilesGetPattern, c.handleGetByID)
	mux.HandleFunc(markdownFilesUpdatePattern, c.handleUpdate)
}

func (c *MarkdownFilesController) handleCreate(w http.ResponseWriter, r *http.Request) {
	var in dto.CreateMarkdownFileInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		writeErrorMessage(w, http.StatusBadRequest, msgInvalidRequest)
		return
	}
	if in.Content == nil {
		writeErrorMessage(w, http.StatusBadRequest, msgContentRequired)
		return
	}
	m, err := c.svc.Create(toCreateModel(in))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusCreated, toDTO(m))
}

func (c *MarkdownFilesController) handleGetByID(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		writeErrorMessage(w, http.StatusBadRequest, msgInvalidID)
		return
	}
	m, err := c.svc.GetByID(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(m))
}

func (c *MarkdownFilesController) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		writeErrorMessage(w, http.StatusBadRequest, msgInvalidID)
		return
	}
	var in dto.UpdateMarkdownFileInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		writeErrorMessage(w, http.StatusBadRequest, msgInvalidRequest)
		return
	}
	if in.Content == nil {
		writeErrorMessage(w, http.StatusBadRequest, msgContentRequired)
		return
	}
	m, err := c.svc.Update(id, toUpdateModel(in))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(m))
}

func writeErrorMessage(w http.ResponseWriter, status int, message string) {
	lib.WriteError(w, status, errors.New(message))
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svc.ErrNotFound):
		writeErrorMessage(w, http.StatusNotFound, msgMarkdownNotFound)
	case errors.Is(err, svc.ErrInvalidInput):
		writeErrorMessage(w, http.StatusBadRequest, msgInvalidData)
	case errors.Is(err, svc.ErrConflict):
		writeErrorMessage(w, http.StatusConflict, msgConflict)
	default:
		writeErrorMessage(w, http.StatusInternalServerError, msgInternalError)
	}
}

func toDTO(m model.MarkdownFile) dto.MarkdownFileDTO {
	return dto.MarkdownFileDTO{ID: m.ID, Content: m.Content}
}

func toCreateModel(in dto.CreateMarkdownFileInputDTO) model.CreateMarkdownFileInput {
	return model.CreateMarkdownFileInput{Content: *in.Content}
}

func toUpdateModel(in dto.UpdateMarkdownFileInputDTO) model.UpdateMarkdownFileInput {
	return model.UpdateMarkdownFileInput{Content: *in.Content}
}
