package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/uptrace/bun"
	"GoLedger/internal/models"
)

// userRepository implements UserRepository interface
type userRepository struct {
	db *bun.DB
}

// NewUserRepository creates a new instance of UserRepository
func NewUserRepository(db *bun.DB) UserRepository {
	return &userRepository{db: db}
}

// Create inserts a new user into the database
// Using NewInsert().Model() to create an INSERT query for the User model
func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	// NewInsert creates a new INSERT query builder
	// Model(user) specifies which struct to use for the query
	// Exec executes the query and returns any errors
	_, err := r.db.NewInsert().
		Model(user).
		Exec(ctx)

	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

// CreateBulk inserts multiple users in a single query (batch insert)
// More efficient than inserting one by one
func (r *userRepository) CreateBulk(ctx context.Context, users []*models.User) error {
	// Bun will automatically generate a multi-row INSERT statement
	_, err := r.db.NewInsert().
		Model(&users).
		Exec(ctx)

	if err != nil {
		return fmt.Errorf("failed to create bulk users: %w", err)
	}
	return nil
}

// FindByID retrieves a user by their primary key
func (r *userRepository) FindByID(ctx context.Context, id int64) (*models.User, error) {
	user := new(models.User)

	// NewSelect creates a SELECT query
	// Model(user) tells Bun which struct to scan the result into
	// Where() adds the WHERE clause for filtering
	err := r.db.NewSelect().
		Model(user).
		Where("id = ?", id).
		Scan(ctx)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to find user by id: %w", err)
	}
	return user, nil
}

// FindByEmail retrieves a user by their email address
func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	user := new(models.User)

	err := r.db.NewSelect().
		Model(user).
		Where("email = ?", email).
		Scan(ctx)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user with email %s not found", email)
		}
		return nil, fmt.Errorf("failed to find user by email: %w", err)
	}
	return user, nil
}

// FindAll retrieves a paginated list of users
func (r *userRepository) FindAll(ctx context.Context, limit, offset int) ([]*models.User, error) {
	var users []*models.User

	// Order() adds an ORDER BY clause to sort results
	// Limit() restricts the number of rows returned
	// Offset() skips the specified number of rows (for pagination)
	err := r.db.NewSelect().
		Model(&users).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(ctx)

	if err != nil {
		return nil, fmt.Errorf("failed to find all users: %w", err)
	}
	return users, nil
}

// FindWithOrders retrieves a user and eagerly loads their orders
// Uses Relation() to perform a JOIN and load related data in a single query
func (r *userRepository) FindWithOrders(ctx context.Context, userID int64) (*models.User, error) {
	user := new(models.User)

	// Relation("Orders") tells Bun to load the related Order models
	// This generates a LEFT JOIN and automatically populates the Orders field
	err := r.db.NewSelect().
		Model(user).
		Relation("Orders", func(q *bun.SelectQuery) *bun.SelectQuery {
			// Customize the related query: sort orders by creation date
			return q.Order("created_at DESC")
		}).
		Where("user.id = ?", userID).
		Scan(ctx)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user with id %d not found", userID)
		}
		return nil, fmt.Errorf("failed to find user with orders: %w", err)
	}
	return user, nil
}

// Count returns the total number of users in the database
func (r *userRepository) Count(ctx context.Context) (int, error) {
	count, err := r.db.NewSelect().
		Model((*models.User)(nil)).
		Count(ctx)

	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}
	return count, nil
}

// Update modifies an existing user
func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	// NewUpdate creates an UPDATE query
	// OmitZero() prevents zero-value fields from being updated
	_, err := r.db.NewUpdate().
		Model(user).
		OmitZero().
		WherePK().
		Exec(ctx)

	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

// UpdatePartial updates only specific fields of a user
// Useful when you only want to update certain columns
func (r *userRepository) UpdatePartial(ctx context.Context, userID int64, updates map[string]interface{}) error {
	// Set() allows you to specify which columns to update
	// Using individual Set() calls for flexible partial updates
	query := r.db.NewUpdate().
		Model((*models.User)(nil)).
		Set("updated_at = NOW()").
		Where("id = ?", userID)

	for column, value := range updates {
		query = query.Set(column + " = ?", value)
	}

	_, err := query.Exec(ctx)

	if err != nil {
		return fmt.Errorf("failed to partially update user: %w", err)
	}
	return nil
}

// Delete removes a user permanently from the database
func (r *userRepository) Delete(ctx context.Context, id int64) error {
	// NewDelete creates a DELETE query
	// WherePK() uses the primary key to identify the record
	_, err := r.db.NewDelete().
		Model((*models.User)(nil)).
		Where("id = ?", id).
		Exec(ctx)

	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

// SoftDelete marks a user as inactive without deleting the record
func (r *userRepository) SoftDelete(ctx context.Context, id int64) error {
	// Update only the is_active field instead of deleting
	_, err := r.db.NewUpdate().
		Model((*models.User)(nil)).
		Set("is_active = ?", false).
		Set("updated_at = NOW()").
		Where("id = ?", id).
		Exec(ctx)

	if err != nil {
		return fmt.Errorf("failed to soft delete user: %w", err)
	}
	return nil
}

// CreateWithOrder demonstrates how to handle transactions
// Creates both a user and their first order in a single transaction
func (r *userRepository) CreateWithOrder(ctx context.Context, user *models.User, order *models.Order) error {
	// RunInTx automatically begins a transaction and handles commit/rollback
	// If the function returns an error, the transaction is rolled back
	// If it returns nil, the transaction is committed
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// First, create the user
		if _, err := tx.NewInsert().Model(user).Exec(ctx); err != nil {
			return fmt.Errorf("failed to create user in transaction: %w", err)
		}

		// Set the user ID for the order
		order.UserID = user.ID

		// Then, create the order
		if _, err := tx.NewInsert().Model(order).Exec(ctx); err != nil {
			return fmt.Errorf("failed to create order in transaction: %w", err)
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}
	return nil
}