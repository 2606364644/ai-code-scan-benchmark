package handler

import (
	"net/http"
	"strconv"
	"crmcontact01/internal/model"
	"crmcontact01/internal/service"
	"github.com/gin-gonic/gin"
)

type ContactHandler struct { svc *service.ContactService }

func NewContactHandler(svc *service.ContactService) *ContactHandler { return &ContactHandler{svc: svc} }

func (h *ContactHandler) Search(c *gin.Context) {
	var req model.ContactSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	resp, err := h.svc.Search(&req)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	if resp.Success { c.JSON(http.StatusOK, resp) } else { c.JSON(http.StatusBadRequest, resp) }
}

func (h *ContactHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"}); return }
	contact, err := h.svc.GetByID(id)
	if err != nil { c.JSON(http.StatusNotFound, gin.H{"error": "contact not found"}); return }
	c.JSON(http.StatusOK, gin.H{"success": true, "data": contact})
}

func (h *ContactHandler) Create(c *gin.Context) {
	var req model.ContactCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	id, err := h.svc.Create(&req)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusCreated, gin.H{"success": true, "id": id})
}

func (h *ContactHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"}); return }
	var req model.ContactUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	if err := h.svc.Update(id, &req); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *ContactHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"}); return }
	if err := h.svc.Delete(id); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "contact deleted"})
}

func (h *ContactHandler) Export(c *gin.Context) {
	format := c.DefaultQuery("format", "json")
	resp, err := h.svc.Export(format)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, resp)
}

func (h *ContactHandler) Stats(c *gin.Context) {
	stats, err := h.svc.GetStats()
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"success": true, "data": stats})
}

func (h *ContactHandler) BatchCreate(c *gin.Context) {
	var req model.BatchCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	result, err := h.svc.BatchCreate(&req)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": result})
}
