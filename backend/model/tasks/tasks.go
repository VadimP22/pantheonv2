package tasks

const MaxItemCount int64 = 1_000_000_000

type CreateTaskInput struct {
	Name            string
	Description     string
	IconItemName    string
	IsCheckbox      bool
	ItemID          string
	ItemCount       int64
	TargetItemCount int64
	StockpileID     *int64
	ProjectID       *int64
}

type UpdateTaskInput struct {
	Name            *string
	Description     *string
	IconItemName    *string
	IsCheckbox      *bool
	Done            *bool
	ItemID          *string
	ItemCount       *int64
	TargetItemCount *int64
	StockpileID     *int64
	ProjectID       *int64
}

type Task struct {
	ID              int64
	Name            string
	Description     string
	IconItemName    string
	IsCheckbox      bool
	Done            bool
	ItemID          string
	ItemCount       int64
	TargetItemCount int64
	StockpileID     *int64
	StockpileName   string
	Deleted         bool
	ProjectID       *int64
}

type TaskPage struct {
	Items     []Task
	Total     int64
	TotalAll  int64
	TotalMine int64
}
