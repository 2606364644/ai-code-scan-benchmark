package handler

import (
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

type NetworkHandler struct{}

func NewNetworkHandler() *NetworkHandler { return &NetworkHandler{} }

func (h *NetworkHandler) GetInterfaces(c *gin.Context) {
	ifaces, err := net.Interfaces()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	names := make([]string, 0, len(ifaces))
	for _, i := range ifaces {
		names = append(names, i.Name)
	}
	c.JSON(http.StatusOK, gin.H{"interfaces": names})
}

func (h *NetworkHandler) GetRoutes(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"routes": []string{"default via 192.168.1.1"}})
}
