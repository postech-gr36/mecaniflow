package main

import (
	"fmt"

	"github.com/postech-gr36/mecaniflow/internal/platform/config"
)

func main() {
	config.LoadEnvVars()

	fmt.Println("Application:", config.AppName)
	fmt.Println("Running on:", config.Port)
}
