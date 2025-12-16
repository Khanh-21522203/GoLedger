package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/uptrace/bun"
	"GoLedger/internal/models"
)

// orderRepository implements OrderRepository interface
type orderRepository struct {
	db *bun.DB
}

// NewOrderRepository creates a new instance of OrderRepository
func NewOrderRepository(db *bun.DB) OrderRepository {
	return &orderRepository{db: db}
}

// Create inserts a new order into the database
func (r *orderRepository) Create(ctx context.Context, order *models.Order) error {
	_, err := r.db.NewInsert().
		Model(order).
		Exec(ctx)

	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}
	return nil
}

// CreateBulk inserts multiple orders in a single query
func (r *orderRepository) CreateBulk(ctx context.Context, orders []*models.Order) error {
	_, err := r.db.NewInsert().
		Model(&orders).
		Exec(ctx)

	if err != nil {
		return fmt.Errorf("failed to create bulk orders: %w", err)
	}
	return nil
}

// FindByID retrieves an order by their primary key
func (r *orderRepository) FindByID(ctx context.Context, id int64) (*models.Order, error) {
	order := new(models.Order)

	// Also load the related user information
	err := r.db.NewSelect().
		Model(order).
		Relation("User").
		Where("id = ?", id).
		Scan(ctx)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("order with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to find order by id: %w", err)
	}
	return order, nil
}

// FindByOrderNumber retrieves an order by its unique order number
func (r *orderRepository) FindByOrderNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	order := new(models.Order)

	err := r.db.NewSelect().
		Model(order).
		Relation("User").
		Where("order_number = ?", orderNumber).
		Scan(ctx)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("order with number %s not found", orderNumber)
		}
		return nil, fmt.Errorf("failed to find order by number: %w", err)
	}
	return order, nil
}

// FindByUserID retrieves all orders for a specific user with pagination
func (r *orderRepository) FindByUserID(ctx context.Context, userID int64, limit, offset int) ([]*models.Order, error) {
	var orders []*models.Order

	err := r.db.NewSelect().
		Model(&orders).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(ctx)

	if err != nil {
		return nil, fmt.Errorf("failed to find orders by user id: %w", err)
	}
	return orders, nil
}

// CountByUserID returns the total number of orders for a specific user
func (r *orderRepository) CountByUserID(ctx context.Context, userID int64) (int, error) {
	count, err := r.db.NewSelect().
		Model((*models.Order)(nil)).
		Where("user_id = ?", userID).
		Count(ctx)

	if err != nil {
		return 0, fmt.Errorf("failed to count orders for user: %w", err)
	}
	return count, nil
}

// Update modifies an existing order
func (r *orderRepository) Update(ctx context.Context, order *models.Order) error {
	_, err := r.db.NewUpdate().
		Model(order).
		OmitZero().
		WherePK().
		Exec(ctx)

	if err != nil {
		return fmt.Errorf("failed to update order: %w", err)
	}
	return nil
}

// UpdateStatus updates only the status field of an order
// This is more efficient than updating the entire order
func (r *orderRepository) UpdateStatus(ctx context.Context, id int64, status string) error {
	_, err := r.db.NewUpdate().
		Model((*models.Order)(nil)).
		Set("status = ?", status).
		Set("updated_at = NOW()").
		Where("id = ?", id).
		Exec(ctx)

	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}
	return nil
}

// Delete removes an order permanently from the database
func (r *orderRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.NewDelete().
		Model((*models.Order)(nil)).
		Where("id = ?", id).
		Exec(ctx)

	if err != nil {
		return fmt.Errorf("failed to delete order: %w", err)
	}
	return nil
}