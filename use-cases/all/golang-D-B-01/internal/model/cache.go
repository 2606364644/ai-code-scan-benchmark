package model

import "time"

type CacheEntry struct {
	Key         string    `json:"key"`
	Data        []byte    `json:"-"`
	ContentType string    `json:"content_type"`
	Size        int       `json:"size"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	HitCount    int       `json:"hit_count"`
}

type CDNConfig struct {
	AllowedDomains []string `json:"allowed_domains"`
	MaxCacheSize   int      `json:"max_cache_size"`
	CacheTTL       int      `json:"cache_ttl"`
	TimeoutSeconds int      `json:"timeout_seconds"`
}
