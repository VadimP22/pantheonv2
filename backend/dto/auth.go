package dto

type UserDTO struct {
	ID       int64  `json:"id"`
	Nickname string `json:"nickname"`
}

type LoginInputDTO struct {
	Nickname string `json:"nickname"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}
