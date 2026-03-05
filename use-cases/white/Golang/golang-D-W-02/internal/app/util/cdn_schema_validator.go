package util

import (
	"fmt"
	"net/url"
	"strings"
)

func ValidateCDNRequestPayload(tenantID, requestType string, proxyID uint) error {
	if strings.TrimSpace(tenantID) == "" {
		return fmt.Errorf("tenant_id 不能为空")
	}
	if err := ValidateCDNRequestType(requestType); err != nil {
		return err
	}
	if proxyID == 0 {
		return fmt.Errorf("proxy_id 必须大于 0")
	}
	return nil
}

func ValidateSourceURLScheme(rawURL string) error {
	if strings.TrimSpace(rawURL) == "" {
		return fmt.Errorf("source_url 不能为空")
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("source_url 解析失败: %v", err)
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return fmt.Errorf("source_url 协议不支持: %s，仅支持 http/https", parsed.Scheme)
	}
	return nil
}

func ValidateQualityRange(quality int) error {
	if quality < 0 || quality > 100 {
		return fmt.Errorf("quality 必须在 1-100 范围内，当前值: %d", quality)
	}
	return nil
}
