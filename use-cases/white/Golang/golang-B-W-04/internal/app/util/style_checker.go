package util

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/example/golang-rce-4/internal/app/model"
)

var StyleToolMap = map[string]string{
	"go":         "/usr/local/bin/gofmt",
	"python":     "/usr/local/bin/pycodestyle",
	"javascript": "/usr/local/bin/prettier",
	"typescript": "/usr/local/bin/prettier",
	"java":       "/usr/local/bin/google-java-format",
}

func GetStyleToolPath(lang string) (string, error) {
	toolPath, ok := StyleToolMap[strings.ToLower(lang)]
	if !ok {
		return "", fmt.Errorf("未找到语言 %s 对应的风格检查工具", lang)
	}
	return toolPath, nil
}

func BuildStyleCheckCommand(toolPath, sourceDir, lang string) ([]string, error) {
	cleanDir := filepath.Clean(sourceDir)
	if strings.Contains(cleanDir, "..") {
		return nil, fmt.Errorf("非法的源代码目录路径")
	}

	cmd := []string{toolPath}
	switch strings.ToLower(lang) {
	case "go":
		cmd = append(cmd, "-l", cleanDir)
	case "python":
		cmd = append(cmd, "--statistics", cleanDir)
	case "javascript", "typescript":
		cmd = append(cmd, "--check", cleanDir)
	case "java":
		cmd = append(cmd, cleanDir)
	default:
		return nil, fmt.Errorf("不支持的语言: %s", lang)
	}
	return cmd, nil
}

func ParseStyleOutput(output string, taskID uint, tenantID string) []model.StyleIssue {
	var issues []model.StyleIssue
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		issues = append(issues, model.StyleIssue{
			TaskID:   taskID,
			TenantID: tenantID,
			Message:  line,
			Severity: model.StyleIssueSeverityWarning,
			Category: "formatting",
		})
	}
	return issues
}
