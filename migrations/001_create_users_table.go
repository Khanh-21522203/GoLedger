package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// Migration structure for creating users table
func init() {
	Migrations.MustRegister(func(ctx context.Context, db *bun.DB) error {
		// This is the "up" migration - creates the table
		_, err := db.NewCreateTable().
			Model(&User{}).
			IfNotExists().
			Exec(ctx)
		if err != nil {
			return err
		}

		// Create indexes for performance
		_, err = db.NewCreateIndex().
			Model(&User{}).
			Index("idx_users_email").
			Column("email").
			Unique().
			Exec(ctx)
		if err != nil {
			return err
		}

		_, err = db.NewCreateIndex().
			Model(&User{}).
			Index("idx_users_created_at").
			Column("created_at").
			Exec(ctx)
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		// This is the "down" migration - drops the table
		_, err := db.NewDropTable().
			Model(&User{}).
			IfExists().
			Exec(ctx)
		return err
	})
}

// User model for migration purposes only
type User struct {
	bun.BaseModel `bun:"table:users"`
	ID        int64  `bun:"id,pk,autoincrement"`
	Email     string `bun:"email,notnull,unique"`
	FirstName string `bun:"first_name,notnull"`
	LastName  string `bun:"last_name,notnull"`
	Password  string `bun:"password,notnull"`
	IsActive  bool   `bun:"is_active,default:true"`
}