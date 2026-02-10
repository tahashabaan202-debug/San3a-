package usecase

import "san3a/internal/domain"

// Example usecase interface
type UserUsecase interface {
	GetUser(id int) (*domain.User, error)
}
