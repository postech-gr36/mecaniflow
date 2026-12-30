package main

import (
	"log/slog"
	"os"

	"golang.org/x/crypto/bcrypt"

	identityApi "github.com/postech-gr36/mecaniflow/internal/identity/api"
	identityDomain "github.com/postech-gr36/mecaniflow/internal/identity/domain"
	identityPostgres "github.com/postech-gr36/mecaniflow/internal/identity/infrastructure/postgres"

	customerApi "github.com/postech-gr36/mecaniflow/internal/customer/api"
	customerDomain "github.com/postech-gr36/mecaniflow/internal/customer/domain"
	customerPostgres "github.com/postech-gr36/mecaniflow/internal/customer/infrastructure/postgres"

	supplyApi "github.com/postech-gr36/mecaniflow/internal/supplies/api"
	supplyDomain "github.com/postech-gr36/mecaniflow/internal/supplies/domain"
	supplyPostgres "github.com/postech-gr36/mecaniflow/internal/supplies/infrastructure/postgres"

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

	if len(cfg.SecretKey) < 32 {
		log.Error("SECRET_KEY must have at least 32 characters")
		os.Exit(1)
	}

	db, err := database.Connect(cfg.DB)
	if err != nil {
		log.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	log.Info("database connected", "host", cfg.DB.Host, "name", cfg.DB.Name)

	if err := db.AutoMigrate(&identityPostgres.IdentityModel{}); err != nil {
		log.Error("failed to run migrations for identities", "error", err)
		os.Exit(1)
	}

	if err := db.AutoMigrate(&customerPostgres.CustomerModel{}); err != nil {
		log.Error("failed to run migrations for customers", "error", err)
		os.Exit(1)
	}

	if err := db.AutoMigrate(&supplyPostgres.SupplyModel{}); err != nil {
		log.Error("failed to run migrations for supplies", "error", err)
		os.Exit(1)
	}

	identityRepo := identityPostgres.NewIdentityRepository(db)

	fakeHash, err := bcrypt.GenerateFromPassword([]byte(cfg.SecretHash), bcrypt.DefaultCost)
	if err != nil {
		log.Error("failed to hash SECRET_HASH", "error", err)
		os.Exit(1)
	}
	authService := identityDomain.NewAuthSrv(identityRepo, fakeHash)
	authHandler := identityApi.NewAuthHandler(authService, cfg.SecretKey)

	customerRepo := customerPostgres.NewCustomerRepository(db)
	customerService := customerDomain.NewCustomerService(customerRepo)
	customerHandler := customerApi.NewCustomerHandler(customerService)

	supplyRepo := supplyPostgres.NewSupplyRepository(db)
	supplyService := supplyDomain.NewSupplyService(supplyRepo)
	supplyHandler := supplyApi.NewSupplyHandler(supplyService)

	server := httpserver.New(cfg.Port, cfg.SecretKey, customerHandler, supplyHandler, authHandler)
	log.Info("http server started", "port", cfg.Port, "level", cfg.LogLevel)
	if err := server.ListenAndServe(); err != nil {
		log.Error("http server stopped", "error", err)
		os.Exit(1)
	}
}
