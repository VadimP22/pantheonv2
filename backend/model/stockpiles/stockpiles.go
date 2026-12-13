package stockpiles

import "time"

type Stockpile struct {
	ID            int64
	Name          string
	Dimension     string
	IconName      string
	X             float64
	Y             float64
	Z             float64
	UpdatedAt     time.Time
	ItemCount     int64
	ItemTypeCount int64
}

type UpdateStockpileInput struct {
	Name      *string
	Dimension *string
	IconName  *string
	X         *float64
	Y         *float64
	Z         *float64
}
