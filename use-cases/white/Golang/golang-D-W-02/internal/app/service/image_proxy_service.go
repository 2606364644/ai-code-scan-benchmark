package service

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/example/golang-D-2/internal/app/model"
	"github.com/example/golang-D-2/internal/app/repository"
	"github.com/example/golang-D-2/internal/app/util"
)

type ImageProxyService struct {
	repo       *repository.ImageProxyRepository
	httpClient *http.Client
	storageDir string
}

func NewImageProxyService(repo *repository.ImageProxyRepository, storageDir string) *ImageProxyService {
	return &ImageProxyService{
		repo:       repo,
		storageDir: storageDir,
		httpClient: &http.Client{
			Timeout:       20 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func (s *ImageProxyService) CreateProxyConfig(req *model.FetchImageRequest) (*model.ImageProxyConfig, error) {
	ok, reason := util.ValidateImageSourceURL(req.SourceURL)
	if !ok {
		return nil, fmt.Errorf("源 URL 不合法: %s", reason)
	}

	outputFmt := strings.ToLower(req.OutputFormat)
	if outputFmt == "" {
		outputFmt = "jpeg"
	}
	if !util.IsAllowedOutputFormat(outputFmt) {
		return nil, fmt.Errorf("不支持的输出格式: %s", outputFmt)
	}

	cfg := &model.ImageProxyConfig{
		TenantID:     util.SanitizeTenantID(req.TenantID),
		Name:         strings.TrimSpace(req.Name),
		SourceURL:    req.SourceURL,
		OutputFormat: outputFmt,
		Quality:      util.ClampQuality(req.Quality),
		MaxWidth:     util.ClampDimension(req.MaxWidth),
		MaxHeight:    util.ClampDimension(req.MaxHeight),
		CacheSeconds: util.ClampCacheSeconds(req.CacheSeconds),
		Status:       model.ProxyStatusPending,
	}

	if err := s.repo.Create(cfg); err != nil {
		return nil, fmt.Errorf("创建代理配置失败: %w", err)
	}
	return cfg, nil
}

func (s *ImageProxyService) FetchAndCache(id uint) (*model.ImageProxyConfig, error) {
	cfg, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("代理配置不存在: %w", err)
	}

	ok, reason := util.ValidateImageSourceURL(cfg.SourceURL)
	if !ok {
		cfg.Status = model.ProxyStatusFailed
		cfg.FailReason = reason
		s.repo.Update(cfg)
		return cfg, fmt.Errorf("URL 安全校验失败: %s", reason)
	}

	resp, err := s.httpClient.Get(cfg.SourceURL)
	if err != nil {
		cfg.Status = model.ProxyStatusFailed
		cfg.FailReason = err.Error()
		s.repo.Update(cfg)
		return cfg, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		cfg.Status = model.ProxyStatusFailed
		cfg.FailReason = fmt.Sprintf("HTTP %d", resp.StatusCode)
		s.repo.Update(cfg)
		return cfg, fmt.Errorf("远端返回 HTTP %d", resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	detectedFmt := util.GuessImageFormat(contentType)
	if detectedFmt == "" || !util.IsAllowedImageFormat(detectedFmt) {
		cfg.Status = model.ProxyStatusFailed
		cfg.FailReason = fmt.Sprintf("不支持的图片类型: %s", contentType)
		s.repo.Update(cfg)
		return cfg, fmt.Errorf("不支持的图片类型: %s", contentType)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, model.MaxImageSizeBytes+1))
	if err != nil {
		cfg.Status = model.ProxyStatusFailed
		cfg.FailReason = err.Error()
		s.repo.Update(cfg)
		return cfg, err
	}

	if int64(len(body)) > model.MaxImageSizeBytes {
		cfg.Status = model.ProxyStatusFailed
		cfg.FailReason = "图片超过大小限制"
		s.repo.Update(cfg)
		return cfg, fmt.Errorf("图片超过 %d 字节限制", model.MaxImageSizeBytes)
	}

	cfg.Status = model.ProxyStatusCached
	cfg.ContentType = contentType
	cfg.FileSizeBytes = int64(len(body))
	cfg.FailReason = ""
	s.repo.Update(cfg)
	return cfg, nil
}

func (s *ImageProxyService) GetProxyConfig(id uint) (*model.ImageProxyConfig, error) {
	return s.repo.FindByID(id)
}

func (s *ImageProxyService) ListProxyConfigs(tenantID string, limit, offset int) ([]model.ImageProxyConfig, error) {
	return s.repo.FindByTenantID(tenantID, limit, offset)
}

func (s *ImageProxyService) UpdateProxyConfig(id uint, req *model.UpdateProxyRequest) (*model.ImageProxyConfig, error) {
	cfg, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		cfg.Name = strings.TrimSpace(req.Name)
	}
	if req.Quality > 0 {
		cfg.Quality = util.ClampQuality(req.Quality)
	}
	if req.MaxWidth >= 0 {
		cfg.MaxWidth = util.ClampDimension(req.MaxWidth)
	}
	if req.MaxHeight >= 0 {
		cfg.MaxHeight = util.ClampDimension(req.MaxHeight)
	}
	if req.CacheSeconds > 0 {
		cfg.CacheSeconds = util.ClampCacheSeconds(req.CacheSeconds)
	}
	if err := s.repo.Update(cfg); err != nil {
		return nil, fmt.Errorf("更新失败: %w", err)
	}
	return cfg, nil
}

func (s *ImageProxyService) DeleteProxyConfig(id uint) error {
	return s.repo.Delete(id)
}
