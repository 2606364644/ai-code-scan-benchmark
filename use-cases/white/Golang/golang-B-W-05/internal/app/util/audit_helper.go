package util

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/example/golang-rce-5/internal/app/model"
)

var (
	ipv4Regex = regexp.MustCompile(`^(\d{1,3}\.){3}\d{1,3}$`)
	ipv6Regex = regexp.MustCompile(`^[0-9a-fA-F:]+$`)
)

func ValidateAuditAction(action string) error {
	if !model.AllowedAuditActions[action] {
		return fmt.Errorf("不支持的审计操作: %s，允许值: create, update, delete, archive, view", action)
	}
	return nil
}

func SanitizeIPAddress(ip string) string {
	ip = strings.TrimSpace(ip)
	var sb strings.Builder
	for _, ch := range ip {
		if (ch >= '0' && ch <= '9') || ch == '.' || ch == ':' ||
			(ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F') {
			sb.WriteRune(ch)
		}
	}
	return sb.String()
}

func ValidateIPAddress(ip string) bool {
	if ipv4Regex.MatchString(ip) {
		return true
	}
	if ipv6Regex.MatchString(ip) {
		return true
	}
	return false
}

func BuildAuditDetail(action, resource string, id uint) string {
	return fmt.Sprintf("action=%s resource=%s id=%d", action, resource, id)
}
