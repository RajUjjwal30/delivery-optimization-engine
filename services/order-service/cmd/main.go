package main

import (
	//"log"
	//"os"
	//"net/http"
	"fmt"

	"github.com/RajUjjwal30/order-service/config"
)

func main() {

	// Load configuration
	cfg := config.Load()

	// Use configuration values
	fmt.Println("Environment:", cfg.Environment)
	fmt.Println("Port:", cfg.Port)
	fmt.Println("Database URL:", cfg.DatabaseURL)
}
