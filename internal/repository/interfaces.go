package repository

import (
	"context"

	"GoLedger/internal/models"
)

// UserRepository defines the interface for user database operations
type UserRepository interface {
	// Create operations
	Create(ctx context.Context, user *models.User) error
	CreateBulk(ctx context.Context, users []*models.User) error

	// Read operations
	FindByID(ctx context.Context, id int64) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindAll(ctx context.Context, limit, offset int) ([]*models.User, error)
	FindWithOrders(ctx context.Context, userID int64) (*models.User, error)
	Count(ctx context.Context) (int, error)

	// Update operations
	Update(ctx context.Context, user *models.User) error
	UpdatePartial(ctx context.Context, userID int64, updates map[string]interface{}) error

	// Delete operations
	Delete(ctx context.Context, id int64) error
	SoftDelete(ctx context.Context, id int64) error

	// Transaction operations
	CreateWithOrder(ctx context.Context, user *models.User, order *models.Order) error
}

// OrderRepository defines the interface for order database operations
type OrderRepository interface {
	// Create operations
	Create(ctx context.Context, order *models.Order) error
	CreateBulk(ctx context.Context, orders []*models.Order) error

	// Read operations
	FindByID(ctx context.Context, id int64) (*models.Order, error)
	FindByOrderNumber(ctx context.Context, orderNumber string) (*models.Order, error)
	FindByUserID(ctx context.Context, userID int64, limit, offset int) ([]*models.Order, error)
	CountByUserID(ctx context.Context, userID int64) (int, error)

	// Update operations
	Update(ctx context.Context, order *models.Order) error
	UpdateStatus(ctx context.Context, id int64, status string) error

	// Delete operations
	Delete(ctx context.Context, id int64) error
}