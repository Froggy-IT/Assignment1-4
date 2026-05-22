package http

import (
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/client"
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	uc            *usecase.OrderUseCase
	paymentClient *client.PaymentClient
}

func NewOrderHandler(uc *usecase.OrderUseCase, pc *client.PaymentClient) *OrderHandler {
	return &OrderHandler{
		uc:            uc,
		paymentClient: pc,
	}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var input struct {
		CustomerID string `json:"customer_id"`
		ItemName   string `json:"item_name"`
		Amount     int64  `json:"amount"`
	}

	if err := c.BindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	order, err := h.uc.CreateOrder(input.CustomerID, input.ItemName, input.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.paymentClient.Pay(c.Request.Context(), order.ID, input.Amount)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "payment failed",
			"order": order,
		})
		return
	}

	h.uc.UpdateAndNotify(order.ID, resp.Status)

	c.JSON(http.StatusOK, gin.H{
		"order":          order,
		"transaction_id": resp.TransactionId,
		"payment_status": resp.Status,
	})
}

func (h *OrderHandler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	order, err := h.uc.GetOrder(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, order)
}
