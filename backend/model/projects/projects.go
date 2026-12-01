package projects

import "time"

// Project — складская сущность «проект».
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

// CreateProjectInput — входные данные для создания проекта.
// ID и UpdatedAt заполняет репозиторий.
type CreateProjectInput struct {
	Name        string
	Description string
	IconID      string
	Priority    int
	ID          int64
	UpdatedAt   time.Time
}
