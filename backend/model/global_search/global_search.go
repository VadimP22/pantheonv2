package global_search

type SearchResponse struct {
	Sections []SearchSection
}

type SearchSection struct {
	ID      string
	Title   string
	Results []SearchResult
}

type SearchResult struct {
	ID          int64
	Kind        string
	Glyph       string
	Title       string
	Description string
	Badge       string
	Meta        string
}
