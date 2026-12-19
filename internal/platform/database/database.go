// Package database opens the PostgreSQL connection pool and provides the transaction
// manager (unit of work) used by the application layer.
package database

import (
	"log"

	"github.com/postech-gr36/mecaniflow/internal/platform/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect() {
	conStr := "postgres://" + config.DBUser + ":" + config.DBPwd + "@" + config.DBHost + ":" + config.DBPort + "/" + config.DBName + "?sslmode=" + config.DBSSLMode

	log.Println("Connecting to database...")

	db, err := gorm.Open(postgres.Open(conStr), &gorm.Config{})
	if err != nil {
		log.Panic("Failed to connect to database")
		panic(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Panic("Failed to get database connection")
		panic(err)
	}

	err = sqlDB.Ping()
	if err != nil {
		log.Panic("Failed to ping database")
		panic(err)
	}

	// Connection pool settings
	sqlDB.SetMaxIdleConns(config.DBMaxIdleConns)
	sqlDB.SetMaxOpenConns(config.DBMaxOpenConns)

	// optional stats from pool setup by env var

	if config.DBShowStats {
		stats := sqlDB.Stats()
		log.Printf("Database connection pool stats:\n MaxOpenConnections=%d,\n OpenConnections=%d,\n InUse=%d,\n Idle=%d,\n WaitCount=%d,\n WaitDuration=%s,\n MaxIdleClosed=%d,\n MaxLifetimeClosed=%d",
			stats.MaxOpenConnections,
			stats.OpenConnections,
			stats.InUse,
			stats.Idle,
			stats.WaitCount,
			stats.WaitDuration,
			stats.MaxIdleClosed,
			stats.MaxLifetimeClosed,
		)
	}

	log.Println("Connected to database")
}
