package announcements

import (
	"errors"
	"fmt"
	"net/http"

	"backend/dto"
	"backend/lib"
	model "backend/model/announcements"
	svc "backend/services/announcements"
)

const (
	announcementsListPattern   = "GET /api/announcements"
	announcementsCreatePattern = "POST /api/announcements"
	announcementsGetPattern    = "GET /api/announcements/{id}"
	announcementsUpdatePattern = "PUT /api/announcements/{id}"
	announcementsDeletePattern = "DELETE /api/announcements/{id}"
)

type AnnouncementsController struct {
	svc *svc.AnnouncementService
}

func New(s *svc.AnnouncementService) *AnnouncementsController {
	return &AnnouncementsController{svc: s}
}

func (c *AnnouncementsController) Register(mux *http.ServeMux) {
	mux.HandleFunc(announcementsListPattern, c.handleList)
	mux.HandleFunc(announcementsCreatePattern, c.handleCreate)
	mux.HandleFunc(announcementsGetPattern, c.handleGetByID)
	mux.HandleFunc(announcementsUpdatePattern, c.handleUpdate)
	mux.HandleFunc(announcementsDeletePattern, c.handleDelete)
}

func (c *AnnouncementsController) handleList(w http.ResponseWriter, r *http.Request) {
	items, err := c.svc.ListWithContent()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTOListWithContent(items))
}

func (c *AnnouncementsController) handleGetByID(w http.ResponseWriter, r *http.Request) {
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

func (c *AnnouncementsController) handleCreate(w http.ResponseWriter, r *http.Request) {
	var in dto.CreateAnnouncementInputDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}
	var (
		m   model.Announcement
		err error
	)
	switch {
	case in.Content != nil && in.MarkdownFileID != nil:
		writeServiceError(w, fmt.Errorf("%w: specify either content or markdown_file_id", svc.ErrInvalidInput))
		return
	case in.Content != nil:
		m, err = c.svc.CreateWithMarkdownContent(in.Title, in.Description, *in.Content)
	case in.MarkdownFileID != nil:
		m, err = c.svc.Create(toCreateModel(in))
	default:
		writeServiceError(w, fmt.Errorf("%w: content or markdown_file_id is required", svc.ErrInvalidInput))
		return
	}
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusCreated, toDTO(m))
}

func (c *AnnouncementsController) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := lib.ParseID(r, "id")
	if err != nil {
		lib.WriteError(w, http.StatusBadRequest, err)
		return
	}
	var in dto.UpdateAnnouncementInputDTO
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

func (c *AnnouncementsController) handleDelete(w http.ResponseWriter, r *http.Request) {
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

func toDTO(m model.Announcement) dto.AnnouncementDTO {
	return dto.AnnouncementDTO{
		ID:             m.ID,
		MarkdownFileID: m.MarkdownFileID,
		Title:          m.Title,
		Description:    m.Description,
	}
}

func toDTOListWithContent(items []svc.AnnouncementWithContent) []dto.AnnouncementDTO {
	out := make([]dto.AnnouncementDTO, len(items))
	for i, item := range items {
		d := toDTO(item.Announcement)
		d.Content = item.Content
		out[i] = d
	}
	return out
}

func toCreateModel(in dto.CreateAnnouncementInputDTO) model.CreateAnnouncementInput {
	var markdownFileID int64
	if in.MarkdownFileID != nil {
		markdownFileID = *in.MarkdownFileID
	}
	return model.CreateAnnouncementInput{
		Title:          in.Title,
		Description:    in.Description,
		MarkdownFileID: markdownFileID,
	}
}

func toUpdateModel(in dto.UpdateAnnouncementInputDTO) model.UpdateAnnouncementInput {
	return model.UpdateAnnouncementInput{
		Title:          in.Title,
		Description:    in.Description,
		MarkdownFileID: in.MarkdownFileID,
	}
}
