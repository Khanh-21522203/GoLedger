package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/mysqldialect"
	"github.com/uptrace/bun/migrate"
	"github.com/spf13/cobra"
	_ "github.com/go-sql-driver/mysql"

	// Import to register all migrations
	"GoLedger/migrations"
)

func main() {
	var cmd = &cobra.Command{
		Use:   "migrate",
		Short: "Database migration tool",
	}

	// Database configuration
	cfg := loadDBConfig()

	// Initialize database connection
	db, err := initDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Create migrator
	migrator := migrate.NewMigrator(db, migrations.Migrations)

	// Add subcommands
	cmd.AddCommand(
		&cobra.Command{
			Use:   "init",
			Short: "Initialize migration table",
			Run: func(cmd *cobra.Command, args []string) {
				if err := migrator.Init(context.Background()); err != nil {
					log.Fatalf("Failed to initialize migrations: %v", err)
				}
				fmt.Println("Migration table initialized")
			},
		},
		&cobra.Command{
			Use:   "up",
			Short: "Run pending migrations",
			Run: func(cmd *cobra.Command, args []string) {
				if err := migrator.Lock(context.Background()); err != nil {
					log.Fatalf("Failed to lock migrations: %v", err)
				}
				defer migrator.Unlock(context.Background())

				group, err := migrator.Migrate(context.Background())
				if err != nil {
					log.Fatalf("Failed to run migrations: %v", err)
				}

				if group.IsZero() {
					fmt.Println("No pending migrations")
				} else {
					fmt.Printf("Migrated to %s\n", group)
				}
			},
		},
		&cobra.Command{
			Use:   "down",
			Short: "Rollback last migration",
			Run: func(cmd *cobra.Command, args []string) {
				if err := migrator.Lock(context.Background()); err != nil {
					log.Fatalf("Failed to lock migrations: %v", err)
				}
				defer migrator.Unlock(context.Background())

				if _, err := migrator.Rollback(context.Background()); err != nil {
					log.Fatalf("Failed to rollback migration: %v", err)
				}
				fmt.Println("Migration rolled back")
			},
		},
		&cobra.Command{
			Use:   "status",
			Short: "Show migration status",
			Run: func(cmd *cobra.Command, args []string) {
				ms, err := migrator.MigrationsWithStatus(context.Background())
				if err != nil {
					log.Fatalf("Failed to get migration status: %v", err)
				}

				fmt.Println("Migration Status:")
				fmt.Println("=================")
				for _, m := range ms {
					status := "Pending"
					if m.GroupID != 0 {
						status = "Applied"
					}
					fmt.Printf("%s: %s\n", m.Name, status)
				}
			},
		},
		&cobra.Command{
			Use:   "create_go_migration <name>",
			Short: "Create a new Go migration file",
			Args:  cobra.ExactArgs(1),
			Run: func(cmd *cobra.Command, args []string) {
				name := args[0]
				timestamp := getCurrentTimestamp()
				filename := fmt.Sprintf("%s_%s.go", timestamp, name)
				filepath := filepath.Join(".", filename)

				// Create migration file template
				template := `package migrations

import (
	"context"
	"github.com/uptrace/bun"
)

func init() {
	Migrations.MustRegister(func(ctx context.Context, db *bun.DB) error {
		// Write your "up" migration here
		_, err := db.NewCreateTable().
			// Model(&YourModel{}).
			Exec(ctx)
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		// Write your "down" migration here
		_, err := db.NewDropTable().
			// Model(&YourModel{}).
			Exec(ctx)
		return err
	})
}
`

				if err := os.WriteFile(filepath, []byte(template), 0644); err != nil {
					log.Fatalf("Failed to create migration file: %v", err)
				}

				fmt.Printf("Created migration file: %s\n", filename)
			},
		},
	)

	if err := cmd.Execute(); err != nil {
		log.Fatalf("Command failed: %v", err)
	}
}

// loadDBConfig loads database configuration from environment variables
func loadDBConfig() struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
	Charset  string
} {
	return struct {
		Host     string
		Port     string
		User     string
		Password string
		Database string
		Charset  string
	}{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "3306"),
		User:     getEnv("DB_USER", "root"),
		Password: getEnv("DB_PASSWORD", "password"),
		Database: getEnv("DB_NAME", "goproject"),
		Charset:  getEnv("DB_CHARSET", "utf8mb4"),
	}
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// initDB creates a new database connection
func initDB(cfg struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
	Charset  string
}) (*bun.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.Charset,
	)

	sqldb, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	sqldb.SetMaxOpenConns(25)
	sqldb.SetMaxIdleConns(5)
	sqldb.SetConnMaxLifetime(5 * time.Minute)

	db := bun.NewDB(sqldb, mysqldialect.New())
	return db, nil
}

// getCurrentTimestamp returns a formatted timestamp for migration filenames
func getCurrentTimestamp() string {
	return fmt.Sprintf("%d", time.Now().Unix())
}