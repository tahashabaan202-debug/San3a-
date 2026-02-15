package usecase

import (
	"san3a/internal/repository"
	"san3a/internal/domain")

// Example usecase interface
// type UserUsecase interface {
// 	GetUser(id int) (*domain.User, error)
// }

type UserUsecase struct {
	// Add repositories or other dependencies here
	userRepo repository.IUserRepository
}

func NewUserUsecase(userRepo repository.IUserRepository) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
	}
}

// Example usecase method
func (u *UserUsecase) GetUser(id int) (*domain.User, error) {
	return u.userRepo.FindByID(id)
}

func (u *UserUsecase) CreateUser(user *domain.User) error {
	return u.userRepo.CREATE(user)
}
