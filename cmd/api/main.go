package main

import (
	"log/slog"
	"os"

	"gorm.io/gorm"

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

	serviceApi "github.com/postech-gr36/mecaniflow/internal/services/api"
	serviceDomain "github.com/postech-gr36/mecaniflow/internal/services/domain"
	servicePostgres "github.com/postech-gr36/mecaniflow/internal/services/infrastructure/postgres"

	"github.com/postech-gr36/mecaniflow/internal/platform/config"
	"github.com/postech-gr36/mecaniflow/internal/platform/database"
	"github.com/postech-gr36/mecaniflow/internal/platform/httpserver"
	"github.com/postech-gr36/mecaniflow/internal/platform/logger"
)

func runMigrations(db *gorm.DB, log *slog.Logger) {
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

	if err := db.AutoMigrate(&servicePostgres.ServiceModel{}); err != nil {
		log.Error("failed to run migrations for supplies", "error", err)
		os.Exit(1)
	}
}

func buildHandlers(db *gorm.DB, cfg *config.Config) []httpserver.Routes {
	identityRepo := identityPostgres.NewIdentityRepository(db)

	fakeHash, err := bcrypt.GenerateFromPassword([]byte(cfg.SecretHash), bcrypt.DefaultCost)
	if err != nil {
		slog.Error("failed to hash SECRET_HASH", "error", err)
		os.Exit(1)
	}
	authService := identityDomain.NewAuthSrv(identityRepo, fakeHash)
	authHandler := identityApi.NewAuthHandler(authService, cfg.SecretKey)

	customerRepo := customerPostgres.NewCustomerRepository(db)
	customerService := customerDomain.NewCustomerSrv(customerRepo)
	customerHandler := customerApi.NewCustomerHandler(customerService)

	supplyRepo := supplyPostgres.NewSupplyRepository(db)
	supplyService := supplyDomain.NewSupplySrv(supplyRepo)
	supplyHandler := supplyApi.NewSupplyHandler(supplyService)

	serviceRepo := servicePostgres.NewServiceRepository(db)
	serviceSrv := serviceDomain.NewServiceSrv(serviceRepo)
	serviceHandler := serviceApi.NewServiceHandler(serviceSrv)

	return []httpserver.Routes{customerHandler, supplyHandler, serviceHandler, authHandler}
}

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

	runMigrations(db, log)

	server := httpserver.New(cfg.Port, cfg.SecretKey, buildHandlers(db, &cfg)...)

	log.Info("http server started", "port", cfg.Port, "level", cfg.LogLevel)

	if err := server.ListenAndServe(); err != nil {
		log.Error("http server stopped", "error", err)
		os.Exit(1)
	}
}
