package controller

import (
	"net/http"
	"time"

	"github.com/example/golang-D-2/internal/app/model"
	"github.com/example/golang-D-2/internal/app/service"
	"github.com/gin-gonic/gin"
)

type BandwidthStatController struct {
	svc *service.BandwidthService
}

func NewBandwidthStatController(svc *service.BandwidthService) *BandwidthStatController {
	return &BandwidthStatController{svc: svc}
}

func (c *BandwidthStatController) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/cdn/stats/bandwidth", c.GetBandwidthStats)
}

func (c *BandwidthStatController) GetBandwidthStats(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "tenant_id 不能为空"})
		return
	}

	period := ctx.Query("period")
	if period == "" {
		period = model.BandwidthPeriodHourly
	}

	if !model.AllowedBandwidthPeriods[period] {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "不支持的统计周期: " + period})
		return
	}

	now := time.Now()
	var from, to time.Time

	switch period {
	case model.BandwidthPeriodHourly:
		from = now.Add(-24 * time.Hour)
		to = now
		stats, err := c.svc.GetHourlyStats(tenantID, from, to)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"code": 200, "message": "ok", "data": stats})
	case model.BandwidthPeriodDaily:
		from = now.AddDate(0, 0, -30)
		to = now
		stats, err := c.svc.GetDailyStats(tenantID, from, to)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"code": 200, "message": "ok", "data": stats})
	default:
		stat, err := c.svc.GetTotalStats(tenantID)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"code": 200, "message": "ok", "data": c.svc.FormatStats(stat)})
	}
}
