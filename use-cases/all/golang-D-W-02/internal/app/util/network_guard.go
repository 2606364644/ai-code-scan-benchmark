package util

import (
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/example/golang-D-2/internal/app/model"
)

func IsPrivateIP(ip net.IP) bool {
	privateRanges := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"127.0.0.0/8",
		"169.254.0.0/16",
		"::1/128",
		"fc00::/7",
		"fe80::/10",
	}
	for _, cidr := range privateRanges {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func ValidateImageSourceURL(rawURL string) (bool, string) {
	if strings.TrimSpace(rawURL) == "" {
		return false, "URL 不能为空"
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false, fmt.Sprintf("URL 解析失败: %v", err)
	}

	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return false, fmt.Sprintf("不支持的协议: %s", parsed.Scheme)
	}

	host := parsed.Hostname()
	if host == "" {
		return false, "URL 缺少主机名"
	}

	if net.ParseIP(host) != nil {
		return false, "不允许直接使用 IP 地址访问"
	}

	addrs, err := net.LookupHost(host)
	if err != nil {
		return false, fmt.Sprintf("DNS 解析失败: %v", err)
	}

	for _, addr := range addrs {
		ip := net.ParseIP(addr)
		if ip == nil {
			continue
		}
		if IsPrivateIP(ip) {
			return false, fmt.Sprintf("域名解析到私有地址: %s", addr)
		}
	}

	return true, ""
}

func IsAllowedImageFormat(format string) bool {
	return model.AllowedImageFormats[strings.ToLower(format)]
}

func IsAllowedOutputFormat(format string) bool {
	return model.AllowedOutputFormats[strings.ToLower(format)]
}

func ClampQuality(q int) int {
	if q <= 0 {
		return model.DefaultQuality
	}
	if q > 100 {
		return 100
	}
	return q
}

func ClampDimension(d int) int {
	if d < 0 {
		return 0
	}
	if d > 4096 {
		return 4096
	}
	return d
}

func ClampCacheSeconds(s int) int {
	if s <= 0 {
		return model.DefaultCacheSeconds
	}
	if s > model.MaxCacheDuration {
		return model.MaxCacheDuration
	}
	return s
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

func GuessImageFormat(contentType string) string {
	ct := strings.ToLower(contentType)
	if strings.Contains(ct, "jpeg") || strings.Contains(ct, "jpg") {
		return "jpeg"
	}
	if strings.Contains(ct, "png") {
		return "png"
	}
	if strings.Contains(ct, "gif") {
		return "gif"
	}
	if strings.Contains(ct, "webp") {
		return "webp"
	}
	return ""
}
