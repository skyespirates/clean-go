package pgsql

import (
	"clean-go/internal/entity"
	"clean-go/internal/repository"

	"github.com/jmoiron/sqlx"
)

type userRepo struct {
	db *sqlx.DB
}

func NewUserRepoPG(db *sqlx.DB) repository.UserRepository {
	return &userRepo{
		db: db,
	}
}

func (ur *userRepo) All() ([]*entity.User, error) {
	query := `SELECT * FROM users`

	var users []*entity.User
	err := ur.db.Select(&users, query)
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (ur *userRepo) GetById(id string) (*entity.User, error) {
	query := `SELECT * FROM users WHERE id = $1`

	var user *entity.User
	err := ur.db.Get(&user, query, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (ur *userRepo) GetByEmail(email string) (*entity.User, error) {
	query := `SELECT * FROM users  WHERE email = $1`
	var user entity.User
	err := ur.db.Get(&user, query, email)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (ur *userRepo) Create(user *entity.User) error {
	query := `INSERT INTO users (username, email, password, created_at, updated_at) VALUES ($1, $2, $3, NOW(), NOW())`
	_, err := ur.db.Exec(query, user.Username, user.Email, user.Password)
	return err
}
