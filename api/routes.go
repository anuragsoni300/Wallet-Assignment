package api

import (
	"emx/service"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, walletService *service.WalletService) {
	handler := NewWalletHandler(walletService)

	wallet := r.Group("/wallet")
	{
		wallet.POST("/deposit", handler.Deposit)
		wallet.POST("/pay", handler.Pay)
		wallet.GET("/balance", handler.GetBalance)
		wallet.GET("/history", handler.GetHistory)
	}
}
