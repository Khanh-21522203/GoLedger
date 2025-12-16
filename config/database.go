package config

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/mysqldialect"
	"github.com/uptrace/bun/extra/bundebug"
	_ "github.com/go-sql-driver/mysql" // MySQL driver
)

// Config holds the database configuration
type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
	Charset  string
}

// LoadDBConfig loads database configuration from environment variables
func LoadDBConfig() *DBConfig {
	return &DBConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "3306"),
		User:     getEnv("DB_USER", "root"),
		Password: getEnv("DB_PASSWORD", "password"),
		Database: getEnv("DB_NAME", "goproject"),
		Charset:  getEnv("DB_CHARSET", "utf8mb4"),
	}
}


// NewDBConnection creates a new database connection using Bun ORM
func NewDBConnection(cfg *DBConfig, isDevelopment bool) (*bun.DB, error) {
	// Build DSN for MySQL connection
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.Charset,
	)

	// Create SQL DB connection
	sqldb, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pooling
	sqldb.SetMaxOpenConns(100)        // Maximum number of open connections to the database
	sqldb.SetMaxIdleConns(10)         // Maximum number of connections in the idle connection pool
	sqldb.SetConnMaxLifetime(time.Hour) // Maximum amount of time a connection may be reused

	// Create Bun DB instance with MySQL dialect
	db := bun.NewDB(sqldb, mysqldialect.New())

	// Add debug hook in development mode to log SQL queries
	if isDevelopment {
		db.AddQueryHook(bundebug.NewQueryHook(
			bundebug.WithVerbose(true),
			bundebug.FromEnv("BUNDEBUG"),
		))
	}

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}