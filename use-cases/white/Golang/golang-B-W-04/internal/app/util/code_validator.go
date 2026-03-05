package util

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/example/golang-rce-4/internal/app/model"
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

	// 数组传参方式调用，用户输入作为独立参数传递，不经过 shell 解析，无法触发命令注入
	cmd := []string{toolPath}

	switch strings.ToLower(lang) {
	case "go":
		cmd = append(cmd, "./...")
	case "python":
		if configFile != "" {
			cmd = append(cmd, "--rcfile", configFile)
		}
		cmd = append(cmd, cleanDir)
	case "javascript", "typescript":
		if configFile != "" {
			cmd = append(cmd, "--config", configFile)
		}
		cmd = append(cmd, cleanDir)
	case "java":
		if configFile != "" {
			cmd = append(cmd, "-c", configFile)
		}
		cmd = append(cmd, "-r", cleanDir)
	default:
		return nil, fmt.Errorf("不支持的语言: %s", lang)
	}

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
