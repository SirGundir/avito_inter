package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds application configuration
type Config struct {
	Database   Database
	Server     Server
	JWT        JWT
	Conference Conference
}

// Database holds database configuration
type Database struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// Server holds server configuration
type Server struct {
	Port int
}

// JWT holds JWT configuration
type JWT struct {
	Secret string
}

// Conference holds conference service configuration
type Conference struct {
	BaseURL   string
	TimeoutMS int
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	dbPort, err := strconv.Atoi(getEnv("DB_PORT", "5432"))
	if err != nil {
		return nil, fmt.Errorf("invalid DB_PORT: %w", err)
	}

	serverPort, err := strconv.Atoi(getEnv("SERVER_PORT", "8080"))
	if err != nil {
		return nil, fmt.Errorf("invalid SERVER_PORT: %w", err)
	}

	conferenceTimeoutMS, err := strconv.Atoi(getEnv("CONFERENCE_TIMEOUT_MS", "2000"))
	if err != nil {
		return nil, fmt.Errorf("invalid CONFERENCE_TIMEOUT_MS: %w", err)
	}

	return &Config{
		Database: Database{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     dbPort,
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			DBName:   getEnv("DB_NAME", "room_booking"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Server: Server{
			Port: serverPort,
		},
		JWT: JWT{
			Secret: getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		},
		Conference: Conference{
			BaseURL:   getEnv("CONFERENCE_SERVICE_URL", "http://localhost:8090"),
			TimeoutMS: conferenceTimeoutMS,
		},
	}, nil
}

// DSN returns database connection string
func (d Database) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.DBName, d.SSLMode,
	)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
