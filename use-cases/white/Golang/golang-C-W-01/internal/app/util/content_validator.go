package util

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/example/golang-path-traversal-1/internal/app/model"
)

var safeFileNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-\.]{1,256}$`)
var safeCategoryCodeRegex = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)

func ValidateContentAction(action string, templateID uint) error {
	if !model.AllowedContentActions[action] {
		return fmt.Errorf("不支持的内容操作: %s，允许值: download, preview, publish", action)
	}
	if templateID == 0 {
		return fmt.Errorf("template_id 不能为 0")
	}
	return nil
}

func ValidateCategoryCode(code string) error {
	if !safeCategoryCodeRegex.MatchString(code) {
		return fmt.Errorf("分类代码只允许小写字母、数字和下划线（以字母开头）: %s", code)
	}
	return nil
}

func ValidateTemplateFileNameStrict(fileName string) error {
	fileName = strings.TrimSpace(fileName)
	if !safeFileNameRegex.MatchString(fileName) {
		return fmt.Errorf("文件名只允许字母、数字、下划线、连字符和点: %s", fileName)
	}
	return nil
}

func SanitizeAndValidatePath(fileName string) (string, error) {
	if err := ValidateTemplateFileNameStrict(fileName); err != nil {
		return "", err
	}
	return SafeJoinTemplatePath(fileName)
}
