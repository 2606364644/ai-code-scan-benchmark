package service

import (
	"encoding/base64"
	"fmt"
	"time"

	"cdnproxy01d/internal/client"
	"cdnproxy01d/internal/model"
	"cdnproxy01d/internal/util"
)

type opFunc func(req *model.ProxyRequest) (*model.ProxyResponse, error)

type AssetCallback func(assetURL string, data []byte, err error)

type CDNService struct {
	client   *client.HTTPClient
	opRoutes map[string]opFunc
}

func NewCDNService(c *client.HTTPClient) *CDNService {
	s := &CDNService{client: c}
	s.opRoutes = map[string]opFunc{
		"fetch":       s.handleFetch,
		"prefetch":    s.handlePrefetch,
		"invalidate":  s.handleInvalidate,
		"stats":       s.handleStats,
		"purge":       s.handlePurge,
		"warmup":      s.handleWarmup,
		"healthcheck": s.handleHealthcheck,
	}
	return s
}

func (s *CDNService) Dispatch(req *model.ProxyRequest) (*model.ProxyResponse, error) {
	handler, ok := s.opRoutes[req.OpType]
	if !ok {
		return nil, fmt.Errorf("unknown op_type: %s", req.OpType)
	}
	return handler(req)
}

func (s *CDNService) handleFetch(req *model.ProxyRequest) (*model.ProxyResponse, error) {
	if req.TargetURL == "" {
		return nil, fmt.Errorf("target_url is required for fetch op")
	}
	if !util.ValidateURLContains(req.TargetURL) {
		return nil, fmt.Errorf("URL must be from cdn.example.com")
	}
	data, err := s.client.FetchDirect(req.TargetURL)
	if err != nil {
		return nil, fmt.Errorf("fetch failed: %w", err)
	}
	return &model.ProxyResponse{
		Success: true,
		OpType:  "fetch",
		Data:    base64.StdEncoding.EncodeToString(data),
		Size:    len(data),
		Message: "fetched successfully",
	}, nil
}

func (s *CDNService) handlePrefetch(req *model.ProxyRequest) (*model.ProxyResponse, error) {
	if req.TargetURL == "" {
		return nil, fmt.Errorf("target_url is required for prefetch op")
	}
	data, err := s.client.FetchWithHostValidation(req.TargetURL)
	if err != nil {
		return nil, fmt.Errorf("prefetch failed: %w", err)
	}
	return &model.ProxyResponse{
		Success: true,
		OpType:  "prefetch",
		Size:    len(data),
		Message: "prefetch completed",
	}, nil
}

func (s *CDNService) handleInvalidate(req *model.ProxyRequest) (*model.ProxyResponse, error) {
	if req.CacheKey == "" {
		return nil, fmt.Errorf("cache_key is required for invalidate op")
	}
	return &model.ProxyResponse{
		Success: true,
		OpType:  "invalidate",
		Message: fmt.Sprintf("cache key %s invalidated", req.CacheKey),
	}, nil
}

func (s *CDNService) handleStats(_ *model.ProxyRequest) (*model.ProxyResponse, error) {
	return &model.ProxyResponse{
		Success: true,
		OpType:  "stats",
		Message: "stats retrieved",
	}, nil
}

func (s *CDNService) handlePurge(req *model.ProxyRequest) (*model.ProxyResponse, error) {
	if req.CacheKey == "" && req.TargetURL == "" {
		return nil, fmt.Errorf("cache_key or target_url is required for purge op")
	}
	key := req.CacheKey
	if key == "" {
		key = req.TargetURL
	}
	return &model.ProxyResponse{
		Success: true,
		OpType:  "purge",
		Message: fmt.Sprintf("purged: %s", key),
	}, nil
}

func (s *CDNService) handleWarmup(req *model.ProxyRequest) (*model.ProxyResponse, error) {
	if req.TargetURL == "" {
		return nil, fmt.Errorf("target_url is required for warmup op")
	}
	if !util.ValidateCDNHost(req.TargetURL) {
		return nil, fmt.Errorf("warmup target must be a CDN host with HTTPS")
	}
	data, err := s.client.FetchWithHostValidation(req.TargetURL)
	if err != nil {
		return nil, fmt.Errorf("warmup failed: %w", err)
	}
	return &model.ProxyResponse{
		Success: true,
		OpType:  "warmup",
		Size:    len(data),
		Message: "cache warmed up successfully",
	}, nil
}

func (s *CDNService) handleHealthcheck(_ *model.ProxyRequest) (*model.ProxyResponse, error) {
	results := make(map[string]bool)
	for _, host := range []string{
		"https://cdn.example.com/health",
		"https://static.example.com/health",
		"https://assets.example.com/health",
	} {
		_, _, err := s.client.HeadRequest(host)
		results[host] = err == nil
	}
	allOK := true
	for _, ok := range results {
		if !ok {
			allOK = false
			break
		}
	}
	return &model.ProxyResponse{
		Success: allOK,
		OpType:  "healthcheck",
		Message: "CDN health check completed",
	}, nil
}

func (s *CDNService) LoadAsset(req *model.AssetRequest, cb AssetCallback) error {
	if req.AssetURL == "" {
		return fmt.Errorf("asset_url is required")
	}
	if !util.ValidateCDNHost(req.AssetURL) {
		return fmt.Errorf("asset_url must use HTTPS and be a CDN host")
	}
	go func() {
		data, err := s.client.FetchWithRetry(req.AssetURL, 3)
		cb(req.AssetURL, data, err)
	}()
	return nil
}

func (s *CDNService) LoadAssetBatch(items []model.BatchItem) []model.BatchItemResult {
	results := make([]model.BatchItemResult, len(items))
	type work struct {
		idx  int
		item model.BatchItem
	}
	workCh := make(chan work, len(items))
	for i, item := range items {
		workCh <- work{idx: i, item: item}
	}
	close(workCh)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for w := range workCh {
			i, item := w.idx, w.item
			if !util.ValidateCDNHost(item.TargetURL) {
				results[i] = model.BatchItemResult{
					ID:      item.ID,
					Success: false,
					Error:   "invalid CDN URL",
				}
				continue
			}
			data, err := s.client.FetchWithHostValidation(item.TargetURL)
			if err != nil {
				results[i] = model.BatchItemResult{
					ID:      item.ID,
					Success: false,
					Error:   err.Error(),
				}
			} else {
				results[i] = model.BatchItemResult{
					ID:      item.ID,
					Success: true,
					Size:    len(data),
				}
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	<-done
	return results
}
