package model

import "time"

const (
	FeedStatusActive   = "active"
	FeedStatusInactive = "inactive"
	FeedStatusError    = "error"

	FeedTypeRSS  = "rss"
	FeedTypeAtom = "atom"
	FeedTypeJSON = "json"

	MaxFeedItems    = 100
	MaxFeedBodySize = 5 * 1024 * 1024
)

var AllowedSchemes = map[string]bool{
	"https": true,
}

var AllowedDomainSuffixes = []string{
	".news.com",
	".blog.io",
	".rss.org",
	".feed.net",
	".media.co",
}

var AllowedFeedTypes = map[string]bool{
	FeedTypeRSS:  true,
	FeedTypeAtom: true,
	FeedTypeJSON: true,
}

type FeedSource struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Name        string    `gorm:"size:128;not null" json:"name"`
	FeedURL     string    `gorm:"size:1024;not null" json:"feed_url"`
	FeedType    string    `gorm:"size:16;default:rss" json:"feed_type"`
	Description string    `gorm:"size:512" json:"description"`
	Status      string    `gorm:"size:32;default:active" json:"status"`
	LastFetchAt *time.Time `json:"last_fetch_at"`
	ItemCount   int       `gorm:"default:0" json:"item_count"`
	ErrorMsg    string    `gorm:"size:512" json:"error_msg,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type FeedItem struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	SourceID    uint      `gorm:"not null;index" json:"source_id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Title       string    `gorm:"size:512;not null" json:"title"`
	Link        string    `gorm:"size:1024" json:"link"`
	Description string    `gorm:"type:text" json:"description"`
	Author      string    `gorm:"size:128" json:"author"`
	PublishedAt *time.Time `json:"published_at"`
	GUID        string    `gorm:"size:512;uniqueIndex" json:"guid"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateFeedRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	FeedURL     string `json:"feed_url" binding:"required"`
	FeedType    string `json:"feed_type"`
	Description string `json:"description"`
}

type UpdateFeedRequest struct {
	Name        string `json:"name"`
	FeedURL     string `json:"feed_url"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type FetchFeedRequest struct {
	SourceID uint `json:"source_id" binding:"required"`
}

type FeedResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
