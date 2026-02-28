package service

import (
	"fmt"
	"path/filepath"
	"pathtraversal02/internal/model"
	"pathtraversal02/internal/repository"
	"strings"
	"time"
)

// ConfigService handles business logic for configuration operations
type ConfigService struct {
	fileRepo *repository.FileRepository
}

// NewConfigService creates a new instance of ConfigService
func NewConfigService() *ConfigService {
	return &ConfigService{
		fileRepo: repository.NewFileRepository(),
	}
}

// INCOMPLETE PROTECTION: Path validation with multiple bypass opportunities
func (s *ConfigService) sanitizePath(path string) string {
	// INCOMPLETE PROTECTION: Single-pass replacement of ".."
	// Bypass: Use "....//", after removing ".." once, "../" remains
	// Bypass: Use "....//" which becomes "../" after one replacement
	sanitized := strings.ReplaceAll(path, "..", "")

	// INCOMPLETE PROTECTION: Remove some path separators but not all variations
	// Missing: URL encoding (%2e%2e%2f), double encoding, backslash on Windows
	sanitized = strings.ReplaceAll(sanitized, "//", "/")

	return sanitized
}

// INCOMPLETE PROTECTION: Extension whitelist validation
func (s *ConfigService) validateExtension(filename string) error {
	// INCOMPLETE PROTECTION: Only checks the extension, not full path validation
	allowedExtensions := []string{".conf", ".ini", ".yaml", ".yml", ".json", ".xml", ".properties"}

	ext := strings.ToLower(filepath.Ext(filename))
	for _, allowed := range allowedExtensions {
		if ext == allowed {
			return nil
		}
	}

	return fmt.Errorf("file extension not allowed: %s", ext)
}

// INCOMPLETE PROTECTION: Path prefix check without normalization
func (s *ConfigService) validatePathPrefix(fullPath, baseDir string) error {
	// INCOMPLETE PROTECTION: String prefix check without path normalization
	// Bypass: Symlinks, relative paths that resolve outside base
	// Bypass: /base/subdir/../../../etc/passwd starts with /base but escapes
	if !strings.HasPrefix(fullPath, baseDir) {
		return fmt.Errorf("path must be within the base directory")
	}

	return nil
}

// ReadConfig reads a configuration file
// PROPAGATION: User input flows through incomplete validation to file read
func (s *ConfigService) ReadConfig(req *model.ConfigReadRequest) (*model.ConfigResponse, error) {
	// INCOMPLETE PROTECTION: Sanitize the config name
	sanitizedName := s.sanitizePath(req.ConfigName)

	// INCOMPLETE PROTECTION: Validate extension
	if err := s.validateExtension(sanitizedName); err != nil {
		return &model.ConfigResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	// Build full path by joining base directory and sanitized name
	baseDir := s.fileRepo.GetConfigBaseDir()

	// Handle optional section (subdirectory)
	var fullPath string
	if req.Section != "" {
		// INCOMPLETE PROTECTION: Section is also sanitized but can be bypassed
		sanitizedSection := s.sanitizePath(req.Section)
		fullPath = filepath.Join(baseDir, sanitizedSection, sanitizedName)
	} else {
		fullPath = filepath.Join(baseDir, sanitizedName)
	}

	// INCOMPLETE PROTECTION: Check if path is within base directory
	// VULNERABILITY: This check happens AFTER filepath.Join which may normalize
	// But the original path could have traversal sequences that bypass sanitization
	if err := s.validatePathPrefix(fullPath, baseDir); err != nil {
		return &model.ConfigResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	// PROPAGATION: Despite validation, path can escape base directory
	// Example: req.ConfigName = "....//....//....//etc/passwd.conf"
	// After sanitization: "../../../etc/passwd.conf"
	// filepath.Join(baseDir, "../../../etc/passwd.conf") may escape baseDir
	data, err := s.fileRepo.ReadFile(fullPath)

	if err != nil {
		return &model.ConfigResponse{
			Success: false,
			Error:   fmt.Sprintf("failed to read config: %v", err),
		}, nil
	}

	return &model.ConfigResponse{
		Success:  true,
		Content:  string(data),
		FilePath: fullPath,
		Message:  "config read successfully",
	}, nil
}

