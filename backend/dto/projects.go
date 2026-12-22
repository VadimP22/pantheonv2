package dto

type ProjectDTO struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	IconID          string `json:"icon_id"`
	Priority        int    `json:"priority"`
	TaskCount       int64  `json:"task_count"`
	ProgressPercent int64  `json:"progress_percent"`
	UpdatedAt       string `json:"updated_at"`
	Version         string `json:"version,omitempty"`
}

type CreateProjectInputDTO struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IconID      string `json:"icon_id"`
	Priority    int    `json:"priority"`
}

type ProjectPageDTO struct {
	Items      []ProjectDTO `json:"items"`
	Total      int64        `json:"total"`
	Page       int          `json:"page"`
	PageSize   int          `json:"page_size"`
	TotalPages int          `json:"total_pages"`
}

type UpdateProjectInputDTO struct {
	Name            *string  `json:"name"`
	Description     *string  `json:"description"`
	IconID          *string  `json:"icon_id"`
	Priority        *int     `json:"priority"`
	TaskIDs         *[]int64 `json:"task_ids"`
	ExpectedVersion *string  `json:"expected_version"`
}

type ReplaceProjectTasksInputDTO struct {
	TaskIDs         *[]int64 `json:"task_ids"`
	ExpectedVersion *string  `json:"expected_version"`
}
