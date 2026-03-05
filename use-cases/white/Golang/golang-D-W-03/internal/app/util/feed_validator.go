package util

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/example/golang-D-3/internal/app/model"
)

func ValidateFeedURL(rawURL string) (bool, string) {
	if strings.TrimSpace(rawURL) == "" {
		return false, "Feed URL 不能为空"
	}

	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return false, fmt.Sprintf("URL 解析失败: %v", err)
	}

	if !model.AllowedSchemes[parsed.Scheme] {
		return false, fmt.Sprintf("不允许的协议: %s，仅支持 https", parsed.Scheme)
	}

	host := parsed.Hostname()
	if host == "" {
		return false, "URL 缺少主机名"
	}

	if !isAllowedDomainSuffix(host) {
		return false, fmt.Sprintf("域名后缀不在白名单中: %s", host)
	}

	if parsed.Fragment != "" {
		return false, "URL 不允许包含 fragment"
	}

	return true, ""
}

func isAllowedDomainSuffix(host string) bool {
	host = strings.ToLower(host)
	for _, suffix := range model.AllowedDomainSuffixes {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	return false
}

func IsAllowedFeedType(feedType string) bool {
	return model.AllowedFeedTypes[strings.ToLower(feedType)]
}

func NormalizeFeedURL(rawURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return rawURL
	}
	parsed.Fragment = ""
	return parsed.String()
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

func SanitizeFeedName(name string) string {
	name = strings.TrimSpace(name)
	if len(name) > 128 {
		return name[:128]
	}
	return name
}

func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

func ExtractBaseURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%s://%s", parsed.Scheme, parsed.Host)
}
