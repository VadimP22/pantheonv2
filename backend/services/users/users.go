// Package users реализует сервис пользователей.
package users

import (
	repo "backend/repository/auth"
)

// UsersService — сервис пользователей.
// Переиспользует репозиторий аутентификации (таблица users),
// не создавая отдельного пользовательского репозитория.
type UsersService struct {
	repo *repo.AuthRepository
}

// New создаёт сервис пользователей.
func New(r *repo.AuthRepository) *UsersService {
	return &UsersService{repo: r}
}

// Count возвращает общее число пользователей.
func (s *UsersService) Count() (int64, error) {
	return s.repo.CountUsers()
}
