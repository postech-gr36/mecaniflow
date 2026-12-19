package main

import (
	"fmt"

	"github.com/postech-gr36/mecaniflow/internal/platform/config"
	"github.com/postech-gr36/mecaniflow/internal/platform/database"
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
	fmt.Println("Running on:", cfg.Port)

}
