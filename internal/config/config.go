package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the application
type Config struct {
	App      AppConfig
	DB       DatabaseConfig
	Server   ServerConfig
	JWT      JWTConfig
}

// AppConfig holds application configuration
type AppConfig struct {
	Name    string
	Env     string
	Port    string
	Debug   bool
	Version string
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	Driver   string
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Timeout      time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	AccessSecret     string
	RefreshSecret    string
	AccessExpiration       time.Duration
	RefreshExpiration time.Duration
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	return &Config{
		App: AppConfig{
			Name:    getEnv("APP_NAME", "day7-gin"),
			Env:     getEnv("APP_ENV", "development"),
			Port:    getEnv("APP_PORT", "8080"),
			Debug:   getBoolEnv("APP_DEBUG", true),
			Version: "1.0.0",
		},
		DB: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "password"),
			DBName:   getEnv("DB_NAME", "day7_db"),
			Driver:   getEnv("DB_DRIVER", "postgres"),
		},
		Server: ServerConfig{
			Timeout:      parseDuration(getEnv("SERVER_TIMEOUT", "30s")),
			ReadTimeout:  parseDuration(getEnv("SERVER_READ_TIMEOUT", "15s")),
			WriteTimeout: parseDuration(getEnv("SERVER_WRITE_TIMEOUT", "15s")),
		},
		JWT: JWTConfig{
			AccessSecret:     getEnv("JWT_ACCESS_SECRET", "your-secret-key"),
			RefreshSecret:    getEnv("JWT_REFRESH_SECRET", "your-refresh-secret-key"),
			AccessExpiration: parseDuration(getEnv("JWT_ACCESS_EXPIRATION", "15m")),
			RefreshExpiration: parseDuration(getEnv("JWT_REFRESH_EXPIRATION", "7d")),
			//
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getBoolEnv(key string, defaultValue bool) bool {
	val := getEnv(key, "")
	if val == "" {
		return defaultValue
	}
	result, err := strconv.ParseBool(val)
	if err != nil {
		return defaultValue
	}
	return result
}

func parseDuration(value string) time.Duration {
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 30 * time.Second
	}
	return duration
}
