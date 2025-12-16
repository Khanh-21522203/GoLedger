package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// Migration structure for creating orders table
func init() {
	Migrations.MustRegister(func(ctx context.Context, db *bun.DB) error {
		// This is the "up" migration - creates the table
		_, err := db.NewCreateTable().
			Model(&Order{}).
			IfNotExists().
			ForeignKey("(user_id) REFERENCES users(id) ON DELETE CASCADE").
			Exec(ctx)
		if err != nil {
			return err
		}

		// Create indexes for performance
		_, err = db.NewCreateIndex().
			Model(&Order{}).
			Index("idx_orders_user_id").
			Column("user_id").
			Exec(ctx)
		if err != nil {
			return err
		}

		_, err = db.NewCreateIndex().
			Model(&Order{}).
			Index("idx_orders_order_number").
			Column("order_number").
			Unique().
			Exec(ctx)
		if err != nil {
			return err
		}

		_, err = db.NewCreateIndex().
			Model(&Order{}).
			Index("idx_orders_status").
			Column("status").
			Exec(ctx)
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		// This is the "down" migration - drops the table
		_, err := db.NewDropTable().
			Model(&Order{}).
			IfExists().
			Exec(ctx)
		return err
	})
}

// Order model for migration purposes only
type Order struct {
	bun.BaseModel `bun:"table:orders"`
	ID          int64   `bun:"id,pk,autoincrement"`
	UserID      int64   `bun:"user_id,notnull"`
	OrderNumber string  `bun:"order_number,notnull,unique"`
	TotalAmount float64 `bun:"total_amount,notnull"`
	Status      string  `bun:"status,default:'pending'"`
}