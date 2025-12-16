package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/mysqldialect"
	"github.com/uptrace/bun/migrate"
	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"

	// Import migrations to register them
	"GoLedger/migrations"
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "migrate",
		Short: "Database migration CLI tool",
	}

	// Load database configuration from environment
	cfg := struct {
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

	// Initialize database connection
	db, err := initDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Create migrator
	migrator := migrate.NewMigrator(db, migrations.Migrations)

	// Initialize command
	initCmd := &cobra.Command{
		Use:   "init",
		Short: "Create migration tables",
		Run: func(cmd *cobra.Command, args []string) {
			if err := migrator.Init(context.Background()); err != nil {
				log.Fatalf("Failed to initialize migrations: %v", err)
			}
			fmt.Println("Migration tables initialized successfully")
		},
	}

	// Migrate up command
	upCmd := &cobra.Command{
		Use:   "up",
		Short: "Run pending migrations",
		Run: func(cmd *cobra.Command, args []string) {
			if err := migrator.Lock(context.Background()); err != nil {
				log.Fatalf("Failed to lock migrations: %v", err)
			}
			defer migrator.Unlock(context.Background())

			group, err := migrator.Migrate(context.Background())
			if err != nil {
				log.Fatalf("Failed to migrate: %v", err)
			}

			if group.IsZero() {
				fmt.Println("No pending migrations")
			} else {
				fmt.Printf("Successfully migrated to %s\n", group)
			}
		},
	}

	// Migrate down command
	downCmd := &cobra.Command{
		Use:   "down",
		Short: "Rollback the last migration",
		Run: func(cmd *cobra.Command, args []string) {
			if err := migrator.Lock(context.Background()); err != nil {
				log.Fatalf("Failed to lock migrations: %v", err)
			}
			defer migrator.Unlock(context.Background())

			if err := migrator.Rollback(context.Background()); err != nil {
				log.Fatalf("Failed to rollback: %v", err)
			}
			fmt.Println("Migration rolled back successfully")
		},
	}

	// Status command
	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Show migration status",
		Run: func(cmd *cobra.Command, args []string) {
			ms, err := migrator.MigrationsWithStatus(context.Background())
			if err != nil {
				log.Fatalf("Failed to get migration status: %v", err)
			}

			fmt.Println("\nMigration Status:")
			fmt.Println("=================")
			for _, m := range ms {
				status := "PENDING"
				if m.Migrated {
					status = "APPLIED"
				}
				fmt.Printf("%-12s %s\n", status, m.Name)
			}
		},
	}

	rootCmd.AddCommand(initCmd, upCmd, downCmd, statusCmd)

	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("Command failed: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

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

	mysqlConfig, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, err
	}

	mysqlConfig.MaxOpenConns = 25
	mysqlConfig.MaxIdleConns = 5
	mysqlConfig.ConnMaxLifetime = 5 * time.Minute

	sqldb, err := sql.Open("mysql", mysqlConfig.FormatDSN())
	if err != nil {
		return nil, err
	}

	db := bun.NewDB(sqldb, mysqldialect.New())
	return db, nil
}