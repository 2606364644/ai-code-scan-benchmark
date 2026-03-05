package util

import (
	"fmt"
	"strings"
)

var DependencyScanToolMap = map[string]string{
	"go":         "/usr/local/bin/govulncheck",
	"python":     "/usr/local/bin/safety",
	"javascript": "/usr/local/bin/audit-ci",
	"typescript": "/usr/local/bin/audit-ci",
	"java":       "/usr/local/bin/dependency-check",
}

func GetDependencyScanTool(lang string) (string, error) {
	toolPath, ok := DependencyScanToolMap[strings.ToLower(lang)]
	if !ok {
		return "", fmt.Errorf("未找到语言 %s 对应的依赖扫描工具", lang)
	}
	return toolPath, nil
}

type DependencyVulnerability struct {
	Package    string
	Version    string
	CVE        string
	Severity   string
	FixVersion string
}

func ParseDependencyOutput(output string) []DependencyVulnerability {
	var vulns []DependencyVulnerability
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		vulns = append(vulns, DependencyVulnerability{
			Package:  "unknown",
			Severity: "warning",
			CVE:      line,
		})
	}
	return vulns
}
