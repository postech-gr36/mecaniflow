// Package config loads the application configuration from environment variables.
package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var (
	AppName string = "mecaniflow"
	Port    string = "8080"

	DBUser    string = "mecaniflow"
	DBPwd     string = "mecaniflow"
	DBHost    string = "localhost"
	DBPort    string = "5432"
	DBName    string = "mecaniflow"
	DBSSLMode string = "disable"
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
}
