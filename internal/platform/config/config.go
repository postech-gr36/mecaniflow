// Package config loads the application configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type DBConfig struct {
	Host, Port, User, Password, Name, SSLMode string
	MaxIdleConns, MaxOpenConns                int
	ShowStats                                 bool
}

type Config struct {
	AppName         string
	Port            string
	LogLevel        string
	DB              DBConfig
	SecretHash      string
	SecretKey       string
	DefaultPassword string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env file: %w", err)
	}

	cfg := Config{
		AppName:  str("APP_NAME", "mecaniflow"),
		Port:     str("PORT", "8080"),
		LogLevel: str("LOG_LEVEL", "INFO"),
		DB: DBConfig{
			Host:         str("DB_HOST", "localhost"),
			Port:         str("DB_PORT", "5432"),
			User:         str("DB_USER", "postgres"),
			Password:     str("DB_PWD", ""),
			Name:         str("DB_NAME", "mecaniflow"),
			SSLMode:      str("DB_SSL_MODE", "disable"),
			MaxIdleConns: integer("DB_MAX_IDLE_CONNS", 2),
			MaxOpenConns: integer("DB_MAX_OPEN_CONNS", 10),
		},
		SecretHash:      str("SECRET_HASH", "default_secret_hash"),
		SecretKey:       str("SECRET_KEY", "default_secret_key"),
		DefaultPassword: str("DEFAULT_PASSWORD", "default_password"),
	}
	return cfg, nil
}

func str(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func integer(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	convValue, err := strconv.Atoi(value)
	if err != nil {
		slog.Warn("invalid integer env var, using default", "key", key, "value", value, "default", defaultValue)
		return defaultValue
	}

	return convValue
}
