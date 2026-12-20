package dto

type GlobalSearchRequestDTO struct {
	Query      string   `json:"query"`
	Categories []string `json:"categories"`
}

type GlobalSearchResponseDTO struct {
	Sections []GlobalSearchSectionDTO `json:"sections"`
}

type GlobalSearchSectionDTO struct {
	ID      string                  `json:"id"`
	Title   string                  `json:"title"`
	Results []GlobalSearchResultDTO `json:"results"`
}

type GlobalSearchResultDTO struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Glyph       string `json:"glyph"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Badge       string `json:"badge,omitempty"`
	Meta        string `json:"meta,omitempty"`
}
