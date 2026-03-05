package controller

import (
	"net/http"
	"strconv"

	"github.com/example/golang-D-2/internal/app/service"
	"github.com/gin-gonic/gin"
)

type CacheController struct {
	cacheSvc     *service.CacheService
	bandwidthSvc *service.BandwidthService
}

func NewCacheController(cacheSvc *service.CacheService, bandwidthSvc *service.BandwidthService) *CacheController {
	return &CacheController{
		cacheSvc:     cacheSvc,
		bandwidthSvc: bandwidthSvc,
	}
}

func (c *CacheController) RegisterRoutes(r *gin.RouterGroup) {
	g := r.Group("/cdn/caches")
	g.GET("", c.ListCacheEntries)
	g.DELETE("/evict", c.EvictExpiredCaches)
	g.GET("/stats", c.GetBandwidthStats)
}

func (c *CacheController) ListCacheEntries(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id 不能为空"})
		return
	}

	limit := 20
	offset := 0
	if l := ctx.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}
	if o := ctx.Query("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	entries, err := c.cacheSvc.ListCacheEntries(tenantID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": entries, "limit": limit, "offset": offset})
}

func (c *CacheController) EvictExpiredCaches(ctx *gin.Context) {
	count, err := c.cacheSvc.EvictExpired()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"evicted_count": count})
}

func (c *CacheController) GetBandwidthStats(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id 不能为空"})
		return
	}

	stat, err := c.bandwidthSvc.GetTotalStats(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": c.bandwidthSvc.FormatStats(stat)})
}
