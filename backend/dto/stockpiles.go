package dto

type StockpileDTO struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Dimension     string  `json:"dimension"`
	IconName      string  `json:"icon_name"`
	X             float64 `json:"x"`
	Y             float64 `json:"y"`
	Z             float64 `json:"z"`
	UpdatedAt     string  `json:"updated_at"`
	ItemCount     int64   `json:"item_count"`
	ItemTypeCount int64   `json:"item_type_count"`
}

type CreateStockpileInputDTO struct {
	Name      string  `json:"name"`
	Dimension string  `json:"dimension"`
	IconName  string  `json:"icon_name"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Z         float64 `json:"z"`
}

type UpdateStockpileInputDTO struct {
	Name      *string  `json:"name"`
	Dimension *string  `json:"dimension"`
	IconName  *string  `json:"icon_name"`
	X         *float64 `json:"x"`
	Y         *float64 `json:"y"`
	Z         *float64 `json:"z"`
}

type ListQueryDTO struct {
	Page     int
	PageSize int
}

type StockpilePageDTO struct {
	Items      []StockpileDTO `json:"items"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}
