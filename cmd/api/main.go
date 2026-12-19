package main

import (
	"fmt"

	"github.com/postech-gr36/mecaniflow/internal/platform/config"
	"github.com/postech-gr36/mecaniflow/internal/platform/database"
)

func main() {
	config.LoadEnvVars()
	database.Connect()

	fmt.Println("Application:", config.AppName)
	fmt.Println("Running on:", config.Port)

}
