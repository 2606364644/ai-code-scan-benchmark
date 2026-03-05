package handler

import (
	"net/http"

	"cdnproxy01d/internal/model"
	"cdnproxy01d/internal/service"
	"cdnproxy01d/internal/util"

	"github.com/gin-gonic/gin"
)

type CDNHandler struct {
	cdnService *service.CDNService
}

func NewCDNHandler(s *service.CDNService) *CDNHandler {
	return &CDNHandler{cdnService: s}
}

func (h *CDNHandler) HandleProxy(c *gin.Context) {
	var req model.ProxyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := h.cdnService.Dispatch(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *CDNHandler) GetCache(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cache key required"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"key":     key,
		"message": "cache lookup completed",
	})
}

func (h *CDNHandler) HandleAsset(c *gin.Context) {
	var req model.AssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cleanTags := util.SanitizeTagList(req.Tags)
	req.Tags = cleanTags

	resultCh := make(chan model.AssetResponse, 1)
	err := h.cdnService.LoadAsset(&req, func(assetURL string, data []byte, loadErr error) {
		if loadErr != nil {
			resultCh <- model.AssetResponse{
				Success:  false,
				AssetURL: assetURL,
				Message:  loadErr.Error(),
			}
			return
		}
		resultCh <- model.AssetResponse{
			Success:  true,
			AssetURL: assetURL,
			Size:     len(data),
			Message:  "asset loaded successfully",
		}
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result := <-resultCh
	if !result.Success {
		c.JSON(http.StatusBadGateway, result)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *CDNHandler) HandleBatch(c *gin.Context) {
	var req model.BatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(req.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "items cannot be empty"})
		return
	}
	if len(req.Items) > 50 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "batch size cannot exceed 50"})
		return
	}
	results := h.cdnService.LoadAssetBatch(req.Items)
	successCount := 0
	for _, r := range results {
		if r.Success {
			successCount++
		}
	}
	c.JSON(http.StatusOK, model.BatchResponse{
		Success:      true,
		TotalCount:   len(results),
		SuccessCount: successCount,
		FailCount:    len(results) - successCount,
		Results:      results,
	})
}
