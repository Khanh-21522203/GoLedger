package service

import (
	"GoLedger/internal/models"
)

// UserService defines business logic operations for users
type UserService interface {
	Create(user *models.User) error
	GetByID(id int64) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	GetAll(limit, offset int) ([]*models.User, error)
	GetWithOrders(userID int64) (*models.User, error)
	Update(user *models.User) error
	Delete(id int64) error
}

// OrderService defines business logic operations for orders
type OrderService interface {
	Create(order *models.Order) error
	GetByID(id int64) (*models.Order, error)
	GetByUserID(userID int64, limit, offset int) ([]*models.Order, error)
	Update(order *models.Order) error
	UpdateStatus(id int64, status string) error
	Delete(id int64) error
}