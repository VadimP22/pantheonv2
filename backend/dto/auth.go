package dto

// UserDTO — пользователь в ответах API.
type UserDTO struct {
	ID       int64  `json:"id"`
	Nickname string `json:"nickname"`
}

// LoginInputDTO — тело запроса POST /api/auth/login.
// remember опционален; отсутствие означает false.
type LoginInputDTO struct {
	Nickname string `json:"nickname"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}
