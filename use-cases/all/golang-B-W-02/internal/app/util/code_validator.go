package util

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/example/golang-rce-2/internal/app/model"
)

var safeProjectNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-]{1,64}$`)
var safeLanguageRegex = regexp.MustCompile(`^[a-z]{2,16}$`)
var safePathRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-/\.]{1,256}$`)

func ValidateLanguage(lang string) error {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if !safeLanguageRegex.MatchString(lang) {
		return fmt.Errorf("语言名称包含非法字符: %s", lang)
	}
	if !model.AllowedLanguages[lang] {
		return fmt.Errorf("不支持的语言: %s", lang)
	}
	return nil
}

func ValidateProjectName(name string) error {
	if !safeProjectNameRegex.MatchString(name) {
		return fmt.Errorf("项目名称只能包含字母、数字、下划线和连字符: %s", name)
	}
	return nil
}

func ValidateSourceDir(sourceDir string) error {
	if !safePathRegex.MatchString(sourceDir) {
		return fmt.Errorf("源代码目录路径包含非法字符: %s", sourceDir)
	}
	if strings.Contains(sourceDir, "..") {
		return fmt.Errorf("源代码目录路径不允许包含 ..")
	}
	return nil
}

func GetToolPath(lang string) (string, error) {
	toolPath, ok := model.LanguageToolMap[strings.ToLower(lang)]
	if !ok {
		return "", fmt.Errorf("未找到语言 %s 对应的分析工具", lang)
	}
	return toolPath, nil
}

func BuildAnalysisCommand(toolPath, sourceDir, configFile, lang string) ([]string, error) {
	cleanDir := filepath.Clean(sourceDir)
	if strings.Contains(cleanDir, "..") {
		return nil, fmt.Errorf("非法的源代码目录路径")
	}

	// toolPath 为来自 LanguageToolMap 的固定 URL
	// cleanDir（用户输入）以 Header 形式传入，数组传参下不会被 shell 解析为额外 flag
	// 不使用 -o/-F 参数，避免参数注入
	cmd := []string{"/usr/bin/curl", "--max-time", "10", "--silent", "--head",
		"-H", "X-Source-Dir: " + cleanDir, toolPath}
	return cmd, nil
}

func ValidateConfigFilePath(configFile string) error {
	if configFile == "" {
		return nil
	}
	if !safePathRegex.MatchString(configFile) {
		return fmt.Errorf("配置文件路径包含非法字符")
	}
	if strings.Contains(configFile, "..") {
		return fmt.Errorf("配置文件路径不允许包含 ..")
	}
	ext := strings.ToLower(filepath.Ext(configFile))
	allowedExts := map[string]bool{".json": true, ".yaml": true, ".yml": true, ".ini": true, ".cfg": true}
	if !allowedExts[ext] {
		return fmt.Errorf("不支持的配置文件类型: %s", ext)
	}
	return nil
}

func EnsureOutputDir(dir string) error {
	return os.MkdirAll(dir, 0755)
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
