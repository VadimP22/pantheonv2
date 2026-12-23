package dto

type TaskDTO struct {
	ID              int64   `json:"id"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	IconItemName    string  `json:"icon_item_name"`
	IsCheckbox      bool    `json:"is_checkbox"`
	Done            bool    `json:"done"`
	Deleted         bool    `json:"deleted"`
	ItemID          string  `json:"item_id"`
	ItemCount       int64   `json:"item_count"`
	TargetItemCount int64   `json:"target_item_count"`
	StockpileID     *int64  `json:"stockpile_id"`
	StockpileName   *string `json:"stockpile_name"`
	ProjectID       *int64  `json:"project_id"`
}

type TaskPageDTO struct {
	Items      []TaskDTO `json:"items"`
	Total      int64     `json:"total"`
	TotalAll   int64     `json:"total_all"`
	TotalMine  int64     `json:"total_mine"`
	Page       int       `json:"page"`
	PageSize   int       `json:"page_size"`
	TotalPages int       `json:"total_pages"`
}

type UpdateTaskInputDTO struct {
	Name            *string `json:"name"`
	Description     *string `json:"description"`
	IconItemName    *string `json:"icon_item_name"`
	IsCheckbox      *bool   `json:"is_checkbox"`
	Done            *bool   `json:"done"`
	ItemID          *string `json:"item_id"`
	ItemCount       *int64  `json:"item_count"`
	TargetItemCount *int64  `json:"target_item_count"`
	StockpileID     *int64  `json:"stockpile_id"`
	ProjectID       *int64  `json:"project_id"`
}

type CreateTaskInputDTO struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	IconItemName    string `json:"icon_item_name"`
	IsCheckbox      bool   `json:"is_checkbox"`
	ItemID          string `json:"item_id"`
	ItemCount       int64  `json:"item_count"`
	TargetItemCount int64  `json:"target_item_count"`
	StockpileID     *int64 `json:"stockpile_id"`
	ProjectID       *int64 `json:"project_id"`
}

type DepositTaskInputDTO struct {
	Count int64 `json:"count"`
}

type DeleteTaskInputDTO struct{}
