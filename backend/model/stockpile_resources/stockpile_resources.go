package stockpile_resources

type StockpileResource struct {
	ID          int64
	StockpileID int64
	ItemID      string
	ItemCount   int64
}

type UpdateStockpileResourceInput struct {
	StockpileID *int64
	ItemID      *string
	ItemCount   *int64
}
