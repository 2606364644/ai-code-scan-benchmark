package util

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"

	"github.com/example/golang-D-1/internal/app/model"
)

func ValidateWebhookURL(rawURL string) (bool, string) {
	if strings.TrimSpace(rawURL) == "" {
		return false, "URL 不能为空"
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false, fmt.Sprintf("URL 解析失败: %v", err)
	}

	if parsed.Scheme != "https" {
		return false, fmt.Sprintf("不允许的协议: %s，仅支持 https", parsed.Scheme)
	}

	host := parsed.Hostname()
	if host == "" {
		return false, "URL 缺少主机名"
	}

	if !model.AllowedWebhookDomains[host] {
		return false, fmt.Sprintf("域名不在白名单中: %s", host)
	}

	if parsed.Port() != "" && parsed.Port() != "443" {
		return false, fmt.Sprintf("不允许的端口: %s", parsed.Port())
	}

	if parsed.Fragment != "" {
		return false, "URL 不能包含 fragment"
	}

	return true, ""
}

func NormalizeWebhookURL(rawURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return rawURL
	}
	parsed.Fragment = ""
	return parsed.String()
}

func ExtractDomain(rawURL string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	return parsed.Hostname(), nil
}

func IsAllowedEventType(eventType string) bool {
	return model.AllowedEventTypes[eventType]
}

func SanitizeTenantID(tenantID string) string {
	tenantID = strings.TrimSpace(tenantID)
	var sb strings.Builder
	for _, ch := range tenantID {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' {
			sb.WriteRune(ch)
		}
	}
	return sb.String()
}

func ClampRetryCount(n int) int {
	if n <= 0 {
		return model.DefaultRetryCount
	}
	if n > model.MaxRetryCount {
		return model.MaxRetryCount
	}
	return n
}

func ClampTimeout(n int) int {
	if n <= 0 {
		return model.DefaultTimeout
	}
	if n > model.MaxTimeoutSeconds {
		return model.MaxTimeoutSeconds
	}
	return n
}

func BuildHMACHeader(payload []byte, secret string) string {
	if secret == "" {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func MaskSecret(secret string) string {
	if len(secret) <= 4 {
		return "****"
	}
	return secret[:2] + strings.Repeat("*", len(secret)-4) + secret[len(secret)-2:]
}
