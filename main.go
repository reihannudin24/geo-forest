package main

import (
	"fmt"
	"log"
	"smart-contract-api/routes"
	"smart-contract-api/utils/config"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Starting Smart Contract API...")

	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: Error loading .env file, relying on system environment variables")
	}

	config.ConnectDatabase()

	r := gin.Default()

	routes.SetupUserRoutes(r)

	err = r.Run(":8080")
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
