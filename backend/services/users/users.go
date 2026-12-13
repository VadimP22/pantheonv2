package users

import (
	repo "backend/repository/auth"
)

type UsersService struct {
	repo *repo.AuthRepository
}

func New(r *repo.AuthRepository) *UsersService {
	return &UsersService{repo: r}
}

func (s *UsersService) Count() (int64, error) {
	return s.repo.CountUsers()
}
