package config

import (
	"os"
)

// AppConfig holds application-wide configuration
type AppConfig struct {
	Database *DBConfig
	Server   *ServerConfig
	Env      string // "development", "staging", "production"
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Port string
	Host string
}

// LoadConfig loads all application configuration
func LoadConfig() *AppConfig {
	return &AppConfig{
		Database: LoadDBConfig(),
		Server: &ServerConfig{
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Env: getEnv("ENV", "development"),
	}
}

// IsDevelopment returns true if the application is running in development mode
func (c *AppConfig) IsDevelopment() bool {
	return c.Env == "development"
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}