package dto

type StockpileResourceDTO struct {
	ID          int64  `json:"id"`
	StockpileID int64  `json:"stockpile_id"`
	ItemID      string `json:"item_id"`
	ItemCount   int64  `json:"item_count"`
}

type ChangeStockpileResourceInputDTO struct {
	ItemID string `json:"item_id"`
	Count  int64  `json:"count"`
}
