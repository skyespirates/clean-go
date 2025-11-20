package repository

import "clean-go/internal/entity"

type UserRepository interface {
	All() ([]*entity.User, error)
	GetById(id string) (*entity.User, error)
	GetByEmail(email string) (*entity.User, error)
	Create(*entity.User) error
}
