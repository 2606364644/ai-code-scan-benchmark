package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct{}

func NewPaymentHandler() *PaymentHandler {
	return &PaymentHandler{}
}

func (h *PaymentHandler) ListRecords(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true, "records": []interface{}{}})
}

func (h *PaymentHandler) GetRecord(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"success": true, "id": id})
}

func (h *PaymentHandler) VerifyPayment(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true, "verified": true})
}
