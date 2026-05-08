package service

import (
	"server-cari-kerja/internal/model"
	"server-cari-kerja/internal/repository"
)

type UserService interface {
	GetAllUsers() []model.User
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetAllUsers() []model.User {
	return s.userRepo.FindAll()
}
