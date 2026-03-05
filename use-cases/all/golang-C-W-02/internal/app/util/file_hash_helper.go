package util

import (
	"crypto/md5"
	"crypto/sha256"
	"fmt"

	"github.com/example/golang-path-traversal-2/internal/app/model"
)

func ComputeMD5(data []byte) string {
	sum := md5.Sum(data)
	return fmt.Sprintf("%x", sum)
}

func ComputeSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return fmt.Sprintf("%x", sum)
}

func ValidateFileSize(size int64) error {
	if size <= 0 {
		return fmt.Errorf("文件大小必须大于 0")
	}
	if size > model.MaxSingleFileBytes {
		return fmt.Errorf("文件大小超过限制 %s", FormatFileSize(model.MaxSingleFileBytes))
	}
	return nil
}

func FormatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
