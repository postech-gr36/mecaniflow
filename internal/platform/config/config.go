// Package config loads the application configuration from environment variables.
package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	AppName string = "mecaniflow"
	Port    string = "8080"

	DBUser         string = "mecaniflow"
	DBPwd          string = "mecaniflow"
	DBHost         string = "localhost"
	DBPort         string = "5432"
	DBName         string = "mecaniflow"
	DBSSLMode      string = "disable"
	DBMaxIdleConns int    = 2
	DBMaxOpenConns int    = 10
	DBShowStats    bool   = false
)

func LoadEnvVars() {

	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}

	AppName = os.Getenv("APP_NAME")
	Port = os.Getenv("PORT")
	DBUser = os.Getenv("DB_USER")
	DBPwd = os.Getenv("DB_PWD")
	DBHost = os.Getenv("DB_HOST")
	DBPort = os.Getenv("DB_PORT")
	DBName = os.Getenv("DB_NAME")
	DBSSLMode = os.Getenv("DB_SSL_MODE")

	if maxIdleConns := os.Getenv("DB_MAX_IDLE_CONNS"); maxIdleConns != "" {
		DBMaxIdleConns, _ = strconv.Atoi(maxIdleConns)
	}

	if maxOpenConns := os.Getenv("DB_MAX_OPEN_CONNS"); maxOpenConns != "" {
		DBMaxOpenConns, _ = strconv.Atoi(maxOpenConns)
	}
}
