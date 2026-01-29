package main

import (
	"emx/api"
	"emx/repository"
	"emx/service"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Create SQLite repository
	repo, err := repository.NewSQLiteWalletRepository("data/wallet.db")
	if err != nil {
		log.Fatalf("failed to initialize repository: %v", err)
	}

	// 2. Create service layer
	walletService := service.NewWalletService(repo)
	fmt.Println("Wallet service running...")

	// 3. Create gin router
	r := gin.Default()

	// 4. Register routes
	api.RegisterRoutes(r, walletService)

	// 5. Start server
	if err := r.Run("0.0.0.0:8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
