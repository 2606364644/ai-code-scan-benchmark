package service

import (
	"fmt"

	"github.com/example/golang-D-2/internal/app/model"
	"github.com/example/golang-D-2/internal/app/repository"
	"github.com/example/golang-D-2/internal/app/util"
)

type CDNHandlerFunc func(req *model.CDNRequestPayload) (map[string]interface{}, error)

type CDNDispatchService struct {
	imageProxySvc *ImageProxyService
	cacheSvc      *CacheService
	bandwidthSvc  *BandwidthService
	proxyRepo     *repository.ImageProxyRepository
}

func NewCDNDispatchService(
	imageProxySvc *ImageProxyService,
	cacheSvc *CacheService,
	bandwidthSvc *BandwidthService,
	proxyRepo *repository.ImageProxyRepository,
) *CDNDispatchService {
	return &CDNDispatchService{
		imageProxySvc: imageProxySvc,
		cacheSvc:      cacheSvc,
		bandwidthSvc:  bandwidthSvc,
		proxyRepo:     proxyRepo,
	}
}

func (s *CDNDispatchService) Handle(req *model.CDNRequestPayload) (map[string]interface{}, error) {

	if err := util.ValidateCDNRequestPayload(req.TenantID, req.RequestType, req.ProxyID); err != nil {
		return nil, err
	}
	if err := util.ValidateSourceURLScheme(req.SourceURL); err != nil {
		return nil, err
	}
	if err := util.ValidateQualityRange(req.Quality); err != nil {
		return nil, err
	}

	processorMap := map[string]CDNHandlerFunc{
		"fetch":     s.handleFetchRequest,
		"refresh":   s.handleRefreshRequest,
		"thumbnail": s.handleThumbnailRequest,
	}

	handler, ok := processorMap[req.RequestType]
	if !ok {
		return nil, fmt.Errorf("未知的 CDN 请求类型: %s", req.RequestType)
	}

	result, err := handler(req)
	if err != nil {
		return nil, err
	}

	if bytesOut, ok := result["size_bytes"].(int64); ok {
		_ = s.bandwidthSvc.RecordRequest(req.TenantID, 0, bytesOut, false)
	}

	return result, nil
}

func (s *CDNDispatchService) handleFetchRequest(req *model.CDNRequestPayload) (map[string]interface{}, error) {
	fetchReq := &model.FetchImageRequest{
		TenantID:     req.TenantID,
		Name:         fmt.Sprintf("cdn-fetch-%d", req.ProxyID),
		SourceURL:    req.SourceURL,
		OutputFormat: req.OutputFormat,
		Quality:      req.Quality,
		CacheSeconds: model.DefaultCacheSeconds,
	}

	cfg, err := s.imageProxySvc.CreateProxyConfig(fetchReq)
	if err != nil {
		return nil, fmt.Errorf("创建代理配置失败: %w", err)
	}

	cfg, err = s.imageProxySvc.FetchAndCache(cfg.ID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"proxy_id":     cfg.ID,
		"status":       cfg.Status,
		"content_type": cfg.ContentType,
		"size_bytes":   cfg.FileSizeBytes,
	}, nil
}

func (s *CDNDispatchService) handleRefreshRequest(req *model.CDNRequestPayload) (map[string]interface{}, error) {
	cfg, err := s.imageProxySvc.GetProxyConfig(req.ProxyID)
	if err != nil {
		return nil, fmt.Errorf("代理配置不存在: %w", err)
	}

	cfg, err = s.imageProxySvc.FetchAndCache(cfg.ID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"proxy_id":   cfg.ID,
		"status":     cfg.Status,
		"size_bytes": cfg.FileSizeBytes,
	}, nil
}

func (s *CDNDispatchService) handleThumbnailRequest(req *model.CDNRequestPayload) (map[string]interface{}, error) {
	preset := req.OutputFormat
	if preset == "" {
		preset = util.GetDefaultCDNPreset()
	}

	if !util.IsAllowedCDNPreset(preset) {
		return nil, fmt.Errorf("不支持的缩略图预设: %s", preset)
	}

	w, h, _ := util.GetCDNTransformDimensions(preset)

	entry, _, err := s.cacheSvc.GetOrCreate(req.TenantID, req.SourceURL, preset, req.Quality)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"cache_key":  entry.CacheKey,
		"status":     entry.Status,
		"preset":     preset,
		"width":      w,
		"height":     h,
		"size_bytes": entry.FileSizeBytes,
	}, nil
}
