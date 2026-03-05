package service

import (
	"fmt"
	"strings"

	"github.com/example/golang-path-traversal-3/internal/app/model"
	"github.com/example/golang-path-traversal-3/internal/app/repository"
	"github.com/example/golang-path-traversal-3/internal/app/util"
)

type AlertRuleService struct {
	ruleRepo *repository.AlertRuleRepository
}

func NewAlertRuleService(ruleRepo *repository.AlertRuleRepository) *AlertRuleService {
	return &AlertRuleService{ruleRepo: ruleRepo}
}

func (s *AlertRuleService) CreateRule(req *model.CreateAlertRuleRequest) (*model.AlertRule, error) {
	if !model.AllowedAlertTypes[req.AlertType] {
		return nil, fmt.Errorf("不支持的告警类型: %s", req.AlertType)
	}

	severity := req.Severity
	if severity == "" {
		severity = model.AlertSeverityMedium
	}
	if !model.AllowedAlertSeverities[severity] {
		return nil, fmt.Errorf("不支持的告警级别: %s", severity)
	}

	cleanTenantID := util.SanitizeTenantID(req.TenantID)
	if cleanTenantID == "" {
		return nil, fmt.Errorf("无效的 tenant_id")
	}

	rule := &model.AlertRule{
		TenantID:  cleanTenantID,
		Name:      strings.TrimSpace(req.Name),
		AlertType: req.AlertType,
		Severity:  severity,
		Pattern:   strings.TrimSpace(req.Pattern),
		Threshold: req.Threshold,
		Enabled:   true,
	}

	if err := s.ruleRepo.Create(rule); err != nil {
		return nil, fmt.Errorf("创建告警规则失败: %w", err)
	}
	return rule, nil
}

func (s *AlertRuleService) GetRule(id uint) (*model.AlertRule, error) {
	return s.ruleRepo.FindByID(id)
}

func (s *AlertRuleService) ListRules(tenantID string) ([]model.AlertRule, error) {
	cleanTenantID := util.SanitizeTenantID(tenantID)
	return s.ruleRepo.FindByTenantID(cleanTenantID)
}

func (s *AlertRuleService) UpdateRule(id uint, req *model.CreateAlertRuleRequest) (*model.AlertRule, error) {
	rule, err := s.ruleRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("告警规则不存在: %w", err)
	}

	if req.AlertType != "" {
		if !model.AllowedAlertTypes[req.AlertType] {
			return nil, fmt.Errorf("不支持的告警类型: %s", req.AlertType)
		}
		rule.AlertType = req.AlertType
	}
	if req.Severity != "" {
		if !model.AllowedAlertSeverities[req.Severity] {
			return nil, fmt.Errorf("不支持的告警级别: %s", req.Severity)
		}
		rule.Severity = req.Severity
	}
	if req.Name != "" {
		rule.Name = strings.TrimSpace(req.Name)
	}
	if req.Pattern != "" {
		rule.Pattern = strings.TrimSpace(req.Pattern)
	}
	if req.Threshold > 0 {
		rule.Threshold = req.Threshold
	}

	if err := s.ruleRepo.Update(rule); err != nil {
		return nil, fmt.Errorf("更新告警规则失败: %w", err)
	}
	return rule, nil
}

func (s *AlertRuleService) DeleteRule(id uint) error {
	return s.ruleRepo.Delete(id)
}
