package api

import (
	"emx/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type WalletHandler struct {
	walletService *service.WalletService
}

func NewWalletHandler(ws *service.WalletService) *WalletHandler {
	return &WalletHandler{walletService: ws}
}

type AmountRequest struct {
	UserID string `json:"userId"`
	Amount int64  `json:"amount"`
}

// POST /wallet/deposit
func (h *WalletHandler) Deposit(c *gin.Context) {
	var req AmountRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.UserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if err := h.walletService.Deposit(req.UserID, req.Amount); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deposit successful"})
}

// POST /wallet/pay
func (h *WalletHandler) Pay(c *gin.Context) {
	var req AmountRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.UserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if err := h.walletService.Pay(req.UserID, req.Amount); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "payment successful"})
}

// GET /wallet/balance?userId=u1
func (h *WalletHandler) GetBalance(c *gin.Context) {
	userID := c.Query("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	balance := h.walletService.GetBalance(userID)
	c.JSON(http.StatusOK, gin.H{"balance": balance})
}

// GET /wallet/history?userId=u1
func (h *WalletHandler) GetHistory(c *gin.Context) {
	userID := c.Query("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	history := h.walletService.GetHistory(userID)
	c.JSON(http.StatusOK, history)
}
