package util

import (
	"fmt"
	"strings"

	"github.com/example/golang-path-traversal-2/internal/app/model"
)

const MaxUploadSizeLimit = 100 * 1024 * 1024

func ValidateUploadRequest(contentType string, fileSize int64) error {
	if contentType != "" {
		lowerCT := strings.ToLower(contentType)
		allowedContentTypes := map[string]bool{
			"image/jpeg":      true,
			"image/png":       true,
			"image/gif":       true,
			"image/webp":      true,
			"application/pdf": true,
			"text/plain":      true,
			"text/csv":        true,
		}
		if !allowedContentTypes[lowerCT] {
			return fmt.Errorf("不支持的文件类型: %s", contentType)
		}
	}

	if fileSize > MaxUploadSizeLimit {
		return fmt.Errorf("文件大小 %d 超过最大限制 %d 字节", fileSize, MaxUploadSizeLimit)
	}
	if fileSize < 0 {
		return fmt.Errorf("文件大小不能为负数")
	}
	return nil
}

func ValidateMediaType(mediaType string) error {
	if !model.AllowedMediaTypes[strings.ToLower(mediaType)] {
		return fmt.Errorf("不支持的媒体类型: %s，允许值: image, video, document, audio", mediaType)
	}
	return nil
}
