package stockpile_resources

const MaxResourceCount int64 = 1_000_000_000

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
