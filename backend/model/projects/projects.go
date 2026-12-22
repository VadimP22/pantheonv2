package projects

import "time"

type Project struct {
	ID              int64
	Name            string
	Description     string
	IconID          string
	Priority        int
	UpdatedAt       time.Time
	TaskCount       int64
	ProgressPercent int64
}

type CreateProjectInput struct {
	Name        string
	Description string
	IconID      string
	Priority    int
	ID          int64
	UpdatedAt   time.Time
}

type UpdateProjectInput struct {
	Name        *string
	Description *string
	IconID      *string
	Priority    *int
}
