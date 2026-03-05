package handler

import (
	"net/http"
	"strconv"
	"crmcontact01/internal/middleware"
	"crmcontact01/internal/model"
	"crmcontact01/internal/service"
	"github.com/gin-gonic/gin"
)

type NotesHandler struct { svc *service.NotesService }

func NewNotesHandler(svc *service.NotesService) *NotesHandler { return &NotesHandler{svc: svc} }

func (h *NotesHandler) GetNotes(c *gin.Context) {
	contactID, err := strconv.ParseInt(c.Param("contact_id"), 10, 64)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid contact_id"}); return }
	resp, err := h.svc.GetByContactID(contactID)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, resp)
}

func (h *NotesHandler) AddNote(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims == nil { c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"}); return }
	var req model.NoteCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	id, err := h.svc.Create(&req, claims.UserID)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusCreated, gin.H{"success": true, "id": id})
}

func (h *NotesHandler) UpdateNote(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims == nil { c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"}); return }
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"}); return }
	var req model.NoteUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	if err := h.svc.Update(id, &req, claims.UserID); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *NotesHandler) DeleteNote(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims == nil { c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"}); return }
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"}); return }
	if err := h.svc.Delete(id, claims.UserID); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"success": true})
}
