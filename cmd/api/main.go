package main

import (
	"fmt"

	"github.com/postech-gr36/mecaniflow/internal/customer/api"
	"github.com/postech-gr36/mecaniflow/internal/customer/domain"
	"github.com/postech-gr36/mecaniflow/internal/customer/infrastructure/postgres"
	"github.com/postech-gr36/mecaniflow/internal/platform/config"
	"github.com/postech-gr36/mecaniflow/internal/platform/database"
	"github.com/postech-gr36/mecaniflow/internal/platform/httpserver"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	db, err := database.Connect(cfg.DB)
	if err != nil {
		panic(err)
	}
	fmt.Println("Database connection established:", db != nil)
	if err := db.AutoMigrate(&postgres.CustomerModel{}); err != nil {
		panic(err)
	}

	repo := postgres.NewCustomerRepository(db)
	service := domain.NewCustomerService(repo)
	handler := api.NewCustomerHandler(service)

	server := httpserver.New(cfg.Port, handler)
	fmt.Println("HTTP server is running on port", cfg.Port)
	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}

}
