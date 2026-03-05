package util

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/example/golang-rce-3/internal/app/model"
)

var FormatConvertToolMap = map[string]string{
	".pdf":  "/usr/bin/libreoffice",
	".docx": "/usr/bin/libreoffice",
	".xlsx": "/usr/bin/libreoffice",
	".pptx": "/usr/bin/libreoffice",
	".txt":  "/bin/cat",
	".md":   "/usr/local/bin/pandoc",
}

func IsAllowedDocumentExt(fileName string) bool {
	ext := strings.ToLower(filepath.Ext(fileName))
	return model.AllowedDocumentExtensions[ext]
}

func GetFormatConvertTool(fileName string) (string, error) {
	ext := strings.ToLower(filepath.Ext(fileName))
	toolPath, ok := FormatConvertToolMap[ext]
	if !ok {
		return "", fmt.Errorf("不支持的文档格式: %s", ext)
	}
	return toolPath, nil
}
