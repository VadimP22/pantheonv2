package dto

// UserCountDTO — количество пользователей (счётчик для страницы обзора).
type UserCountDTO struct {
	Count int64 `json:"count"`
}
