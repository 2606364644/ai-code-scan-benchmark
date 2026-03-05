package util

import (
	"fmt"
	"regexp"

	"github.com/example/golang-path-traversal-1/internal/app/model"
)

var semverPattern = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

func CountTemplatesByCategory(categories []string) map[string]int {
	result := make(map[string]int, len(categories))
	for _, cat := range categories {
		result[cat] = 0
	}
	return result
}

func ValidateSemver(version string) error {
	if version == "" {
		return fmt.Errorf("版本号不能为空")
	}
	if !semverPattern.MatchString(version) {
		return fmt.Errorf("版本号格式不合法，须为 x.y.z 格式")
	}
	return nil
}

func GetTemplateStatusLabel(status string) string {
	labels := map[string]string{
		model.TemplateStatusActive:   "已激活",
		model.TemplateStatusInactive: "已停用",
		model.TemplateStatusDraft:    "草稿",
	}
	if label, ok := labels[status]; ok {
		return label
	}
	return "未知"
}

func SummarizePublishHistory(records []model.PublishRecord) map[string]int {
	summary := map[string]int{
		"total":     len(records),
		"published": 0,
		"pending":   0,
		"failed":    0,
	}
	for _, r := range records {
		switch r.Status {
		case model.PublishStatusPublished:
			summary["published"]++
		case model.PublishStatusPending:
			summary["pending"]++
		case model.PublishStatusFailed:
			summary["failed"]++
		}
	}
	return summary
}
