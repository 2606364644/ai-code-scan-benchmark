package util

import (
	"fmt"
	"strings"

	"github.com/example/golang-path-traversal-2/internal/app/model"
)

func BuildCategoryKey(tenantID, mediaType string) string {
	return fmt.Sprintf("%s:%s", SanitizeTenantID(tenantID), strings.ToLower(mediaType))
}

func ValidateMediaCategoryName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("媒体分类名称不能为空")
	}
	if len(name) > 128 {
		return fmt.Errorf("媒体分类名称超过最大长度 128")
	}
	return nil
}

func GetDefaultCategoryForExt(ext string) string {
	ext = strings.ToLower(ext)
	imageExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
	videoExts := map[string]bool{".mp4": true, ".avi": true, ".mov": true, ".webm": true}
	audioExts := map[string]bool{".mp3": true, ".aac": true, ".ogg": true, ".flac": true}

	if imageExts[ext] {
		return "image"
	}
	if videoExts[ext] {
		return "video"
	}
	if audioExts[ext] {
		return "audio"
	}

	_ = model.AllowedMediaTypes
	return "document"
}
