package service

import (
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"server-cari-kerja/internal/model"
	"server-cari-kerja/internal/repository"
)

// ErrInvalidCredentials dipakai untuk email/password salah atau bukan admin (jangan bedakan di pesan publik).
var ErrInvalidCredentials = errors.New("email atau password salah")

type UserService interface {
	GetAllUsers() ([]model.User, error)
	LoginAdmin(email string, password string) (model.User, error)
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetAllUsers() ([]model.User, error) {
	return s.userRepo.FindAll()
}

func (s *userService) LoginAdmin(email string, password string) (model.User, error) {
	if email == "" || password == "" {
		return model.User{}, ErrInvalidCredentials
	}

	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, ErrInvalidCredentials
		}
		return model.User{}, err
	}

	// Bcrypt bukan enkripsi: tidak ada "decrypt". Memverifikasi == bandingkan hash di DB dengan password plain dari request.
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return model.User{}, ErrInvalidCredentials
	}
	if user.Role != "super_admin" {
		return model.User{}, ErrInvalidCredentials
	}

	user.Password = ""
	return user, nil
}
