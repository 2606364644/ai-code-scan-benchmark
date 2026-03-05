package util

import (
	"fmt"
	"strings"

	"github.com/example/golang-rce-3/internal/app/model"
)

func ValidateProcessDocumentRequest(tenantID, operation string, documentID uint) error {
	if strings.TrimSpace(tenantID) == "" {
		return fmt.Errorf("tenant_id 不能为空")
	}
	if !model.AllowedDocumentOperations[operation] {
		return fmt.Errorf("不支持的文档操作: %s，允许值: archive, version", operation)
	}
	if documentID == 0 {
		return fmt.Errorf("document_id 不能为 0")
	}
	return nil
}

func ValidateArchiveFormatForDoc(format string) error {
	return ValidateArchiveFormat(format)
}

func ValidateDocumentTitle(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return fmt.Errorf("文档标题不能为空")
	}
	if len(title) > 256 {
		return fmt.Errorf("文档标题超过最大长度 256")
	}
	return nil
}
