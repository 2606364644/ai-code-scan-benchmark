package handler

import (
	"net/http"
	"crmcontact01/internal/middleware"
	"crmcontact01/internal/model"
	"crmcontact01/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct { svc *service.AuthService }

func NewAuthHandler(svc *service.AuthService) *AuthHandler { return &AuthHandler{svc: svc} }

func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	resp, err := h.svc.Login(&req)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	if resp.Success { c.JSON(http.StatusOK, resp) } else { c.JSON(http.StatusUnauthorized, resp) }
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req model.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	resp, err := h.svc.RefreshToken(req.RefreshToken)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	if resp.Success { c.JSON(http.StatusOK, resp) } else { c.JSON(http.StatusUnauthorized, resp) }
}

func (h *AuthHandler) Me(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims == nil { c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"}); return }
	profile, err := h.svc.GetProfile(claims.UserID)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"success": true, "data": profile})
}
