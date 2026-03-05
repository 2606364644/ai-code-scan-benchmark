package util

import (
	"net"
	"regexp"
)

var allowedScripts = []string{
	"http-title", "ssl-cert", "ssh-hostkey", "banner",
}

func ValidateTargetSafe(target string) bool {
	if net.ParseIP(target) != nil {
		return true
	}
	hostnameRe := regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9\-\.]{0,253}[a-zA-Z0-9]$`)
	return hostnameRe.MatchString(target)
}

func ValidateScriptSafe(script string) bool {
	for _, allowed := range allowedScripts {
		if script == allowed {
			return true
		}
	}
	return false
}

func ValidateScriptPartial(script string) bool {
	for _, ch := range script {
		if ch ==  ' '  {
			return false
		}
	}
	return true
}
