package util

import (
	"fmt"
	"strings"

	"github.com/example/golang-D-2/internal/app/model"
)

func IsAllowedCDNPreset(preset string) bool {
	_, ok := model.CDNTransformPresets[strings.ToLower(preset)]
	return ok
}

func BuildTransformDescription(preset string) string {
	w, h, ok := GetCDNTransformDimensions(preset)
	if !ok {
		return fmt.Sprintf("未知预设: %s", preset)
	}
	return fmt.Sprintf("预设 %s: %dx%d", preset, w, h)
}

func GetDefaultCDNPreset() string {
	return "thumb_md"
}

func ValidateCDNRequestType(requestType string) error {
	if strings.TrimSpace(requestType) == "" {
		return fmt.Errorf("request_type 不能为空")
	}
	if !model.AllowedCDNRequestTypes[requestType] {
		return fmt.Errorf("不支持的 CDN 请求类型: %s，允许: fetch/refresh/thumbnail", requestType)
	}
	return nil
}

func ValidateOutputFormat(format string) error {
	if format == "" {
		return nil
	}
	if !IsAllowedOutputFormat(format) {
		return fmt.Errorf("不支持的输出格式: %s", format)
	}
	return nil
}
