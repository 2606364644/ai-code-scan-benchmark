package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type RouteHandler struct{}

func NewRouteHandler() *RouteHandler { return &RouteHandler{} }

func (h *RouteHandler) ListRoutes(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true, "routes": []interface{}{}})
}

func (h *RouteHandler) CreateRoute(c *gin.Context) {
	var body map[string]string
	if err := c.ShouldBindJSON(&body); err \!= nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "route created"})
}

func (h *RouteHandler) GetRoute(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"success": true, "id": id, "enabled": true})
}

func (h *RouteHandler) DeleteRoute(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "route deleted", "id": id})
}
