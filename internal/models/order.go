package models

import (
	"time"

	"github.com/uptrace/bun"
)

// Order represents an order in the system
// The bun:"table:orders" tag tells Bun which MySQL table this struct maps to
type Order struct {
	bun.BaseModel `bun:"table:orders,alias:o"`

	ID          int64     `bun:"id,pk,autoincrement" json:"id"`
	UserID      int64     `bun:"user_id,notnull" json:"user_id"`
	OrderNumber string    `bun:"order_number,notnull,unique" json:"order_number"`
	TotalAmount float64   `bun:"total_amount,notnull" json:"total_amount"`
	Status      string    `bun:"status,default:'pending'" json:"status"` // pending, processing, shipped, delivered, cancelled
	CreatedAt   time.Time `bun:"created_at,default:now()" json:"created_at"`
	UpdatedAt   time.Time `bun:"updated_at,default:now()" json:"updated_at"`

	// Many-to-One relationship: Order belongs to a User
	// bun:"rel:belongs-to,join:user_id=id" tells Bun that this field references a User
	// where this order's user_id matches the user's id
	User *User `bun:"rel:belongs-to,join:user_id=id" json:"user,omitempty"`
}

// TableName returns the table name for the Order model
func (Order) TableName() string {
	return "orders"
}

// BeforeUpdate hook to automatically set UpdatedAt
func (o *Order) BeforeUpdate(db *bun.DB) error {
	o.UpdatedAt = time.Now()
	return nil
}