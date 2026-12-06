// Package config loads application configuration from environment variables.
//
// The backend never hard-codes secrets. Local development uses backend/.env,
// which is excluded from Git. Production deployments should inject the same
// environment variables through the platform's secret manager.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds every runtime setting required by the API.
type Config struct {
	AppEnv       string
	Port         string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPassword   string
	DBName       string
	JWTSecret    string
	JWTExpiry    time.Duration
	CORSOrigins  []string
	LogSQL       bool
	CookieSecure bool
}

// Load reads backend/.env (when present) and then the process environment.
// Environment variables always win over values in the file.
func Load() (*Config, error) {
	// A missing .env is normal in production; ignore the error.
	_ = godotenv.Load()

	cfg := &Config{
		AppEnv:      getEnv("APP_ENV", "development"),
		Port:        getEnv("PORT", "8080"),
		DBHost:      getEnv("DB_HOST", "127.0.0.1"),
		DBPort:      getEnv("DB_PORT", "3306"),
		DBUser:      getEnv("DB_USER", "root"),
		DBPassword:  getEnv("DB_PASSWORD", ""),
		DBName:      getEnv("DB_NAME", "coe_seating"),
		JWTSecret:   getEnv("JWT_SECRET", ""),
		CORSOrigins: splitCSV(getEnv("CORS_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")),
		LogSQL:      getEnv("LOG_SQL", "false") == "true",
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required (see backend/.env.example)")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}

	hours, err := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "12"))
	if err != nil || hours <= 0 || hours > 168 {
		return nil, fmt.Errorf("JWT_EXPIRY_HOURS must be an integer between 1 and 168")
	}
	cfg.JWTExpiry = time.Duration(hours) * time.Hour

	return cfg, nil
}

// DSN returns the MySQL connection string used by the application.
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName,
	)
}

// ServerDSN connects to the MySQL server without selecting a schema. It is used
// by `go run ./cmd/migrate create` to create the database if it does not exist.
func (c *Config) ServerDSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort,
	)
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			result = append(result, p)
		}
	}
	return result
}
