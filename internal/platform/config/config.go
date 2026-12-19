// Package config loads the application configuration from environment variables.
package config

import (
	"log"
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
	AppName string
	Port    string
	DB      DBConfig
}

func Load() (Config, error) {

	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
		return Config{}, err
	}

	cfg := Config{
		AppName: str("APP_NAME", "mecaniflow"),
		Port:    str("PORT", "8080"),
		DB: DBConfig{
			Host:         str("DB_HOST", "localhost"),
			Port:         str("DB_PORT", "5432"),
			User:         str("DB_USER", "postgres"),
			Password:     str("DB_PWD", ""),
			Name:         str("DB_NAME", "mecaniflow"),
			SSLMode:      str("DB_SSL_MODE", "disable"),
			MaxIdleConns: integer("DB_MAX_IDLE_CONNS", 2),
			MaxOpenConns: integer("DB_MAX_OPEN_CONNS", 10),
			ShowStats:    boolean("DB_SHOW_STATS", false),
		},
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
		log.Printf("Error converting %s to int: %v", key, err)
		return defaultValue
	}

	return convValue
}

func boolean(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	convValue, err := strconv.ParseBool(value)
	if err != nil {
		log.Printf("Error converting %s to bool: %v", key, err)
		return defaultValue
	}

	return convValue
}
