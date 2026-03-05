package repository

import (
	"fmt"
	"time"

	"github.com/example/golang-D-2/internal/app/model"
	"gorm.io/gorm"
)

type CacheEntryRepository struct {
	db *gorm.DB
}

func NewCacheEntryRepository(db *gorm.DB) *CacheEntryRepository {
	return &CacheEntryRepository{db: db}
}

func (r *CacheEntryRepository) Create(entry *model.CacheEntry) error {
	return r.db.Create(entry).Error
}

func (r *CacheEntryRepository) FindByKey(cacheKey string) (*model.CacheEntry, error) {
	var entry model.CacheEntry
	if err := r.db.Where("cache_key = ?", cacheKey).First(&entry).Error; err != nil {
		return nil, fmt.Errorf("缓存记录不存在: %w", err)
	}
	return &entry, nil
}

func (r *CacheEntryRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.CacheEntry, error) {
	var entries []model.CacheEntry
	err := r.db.Where("tenant_id = ?", tenantID).
		Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&entries).Error
	return entries, err
}

func (r *CacheEntryRepository) FindExpired() ([]model.CacheEntry, error) {
	var entries []model.CacheEntry
	now := time.Now()
	err := r.db.Where("expires_at IS NOT NULL AND expires_at < ?", now).Find(&entries).Error
	return entries, err
}

func (r *CacheEntryRepository) Update(entry *model.CacheEntry) error {
	return r.db.Save(entry).Error
}

func (r *CacheEntryRepository) IncrHitCount(id uint) error {
	return r.db.Model(&model.CacheEntry{}).Where("id = ?", id).
		UpdateColumn("hit_count", gorm.Expr("hit_count + 1")).Error
}

func (r *CacheEntryRepository) Delete(id uint) error {
	return r.db.Delete(&model.CacheEntry{}, id).Error
}
