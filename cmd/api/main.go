package main

import (
	"fmt"
	"net/http"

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

	fmt.Println("Application:", cfg.AppName)

	server := httpserver.New(cfg.Port)
	fmt.Println("HTTP server is running on port", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, server.Handler); err != nil {
		panic(err)
	}

}
