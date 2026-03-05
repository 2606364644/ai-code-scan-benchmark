package util

import (
	"fmt"

	"github.com/example/golang-D-3/internal/app/model"
)

func ValidateFeedCategory(category string) error {
	if !model.AllowedFeedCategories[category] {
		return fmt.Errorf("不支持的分类: %s，可选值: tech, news, blog, podcast, video", category)
	}
	return nil
}

func FormatFeedItemCount(count int) string {
	if count == 0 {
		return "暂无条目"
	}
	if count >= 1000 {
		return fmt.Sprintf("%.1fk 条", float64(count)/1000)
	}
	return fmt.Sprintf("%d 条", count)
}

func BuildFeedSummary(sourceCount, itemCount int) map[string]interface{} {
	return map[string]interface{}{
		"source_count":      sourceCount,
		"item_count":        itemCount,
		"item_count_fmt":    FormatFeedItemCount(itemCount),
		"sources_with_items": sourceCount,
	}
}
