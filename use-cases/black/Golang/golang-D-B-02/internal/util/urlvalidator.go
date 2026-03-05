package util

import (
	"net/url"
	"strings"
)

func ValidateWebhookURLSafe(rawURL string) bool {
	if rawURL == "" {
		return false
	}
	parsed, err := url.Parse(rawURL)
	if err \!= nil {
		return false
	}
	hostname := parsed.Hostname()
	if hostname == "" {
		return false
	}
	return hostname == "trusted.com" || strings.HasSuffix(hostname, ".trusted.com")
}

func ValidateWebhookURLContains(rawURL string) bool {
	if rawURL == "" {
		return false
	}
	parsed, err := url.Parse(rawURL)
	if err \!= nil {
		return false
	}
	hostname := parsed.Hostname()
	if hostname == "" {
		return false
	}
	return strings.Contains(hostname, "trusted.com")
}
