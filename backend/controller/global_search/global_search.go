package global_search

import (
	"errors"
	"net/http"
	"strconv"

	"backend/dto"
	"backend/lib"
	model "backend/model/global_search"
	svcglobalsearch "backend/services/global_search"
)

const (
	globalSearchPattern = "POST /api/globalsearch"

	globalSearchInvalidMessage = "некорректный запрос поиска"
	internalErrorMessage       = "internal error"
)

type GlobalSearchController struct {
	svc *svcglobalsearch.GlobalSearchService
}

func New(s *svcglobalsearch.GlobalSearchService) *GlobalSearchController {
	return &GlobalSearchController{svc: s}
}

func (c *GlobalSearchController) Register(mux *http.ServeMux) {
	mux.HandleFunc(globalSearchPattern, c.handleSearch)
}

func (c *GlobalSearchController) handleSearch(w http.ResponseWriter, r *http.Request) {
	var in dto.GlobalSearchRequestDTO
	if err := lib.DecodeJSON(r, &in); err != nil {
		lib.WriteError(w, http.StatusBadRequest, errors.New(globalSearchInvalidMessage))
		return
	}
	res, err := c.svc.Search(in.Query, in.Categories)
	if err != nil {
		c.writeServiceError(w, err)
		return
	}
	lib.WriteJSON(w, http.StatusOK, toDTO(res))
}

func (c *GlobalSearchController) writeServiceError(w http.ResponseWriter, err error) {
	if errors.Is(err, svcglobalsearch.ErrInvalidInput) {
		lib.WriteError(w, http.StatusBadRequest, errors.New(globalSearchInvalidMessage))
		return
	}
	lib.WriteError(w, http.StatusInternalServerError, errors.New(internalErrorMessage))
}

func toDTO(res model.SearchResponse) dto.GlobalSearchResponseDTO {
	sections := make([]dto.GlobalSearchSectionDTO, 0, len(res.Sections))
	for _, section := range res.Sections {
		results := make([]dto.GlobalSearchResultDTO, 0, len(section.Results))
		for _, result := range section.Results {
			results = append(results, dto.GlobalSearchResultDTO{
				ID:          strconv.FormatInt(result.ID, 10),
				Kind:        result.Kind,
				Glyph:       result.Glyph,
				Title:       result.Title,
				Description: result.Description,
				Badge:       result.Badge,
				Meta:        result.Meta,
			})
		}
		sections = append(sections, dto.GlobalSearchSectionDTO{
			ID:      section.ID,
			Title:   section.Title,
			Results: results,
		})
	}
	return dto.GlobalSearchResponseDTO{Sections: sections}
}
