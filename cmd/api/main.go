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
	database.Connect(cfg.DB)

	fmt.Println("Application:", cfg.AppName)
	fmt.Println("Running on:", cfg.Port)

}
