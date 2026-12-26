package main

import (
	"log/slog"
	"os"

	"github.com/postech-gr36/mecaniflow/internal/customer/api"
	"github.com/postech-gr36/mecaniflow/internal/customer/domain"
	"github.com/postech-gr36/mecaniflow/internal/customer/infrastructure/postgres"
	"github.com/postech-gr36/mecaniflow/internal/platform/config"
	"github.com/postech-gr36/mecaniflow/internal/platform/database"
	"github.com/postech-gr36/mecaniflow/internal/platform/httpserver"
	"github.com/postech-gr36/mecaniflow/internal/platform/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel)
	slog.SetDefault(log)

	db, err := database.Connect(cfg.DB)
	if err != nil {
		log.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	log.Info("database connected", "host", cfg.DB.Host, "name", cfg.DB.Name)

	if err := db.AutoMigrate(&postgres.CustomerModel{}); err != nil {
		log.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	repo := postgres.NewCustomerRepository(db)
	service := domain.NewCustomerService(repo)
	handler := api.NewCustomerHandler(service)

	server := httpserver.New(cfg.Port, handler)
	log.Info("http server started", "port", cfg.Port, "level", cfg.LogLevel)
	if err := server.ListenAndServe(); err != nil {
		log.Error("http server stopped", "error", err)
		os.Exit(1)
	}
}
