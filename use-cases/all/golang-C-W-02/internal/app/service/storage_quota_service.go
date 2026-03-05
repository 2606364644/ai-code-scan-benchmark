package service

import (
	"fmt"

	"github.com/example/golang-path-traversal-2/internal/app/model"
	"github.com/example/golang-path-traversal-2/internal/app/repository"
	"github.com/example/golang-path-traversal-2/internal/app/util"
	"gorm.io/gorm"
)

type StorageQuotaService struct {
	quotaRepo *repository.StorageQuotaRepository
}

func NewStorageQuotaService(quotaRepo *repository.StorageQuotaRepository) *StorageQuotaService {
	return &StorageQuotaService{quotaRepo: quotaRepo}
}

func (s *StorageQuotaService) CheckAndReserve(tenantID string, fileSizeBytes int64) error {
	if err := util.ValidateFileSize(fileSizeBytes); err != nil {
		return err
	}

	cleanTenantID := util.SanitizeTenantID(tenantID)
	quota, err := s.quotaRepo.FindByTenantID(cleanTenantID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			quota = &model.StorageQuota{
				TenantID:   cleanTenantID,
				UsedBytes:  0,
				QuotaBytes: model.DefaultQuotaBytes,
			}
			if createErr := s.quotaRepo.Create(quota); createErr != nil {
				return fmt.Errorf("初始化配额失败: %w", createErr)
			}
		} else {
			return fmt.Errorf("查询配额失败: %w", err)
		}
	}

	if quota.UsedBytes+fileSizeBytes > quota.QuotaBytes {
		return fmt.Errorf("存储配额不足，已用 %s，上限 %s",
			util.FormatFileSize(quota.UsedBytes),
			util.FormatFileSize(quota.QuotaBytes))
	}

	return s.quotaRepo.UpdateUsedBytes(cleanTenantID, fileSizeBytes)
}

func (s *StorageQuotaService) Release(tenantID string, fileSizeBytes int64) error {
	cleanTenantID := util.SanitizeTenantID(tenantID)
	return s.quotaRepo.UpdateUsedBytes(cleanTenantID, -fileSizeBytes)
}

func (s *StorageQuotaService) GetQuota(tenantID string) (*model.StorageQuota, error) {
	cleanTenantID := util.SanitizeTenantID(tenantID)
	quota, err := s.quotaRepo.FindByTenantID(cleanTenantID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return &model.StorageQuota{
				TenantID:   cleanTenantID,
				UsedBytes:  0,
				QuotaBytes: model.DefaultQuotaBytes,
			}, nil
		}
		return nil, fmt.Errorf("查询配额失败: %w", err)
	}
	return quota, nil
}
