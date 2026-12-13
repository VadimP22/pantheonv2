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
		lib.WriteError(w, http.StatusBadRequest, err)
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

func (c *MarkdownFilesController) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}
	var in dto.UpdateMarkdownFileInputDTO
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

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svc.ErrNotFound):
		lib.WriteError(w, http.StatusNotFound, err)
	case errors.Is(err, svc.ErrInvalidInput):
		lib.WriteError(w, http.StatusBadRequest, err)
	default:
		lib.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
	}
}

func toDTO(m model.MarkdownFile) dto.MarkdownFileDTO {
	return dto.MarkdownFileDTO{ID: m.ID, Content: m.Content}
}

func toCreateModel(in dto.CreateMarkdownFileInputDTO) model.CreateMarkdownFileInput {
	return model.CreateMarkdownFileInput{Content: in.Content}
}

func toUpdateModel(in dto.UpdateMarkdownFileInputDTO) model.UpdateMarkdownFileInput {
	return model.UpdateMarkdownFileInput{Content: in.Content}
}
