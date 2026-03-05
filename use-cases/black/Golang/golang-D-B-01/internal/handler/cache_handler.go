package handler

import (
	"net/http"

	"cdnproxy01d/internal/client"
	"cdnproxy01d/internal/util"

	"github.com/gin-gonic/gin"
)

type CacheHandler struct {
	cacheClient *client.CacheClient
}

func NewCacheHandler(cc *client.CacheClient) *CacheHandler {
	return &CacheHandler{cacheClient: cc}
}

func (h *CacheHandler) GetStats(c *gin.Context) {
	stats := h.cacheClient.Stats()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"stats":   stats,
	})
}

func (h *CacheHandler) FlushCache(c *gin.Context) {
	removed := h.cacheClient.Flush()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "cache flushed",
		"removed": removed,
	})
}

func (h *CacheHandler) ListKeys(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"keys":    []string{},
	})
}

func (h *CacheHandler) GetEntry(c *gin.Context) {
	rawKey := c.Param("key")
	if rawKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "key is required"})
		return
	}
	key := util.SanitizeCacheKey(rawKey)
	if key == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid cache key format"})
		return
	}
	entry, ok := h.cacheClient.Get(key)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"key":     key,
			"message": "cache entry not found or expired",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success":      true,
		"key":          entry.Key,
		"size":         entry.Size,
		"content_type": entry.ContentType,
		"created_at":   entry.CreatedAt,
		"expires_at":   entry.ExpiresAt,
		"hit_count":    entry.HitCount,
	})
}
