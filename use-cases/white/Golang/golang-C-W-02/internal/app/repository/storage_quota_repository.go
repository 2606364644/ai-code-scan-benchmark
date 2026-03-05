package repository

import (
	"github.com/example/golang-path-traversal-2/internal/app/model"
	"gorm.io/gorm"
)

type StorageQuotaRepository struct {
	db *gorm.DB
}

func NewStorageQuotaRepository(db *gorm.DB) *StorageQuotaRepository {
	return &StorageQuotaRepository{db: db}
}

func (r *StorageQuotaRepository) FindByTenantID(tenantID string) (*model.StorageQuota, error) {
	var q model.StorageQuota
	err := r.db.Where("tenant_id = ?", tenantID).First(&q).Error
	if err != nil {
		return nil, err
	}
	return &q, nil
}

func (r *StorageQuotaRepository) Create(q *model.StorageQuota) error {
	return r.db.Create(q).Error
}

func (r *StorageQuotaRepository) UpdateUsedBytes(tenantID string, delta int64) error {
	return r.db.Model(&model.StorageQuota{}).
		Where("tenant_id = ?", tenantID).
		UpdateColumn("used_bytes", gorm.Expr("used_bytes + ?", delta)).Error
}
