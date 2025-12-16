package models

import (
	"time"

	"github.com/uptrace/bun"
)

// User represents a user in the system
// The bun:"table:users" tag tells Bun which MySQL table this struct maps to
// The bun:"pk" tag marks ID as the primary key
// The bun:"autoincrement" tag tells MySQL to auto-increment this field
type User struct {
	bun.BaseModel `bun:"table:users,alias:u"`

	ID        int64     `bun:"id,pk,autoincrement" json:"id"`
	Email     string    `bun:"email,notnull,unique" json:"email"`
	FirstName string    `bun:"first_name,notnull" json:"first_name"`
	LastName  string    `bun:"last_name,notnull" json:"last_name"`
	Password  string    `bun:"password,notnull" json:"-"`
	IsActive  bool      `bun:"is_active,default:true" json:"is_active"`
	CreatedAt time.Time `bun:"created_at,default:now()" json:"created_at"`
	UpdatedAt time.Time `bun:"updated_at,default:now()" json:"updated_at"`

	// One-to-Many relationship: User has many Orders
	// bun:"rel:has-many,join:id=user_id" tells Bun that this field contains all orders
	// where the user_id column matches this user's id
	Orders []Order `bun:"rel:has-many,join:id=user_id" json:"orders,omitempty"`
}

// TableName returns the table name for the User model
func (User) TableName() string {
	return "users"
}

// BeforeUpdate hook to automatically set UpdatedAt
func (u *User) BeforeUpdate(db *bun.DB) error {
	u.UpdatedAt = time.Now()
	return nil
}