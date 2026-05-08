package repository

import "server-cari-kerja/internal/model"

type UserRepository interface {
	FindAll() []model.User
}

type InMemoryUserRepository struct{}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{}
}

func (r *InMemoryUserRepository) FindAll() []model.User {
	return []model.User{
		{ID: "1", Name: "Budi", Email: "budi@example.com"},
		{ID: "2", Name: "Siti", Email: "siti@example.com"},
	}
}
