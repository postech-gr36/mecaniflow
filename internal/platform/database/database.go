// Package database opens the PostgreSQL connection pool and provides the transaction
// manager (unit of work) used by the application layer.
package database

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/postech-gr36/mecaniflow/internal/platform/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(c config.DBConfig) (*gorm.DB, error) {
	slog.Debug("connecting to database", "host", c.Host, "port", c.Port, "name", c.Name)

	return open(postgres.Open(dsn(c)), c)
}

func dsn(c config.DBConfig) string {
	return "postgres://" + c.User + ":" + c.Password + "@" + c.Host + ":" + c.Port + "/" + c.Name + "?sslmode=" + c.SSLMode
}

func open(dialector gorm.Dialector, c config.DBConfig) (*gorm.DB, error) {
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.NewSlogLogger(slog.Default(), logger.Config{
			LogLevel:                  logger.Warn,
			SlowThreshold:             200 * time.Millisecond,
			IgnoreRecordNotFoundError: true,
		}),
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get database connection: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	// Connection pool settings
	sqlDB.SetMaxIdleConns(c.MaxIdleConns)
	sqlDB.SetMaxOpenConns(c.MaxOpenConns)

	return db, nil
}
