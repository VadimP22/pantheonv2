package dto

type ItemCompletionInputDTO struct {
	Query string `json:"query"`
	Limit int    `json:"limit"`
}

type ItemCompletionDTO struct {
	Items []string `json:"items"`
	Count int      `json:"count"`
}
