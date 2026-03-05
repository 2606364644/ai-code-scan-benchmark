package util

import (
	"fmt"
	"time"

	"github.com/example/golang-path-traversal-1/internal/app/model"
)

func BuildPublishRecord(tenantID string, templateID uint, version, publishedBy string) *model.PublishRecord {
	now := time.Now()
	return &model.PublishRecord{
		TenantID:    SanitizeTenantID(tenantID),
		TemplateID:  templateID,
		Version:     version,
		PublishedBy: publishedBy,
		Status:      model.PublishStatusPublished,
		PublishedAt: &now,
	}
}

func ValidatePublishVersion(version string) error {
	if len(version) > 32 {
		return fmt.Errorf("版本号超过最大长度 32")
	}
	return nil
}
