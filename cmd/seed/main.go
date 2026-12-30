// Command seed creates the demo users used in local development and tests.
// Never run it against production: the demo credentials are public.
package main

import (
	"log/slog"
	"os"

	"github.com/postech-gr36/mecaniflow/internal/identity/domain"
	identityPostgres "github.com/postech-gr36/mecaniflow/internal/identity/infrastructure/postgres"
	"github.com/postech-gr36/mecaniflow/internal/platform/config"
	"github.com/postech-gr36/mecaniflow/internal/platform/database"
	"github.com/postech-gr36/mecaniflow/internal/platform/logger"
)

const (
	adminName     = "Administrador Demo"
	adminEmail    = "admin@mecaniflow.com"
	adminPassword = "mecaniflow123"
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

	if err := db.AutoMigrate(&identityPostgres.IdentityModel{}); err != nil {
		log.Error("failed to run migrations for identities", "error", err)
		os.Exit(1)
	}

	created, err := identityPostgres.Seed(db, adminName, adminEmail, adminPassword, domain.AccessLevelAdmin)
	if err != nil {
		log.Error("failed to seed admin", "error", err)
		os.Exit(1)
	}
	if created {
		log.Info("demo admin created", "email", adminEmail)
	} else {
		log.Info("demo admin already exists, nothing changed", "email", adminEmail)
	}
}
