// Package announcements реализует HTTP-контроллер для объявлений.
package announcements

import (
	"errors"
	"net/http"

	"backend/dto"
	"backend/lib"
	model "backend/model/announcements"
	svc "backend/services/announcements"
)

// Паттерны маршрутов контроллера со служебным префиксом /api.
const (
	announcementsListPattern   = "GET /api/announcements"
	announcementsCreatePattern = "POST /api/announcements"
	announcementsGetPattern    = "GET /api/announcements/{id}"
	announcementsUpdatePattern = "PUT /api/announcements/{id}"
	announcementsDeletePattern = "DELETE /api/announcements/{id}"
)

// AnnouncementsController обрабатывает HTTP-запросы к ресурсу announcements.
type AnnouncementsController struct {
	svc *svc.AnnouncementService
}

// New возвращает новый AnnouncementsController поверх предоставленного сервиса.
func New(s *svc.AnnouncementService) *AnnouncementsController {
	return &AnnouncementsController{svc: s}
}

// Register регистрирует маршруты контроллера на переданном mux.
func (c *AnnouncementsController) Register(mux *http.ServeMux) {
	mux.HandleFunc(announcementsListPattern, c.handleList)
	mux.HandleFunc(announcementsCreatePattern, c.handleCreate)
	mux.HandleFunc(announcementsGetPattern, c.handleGetByID)
	mux.HandleFunc(announcementsUpdatePattern, c.handleUpdate)
	mux.HandleFunc(announcementsDeletePattern, c.handleDelete)
}

// handleList обрабатывает GET /api/announcements — плоский список без пагинации.
func (c *AnnouncementsController) handleList(w http.ResponseWriter, r *http.Request) {
	items, err := c.svc.List()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTOList(items))
}

// handleGetByID обрабатывает GET /api/announcements/{id}.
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

// handleCreate обрабатывает POST /api/announcements — создание объявления.
func (c *AnnouncementsController) handleCreate(w http.ResponseWriter, r *http.Request) {
	var in dto.CreateAnnouncementInputDTO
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

// handleUpdate обрабатывает PUT /api/announcements/{id} — частичное обновление.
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

// handleDelete обрабатывает DELETE /api/announcements/{id} — жёсткое удаление.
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

// writeServiceError сопоставляет ошибки сервиса с HTTP-статусами.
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

// toDTO конвертирует модель в ответный DTO.
func toDTO(m model.Announcement) dto.AnnouncementDTO {
	return dto.AnnouncementDTO{
		ID:             m.ID,
		MarkdownFileID: m.MarkdownFileID,
		Title:          m.Title,
		Description:    m.Description,
	}
}

// toDTOList конвертирует список моделей в список ответных DTO.
func toDTOList(items []model.Announcement) []dto.AnnouncementDTO {
	out := make([]dto.AnnouncementDTO, len(items))
	for i, m := range items {
		out[i] = toDTO(m)
	}
	return out
}

// toCreateModel конвертирует DTO создания в модель создания.
func toCreateModel(in dto.CreateAnnouncementInputDTO) model.CreateAnnouncementInput {
	return model.CreateAnnouncementInput{
		Title:          in.Title,
		Description:    in.Description,
		MarkdownFileID: in.MarkdownFileID,
	}
}

// toUpdateModel конвертирует DTO обновления в модель обновления.
func toUpdateModel(in dto.UpdateAnnouncementInputDTO) model.UpdateAnnouncementInput {
	return model.UpdateAnnouncementInput{
		Title:          in.Title,
		Description:    in.Description,
		MarkdownFileID: in.MarkdownFileID,
	}
}
