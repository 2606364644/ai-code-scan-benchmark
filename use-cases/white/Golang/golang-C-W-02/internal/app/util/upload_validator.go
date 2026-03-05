package util

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/example/golang-path-traversal-2/internal/app/model"
)

func ValidateUploadFileName(fileName string) (string, error) {
	fileName = strings.TrimSpace(fileName)
	if fileName == "" {
		return "", fmt.Errorf("文件名不能为空")
	}
	if len(fileName) > 256 {
		return "", fmt.Errorf("文件名超过最大长度")
	}

	if strings.Contains(fileName, "..") {
		return "", fmt.Errorf("文件名不能包含 ..")
	}
	if strings.ContainsAny(fileName, "/\\:*?\"<>|") {
		return "", fmt.Errorf("文件名包含非法字符")
	}

	baseName := strings.TrimSuffix(fileName, filepath.Ext(fileName))
	for _, ch := range baseName {
		if !strings.ContainsRune(model.AllowedFileNameChars, ch) {
			return "", fmt.Errorf("文件名只允许字母、数字、连字符、下划线和点: 非法字符 '%c'", ch)
		}
	}

	ext := strings.ToLower(filepath.Ext(fileName))
	if ext == "" {
		return "", fmt.Errorf("文件名必须包含扩展名")
	}
	if !model.AllowedUploadExtensions[ext] {
		return "", fmt.Errorf("不允许上传的文件类型: %s", ext)
	}

	return fileName, nil
}

func BuildStoredPath(tenantID, userID, storedName string) string {
	return filepath.Join(model.UploadRootDir, sanitizePathSegment(tenantID), sanitizePathSegment(userID), storedName)
}

func sanitizePathSegment(s string) string {
	s = strings.TrimSpace(s)
	var sb strings.Builder
	for _, ch := range s {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' {
			sb.WriteRune(ch)
		}
	}
	return sb.String()
}

func SanitizeTenantID(tenantID string) string {
	return sanitizePathSegment(tenantID)
}

func SanitizeUserID(userID string) string {
	return sanitizePathSegment(userID)
}

func GetContentType(fileName string) string {
	ext := strings.ToLower(filepath.Ext(fileName))
	ctMap := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".gif":  "image/gif",
		".webp": "image/webp",
		".pdf":  "application/pdf",
		".doc":  "application/msword",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".xls":  "application/vnd.ms-excel",
		".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		".txt":  "text/plain",
		".csv":  "text/csv",
	}
	if ct, ok := ctMap[ext]; ok {
		return ct
	}
	return "application/octet-stream"
}

func IsImageFile(fileName string) bool {
	ext := strings.ToLower(filepath.Ext(fileName))
	imageExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
	return imageExts[ext]
}
