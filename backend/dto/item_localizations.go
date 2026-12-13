package dto

type ItemLocalizationDTO struct {
	ID       int64  `json:"id"`
	Lang     string `json:"lang"`
	ItemID   string `json:"item_id"`
	ItemName string `json:"item_name"`
}
