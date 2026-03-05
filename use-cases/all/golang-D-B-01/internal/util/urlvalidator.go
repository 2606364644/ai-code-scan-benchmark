package util

import (
	"net/url"
	"strings"
)

var allowedCDNHosts = map[string]bool{
	"cdn.example.com":    true,
	"static.example.com": true,
	"assets.example.com": true,
}

var allowedWebhookHosts = map[string]bool{
	"hooks.partner-a.com":  true,
	"events.partner-b.io":  true,
	"notify.partner-c.net": true,
	"webhook.internal.com": true,
}

var allowedInternalHosts = map[string]bool{
	"metrics.internal":  true,
	"monitor.internal":  true,
	"tracing.internal":  true,
}

func ValidateURLSafe(rawURL string) bool {
	if rawURL == "" {
		return false
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	hostname := parsed.Hostname()
	if hostname == "" {
		return false
	}
	return allowedCDNHosts[hostname]
}

func ValidateURLContains(rawURL string) bool {
	if rawURL == "" {
		return false
	}
	return strings.Contains(rawURL, "cdn.example.com")
}

func ValidateCDNHost(rawURL string) bool {
	if rawURL == "" {
		return false
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	if parsed.Scheme != "https" {
		return false
	}
	hostname := parsed.Hostname()
	if hostname == "" {
		return false
	}
	return allowedCDNHosts[hostname]
}

func ValidateInternalURL(rawURL string) bool {
	if rawURL == "" {
		return false
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	hostname := parsed.Hostname()
	if hostname == "" {
		return false
	}
	return allowedInternalHosts[hostname]
}

func ValidateWebhookTarget(rawURL string) bool {
	if rawURL == "" {
		return false
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	if parsed.Scheme != "https" {
		return false
	}
	hostname := parsed.Hostname()
	if hostname == "" {
		return false
	}
	return allowedWebhookHosts[hostname]
}
