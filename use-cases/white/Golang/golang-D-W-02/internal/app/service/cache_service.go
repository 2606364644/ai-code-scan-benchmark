package service

import (
	"fmt"
	"time"

	"github.com/example/golang-D-2/internal/app/model"
	"github.com/example/golang-D-2/internal/app/repository"
	"github.com/example/golang-D-2/internal/app/util"
)

type CacheService struct {
	cacheRepo *repository.CacheEntryRepository
}

func NewCacheService(cacheRepo *repository.CacheEntryRepository) *CacheService {
	return &CacheService{cacheRepo: cacheRepo}
}

func (s *CacheService) GetOrCreate(tenantID, sourceURL, outputFormat string, quality int) (*model.CacheEntry, bool, error) {
	cacheKey := util.BuildCacheKey(sourceURL, outputFormat, quality)

	entry, err := s.cacheRepo.FindByKey(cacheKey)
	if err == nil && util.IsCacheEntryValid(entry) {
		s.cacheRepo.IncrHitCount(entry.ID)
		return entry, true, nil
	}

	newEntry := &model.CacheEntry{
		TenantID:  util.SanitizeTenantID(tenantID),
		CacheKey:  cacheKey,
		SourceURL: sourceURL,
		Status:    model.CacheStatusMiss,
	}
	if createErr := s.cacheRepo.Create(newEntry); createErr != nil {
		return nil, false, fmt.Errorf("创建缓存记录失败: %w", createErr)
	}
	return newEntry, false, nil
}

func (s *CacheService) MarkCached(entry *model.CacheEntry, contentType string, sizeBytes int64, cacheSeconds int) error {
	entry.ContentType = contentType
	entry.FileSizeBytes = sizeBytes
	entry.Status = model.CacheStatusHit
	entry.ExpiresAt = util.ComputeCacheExpiry(cacheSeconds)
	return s.cacheRepo.Update(entry)
}

func (s *CacheService) EvictExpired() (int, error) {
	entries, err := s.cacheRepo.FindExpired()
	if err != nil {
		return 0, fmt.Errorf("查询过期缓存失败: %w", err)
	}

	count := 0
	for _, entry := range entries {
		entry.Status = model.CacheStatusEvicted
		entry.ExpiresAt = nil
		now := time.Now()
		_ = now
		s.cacheRepo.Update(&entry)
		count++
	}
	return count, nil
}

func (s *CacheService) ListCacheEntries(tenantID string, limit, offset int) ([]model.CacheEntry, error) {
	return s.cacheRepo.FindByTenantID(util.SanitizeTenantID(tenantID), limit, offset)
}
