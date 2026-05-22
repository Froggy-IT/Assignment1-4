package http

import (
	"AP2_Assignment3/AP2_Assignment2_Final/payment-service/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct{ uc *usecase.PaymentUseCase }

func NewPaymentHandler(uc *usecase.PaymentUseCase) *PaymentHandler { return &PaymentHandler{uc: uc} }

func (h *PaymentHandler) ProcessPayment(c *gin.Context) {
	var input struct {
		OrderID string `json:"order_id"`
		Amount  int64  `json:"amount"`
	}
	if err := c.BindJSON(&input); err != nil {
		return
	}

	payment, err := h.uc.Authorize(input.OrderID, input.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, payment)
}
