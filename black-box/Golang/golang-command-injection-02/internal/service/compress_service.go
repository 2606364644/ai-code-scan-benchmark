package service

import (
	"commandinjection02/internal/model"
	"commandinjection02/internal/util"
	"fmt"
	"path/filepath"
	"strings"
)

// CompressService handles business logic for compression operations
type CompressService struct {
	archiveUtil *util.ArchiveUtil
}

// NewCompressService creates a new instance of CompressService
func NewCompressService() *CompressService {
	return &CompressService{
		archiveUtil: util.NewArchiveUtil(),
	}
}

// INCOMPLETE PROTECTION: Input validation with multiple bypass opportunities
func (s *CompressService) validateInput(input string) error {
	// INCOMPLETE PROTECTION: Character blacklist missing important characters
	// Missing: \n (newline), \r (carriage return), $(command substitution)
	// Missing: backticks for command substitution
	dangerousChars := []string{
		";",  // Command separator
		"&",  // Background/chain commands
		"|",  // Pipe commands
		">",  // Redirect output
		"<",  // Redirect input
		"`",  // Command substitution (included but others missing)
		"$",  // Variable expansion (but $() still works with escaped parentheses)
	}

	for _, char := range dangerousChars {
		if strings.Contains(input, char) {
			return fmt.Errorf("input contains dangerous character: %s", char)
		}
	}

	// INCOMPLETE PROTECTION: Only checks for "../" but not other variations
	if strings.Contains(input, "../") {
		return fmt.Errorf("path traversal detected")
	}

	return nil
}

// INCOMPLETE PROTECTION: File extension validation
func (s *CompressService) validateFileExtension(filename string) error {
	// INCOMPLETE PROTECTION: Only checks extension, not full path
	// Bypass: Use path like "../../etc/passwd.txt"
	allowedExtensions := []string{".txt", ".log", ".csv", ".json", ".xml", ".zip", ".tar", ".gz"}

	ext := strings.ToLower(filepath.Ext(filename))
	for _, allowed := range allowedExtensions {
		if ext == allowed {
			return nil
		}
	}

	return fmt.Errorf("file extension not allowed: %s", ext)
}

// CompressFiles compresses files or directories
// PROPAGATION: User input flows through incomplete validation to command execution
func (s *CompressService) CompressFiles(req *model.CompressRequest) (*model.ArchiveResponse, error) {
	// INCOMPLETE PROTECTION: Validate inputs
	if err := s.validateInput(req.SourcePath); err != nil {
		return &model.ArchiveResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	if err := s.validateInput(req.OutputName); err != nil {
		return &model.ArchiveResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	// INCOMPLETE PROTECTION: Validate file extension
	if err := s.validateFileExtension(req.OutputName); err != nil {
		return &model.ArchiveResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	// Validate format
	if !s.archiveUtil.ValidateArchiveFormat(req.Format) {
		return &model.ArchiveResponse{
			Success: false,
			Error:   "unsupported archive format",
		}, nil
	}

	// Set default compression level
	level := req.CompressionLevel
	if level < 0 || level > 9 {
		level = 6
	}

	// PROPAGATION: Despite validation, input flows to command execution
	// Bypass methods:
	// 1. Use newline: "file\nwhoami\n.txt"
	// 2. Use $(command) with spaces: "file $(whoami) .txt"
	// 3. Use wildcard: "file*.txt" could match "file`whoami`.txt"
	output, err := s.archiveUtil.CreateArchive(req.SourcePath, req.OutputName, req.Format, level)

	if err != nil {
		return &model.ArchiveResponse{
			Success: false,
			Error:   fmt.Sprintf("compression failed: %v - %s", err, output),
		}, nil
	}

	return &model.ArchiveResponse{
		Success: true,
		Message: "files compressed successfully",
		FilePath: req.OutputName,
	}, nil
}

