package user

import (
	"github.com/rajanrajac11/go-backend/model"
	"github.com/rajanrajac11/go-backend/repository"
)

type Service struct {
	repo *repository.UserRepository
}

func NewService(repo *repository.UserRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateUser(name, email string) error {
	user := &model.User{
		Name:  name,
		Email: email,
	}

	return s.repo.Create(user)
}
