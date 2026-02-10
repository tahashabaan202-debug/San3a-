package repository

import "san3a/internal/domain"

// Example repository interface
type UserRepository interface {
	FindByID(id int) (*domain.User, error)
}
