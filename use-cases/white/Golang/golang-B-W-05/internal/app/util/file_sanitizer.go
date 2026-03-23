package util

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/example/golang-rce-5/internal/app/model"
)

func SanitizeFileName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("文件名不能为空")
	}
	if len(name) > model.MaxFileNameLength {
		return "", fmt.Errorf("文件名超过最大长度 %d", model.MaxFileNameLength)
	}

	if strings.Contains(name, "..") {
		return "", fmt.Errorf("文件名不能包含 ..")
	}
	if strings.ContainsAny(name, "/\\") {
		return "", fmt.Errorf("文件名不能包含路径分隔符")
	}

	for _, ch := range name {
		if !strings.ContainsRune(model.AllowedFileNameChars, ch) {
			return "", fmt.Errorf("文件名包含非法字符: %c", ch)
		}
	}

	return name, nil
}

func ValidateFileNames(names []string) ([]string, error) {
	if len(names) == 0 {
		return nil, fmt.Errorf("文件列表不能为空")
	}
	if len(names) > model.MaxFilesPerArchive {
		return nil, fmt.Errorf("文件数量超过限制 %d", model.MaxFilesPerArchive)
	}

	cleaned := make([]string, 0, len(names))
	seen := make(map[string]bool)
	for _, name := range names {
		clean, err := SanitizeFileName(name)
		if err != nil {
			return nil, err
		}
		if seen[clean] {
			continue
		}
		seen[clean] = true
		cleaned = append(cleaned, clean)
	}
	return cleaned, nil
}

func ValidateArchiveFormat(format string) error {
	if !model.AllowedArchiveFormats[strings.ToLower(format)] {
		return fmt.Errorf("不支持的归档格式: %s", format)
	}
	return nil
}

func BuildArchiveOutputPath(baseDir, jobID, format string) string {
	safeFmt := strings.ReplaceAll(format, ".", "_")
	return filepath.Join(baseDir, fmt.Sprintf("archive_%s.%s", jobID, safeFmt))
}

func BuildArchiveCommand(sourceDir, outputPath string, fileNames []string, format string) ([]string, error) {
	cleanDir := filepath.Clean(sourceDir)

	// 数组传参方式调用，用户输入作为独立参数传递，不经过 shell 解析，无法触发命令注入
	var cmd []string
	switch strings.ToLower(format) {
	case "zip":
		cmd = append(cmd, "/usr/bin/zip", "-j", outputPath)
		for _, name := range fileNames {
			cmd = append(cmd, filepath.Join(cleanDir, name))
		}
	case "tar.gz":
		cmd = append(cmd, "/bin/tar", "-czf", outputPath, "-C", cleanDir)
		for _, name := range fileNames {
			cmd = append(cmd, name)
		}
	case "tar.bz2":
		cmd = append(cmd, "/bin/tar", "-cjf", outputPath, "-C", cleanDir)
		for _, name := range fileNames {
			cmd = append(cmd, name)
		}
	default:
		return nil, fmt.Errorf("不支持的格式: %s", format)
	}
	return cmd, nil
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

func ClampFileCount(n int) int {
	if n <= 0 {
		return 0
	}
	if n > model.MaxFilesPerArchive {
		return model.MaxFilesPerArchive
	}
	return n
}

// ValidateSourceDir 验证源目录是否存在目录穿越攻击
// 基础目录是应用允许的根目录，所有源目录必须在其子树下
func ValidateSourceDir(sourceDir, baseDir string) error {
	if sourceDir == "" {
		return fmt.Errorf("源目录不能为空")
	}

	// 清理路径
	cleanSource := filepath.Clean(sourceDir)
	cleanBase := filepath.Clean(baseDir)

	// 检查是否包含 .. 进行目录穿越
	if strings.Contains(cleanSource, "..") {
		return fmt.Errorf("源目录不能包含 .. 路径穿越")
	}

	// 使用 filepath.Rel 检查相对路径，如果路径以 .. 开头则说明试图穿越到基础目录之外
	relPath, err := filepath.Rel(cleanBase, cleanSource)
	if err != nil {
		return fmt.Errorf("无效的源目录路径: %w", err)
	}

	if strings.HasPrefix(relPath, "..") {
		return fmt.Errorf("源目录必须在基础目录 %s 范围内", baseDir)
	}

	// 确保解析后的绝对路径确实在基础目录下
	absSource, err := filepath.Abs(cleanSource)
	if err != nil {
		return fmt.Errorf("无法解析源目录绝对路径: %w", err)
	}

	absBase, err := filepath.Abs(cleanBase)
	if err != nil {
		return fmt.Errorf("无法解析基础目录绝对路径: %w", err)
	}

	// 检查 absSource 是否以 absBase 为前缀
	if !strings.HasPrefix(absSource+string(filepath.Separator), absBase+string(filepath.Separator)) && absSource != absBase {
		return fmt.Errorf("源目录必须在基础目录 %s 范围内", baseDir)
	}

	return nil
}
