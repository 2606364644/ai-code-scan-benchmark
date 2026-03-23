package util

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"github.com/example/golang-D-2/internal/app/model"
)

func BuildCacheKey(sourceURL, outputFormat string, quality int) string {
	raw := fmt.Sprintf("%s|%s|%d", strings.ToLower(sourceURL), outputFormat, quality)
	hash := sha256.Sum256([]byte(raw))
	return fmt.Sprintf("%x", hash)
}

func ComputeCacheExpiry(cacheSeconds int) *time.Time {
	if cacheSeconds <= 0 {
		cacheSeconds = model.DefaultCacheSeconds
	}
	if cacheSeconds > model.MaxCacheDuration {
		cacheSeconds = model.MaxCacheDuration
	}
	expiry := time.Now().Add(time.Duration(cacheSeconds) * time.Second)
	return &expiry
}

func IsCacheEntryValid(entry *model.CacheEntry) bool {
	if entry.Status != model.CacheStatusHit {
		return false
	}
	if entry.ExpiresAt != nil && entry.ExpiresAt.Before(time.Now()) {
		return false
	}
	return true
}

func GetCDNTransformDimensions(preset string) (int, int, bool) {
	dims, ok := model.CDNTransformPresets[preset]
	if !ok {
		return 0, 0, false
	}
	return dims[0], dims[1], true
}

func FormatBandwidthBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
