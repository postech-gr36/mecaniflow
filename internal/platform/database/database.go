// Package database opens the PostgreSQL connection pool and provides the transaction
// manager (unit of work) used by the application layer.
package database

import (
	"log"

	"github.com/postech-gr36/mecaniflow/internal/platform/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(c config.DBConfig) (*gorm.DB, error) {
	conStr := "postgres://" + c.User + ":" + c.Password + "@" + c.Host + ":" + c.Port + "/" + c.Name + "?sslmode=" + c.SSLMode

	log.Println("Connecting to database...")

	db, err := gorm.Open(postgres.Open(conStr), &gorm.Config{})
	if err != nil {
		log.Panic("Failed to connect to database")
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Panic("Failed to get database connection")
		return nil, err
	}

	err = sqlDB.Ping()
	if err != nil {
		log.Panic("Failed to ping database")
		return nil, err
	}

	// Connection pool settings
	sqlDB.SetMaxIdleConns(c.MaxIdleConns)
	sqlDB.SetMaxOpenConns(c.MaxOpenConns)

	return db, nil
}
