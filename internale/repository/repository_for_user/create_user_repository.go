package repository_for_user

import (
	domain "github.com/L1irik259/Finance-Project/domain"
)

type CreateUserRepository interface {
	CreateUser(user *domain.User) error
}
