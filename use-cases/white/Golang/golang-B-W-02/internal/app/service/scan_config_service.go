package service

import (
	"fmt"

	"github.com/example/golang-rce-2/internal/app/model"
	"github.com/example/golang-rce-2/internal/app/repository"
	"github.com/example/golang-rce-2/internal/app/util"
)

type ScanConfigService struct {
	repo *repository.ScanConfigRepository
}

func NewScanConfigService(repo *repository.ScanConfigRepository) *ScanConfigService {
	return &ScanConfigService{repo: repo}
}

func (s *ScanConfigService) CreateConfig(req *model.CreateScanConfigRequest) (*model.ScanConfig, error) {
	if !model.AllowedScanTypes[req.ScanType] {
		return nil, fmt.Errorf("不支持的扫描类型: %s", req.ScanType)
	}

	ruleset := req.Ruleset
	if ruleset == "" {
		ruleset = "default"
	}
	if !model.AllowedRulesets[ruleset] {
		return nil, fmt.Errorf("不支持的规则集: %s", ruleset)
	}

	cfg := &model.ScanConfig{
		TenantID: util.SanitizeTenantID(req.TenantID),
		Name:     req.Name,
		ScanType: req.ScanType,
		Ruleset:  ruleset,
		Enabled:  true,
	}

	if err := s.repo.Create(cfg); err != nil {
		return nil, fmt.Errorf("创建扫描配置失败: %w", err)
	}
	return cfg, nil
}

func (s *ScanConfigService) GetConfig(id uint) (*model.ScanConfig, error) {
	cfg, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("扫描配置不存在: %w", err)
	}
	return cfg, nil
}

func (s *ScanConfigService) ListConfigs(tenantID string) ([]model.ScanConfig, error) {
	cleanTenantID := util.SanitizeTenantID(tenantID)
	return s.repo.FindByTenantID(cleanTenantID)
}

func (s *ScanConfigService) UpdateConfig(id uint, req *model.CreateScanConfigRequest) (*model.ScanConfig, error) {
	cfg, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("扫描配置不存在: %w", err)
	}

	if !model.AllowedScanTypes[req.ScanType] {
		return nil, fmt.Errorf("不支持的扫描类型: %s", req.ScanType)
	}

	ruleset := req.Ruleset
	if ruleset == "" {
		ruleset = "default"
	}
	if !model.AllowedRulesets[ruleset] {
		return nil, fmt.Errorf("不支持的规则集: %s", ruleset)
	}

	cfg.Name = req.Name
	cfg.ScanType = req.ScanType
	cfg.Ruleset = ruleset

	if err := s.repo.Update(cfg); err != nil {
		return nil, fmt.Errorf("更新扫描配置失败: %w", err)
	}
	return cfg, nil
}

func (s *ScanConfigService) DeleteConfig(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return fmt.Errorf("扫描配置不存在: %w", err)
	}
	return s.repo.Delete(id)
}
