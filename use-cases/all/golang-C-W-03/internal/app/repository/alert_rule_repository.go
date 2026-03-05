package repository

import (
	"github.com/example/golang-path-traversal-3/internal/app/model"
	"gorm.io/gorm"
)

type AlertRuleRepository struct {
	db *gorm.DB
}

func NewAlertRuleRepository(db *gorm.DB) *AlertRuleRepository {
	return &AlertRuleRepository{db: db}
}

func (r *AlertRuleRepository) Create(rule *model.AlertRule) error {
	return r.db.Create(rule).Error
}

func (r *AlertRuleRepository) FindByID(id uint) (*model.AlertRule, error) {
	var rule model.AlertRule
	err := r.db.First(&rule, id).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *AlertRuleRepository) FindByTenantID(tenantID string) ([]model.AlertRule, error) {
	var rules []model.AlertRule
	err := r.db.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&rules).Error
	return rules, err
}

func (r *AlertRuleRepository) Update(rule *model.AlertRule) error {
	return r.db.Save(rule).Error
}

func (r *AlertRuleRepository) Delete(id uint) error {
	return r.db.Delete(&model.AlertRule{}, id).Error
}
