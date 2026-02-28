package service

import (
	"encoding/base64"
	"fmt"
	"path/filepath"
	"pathtraversal01/internal/model"
	"pathtraversal01/internal/repository"
)

// FileService handles business logic for file operations
type FileService struct {
	storageRepo *repository.StorageRepository
}

// NewFileService creates a new instance of FileService
func NewFileService() *FileService {
	return &FileService{
		storageRepo: repository.NewStorageRepository(),
	}
}

// ReadFile reads a file and returns its content
// PROPAGATION: User input flows directly to repository without validation
func (s *FileService) ReadFile(req *model.FileReadRequest) (*model.FileResponse, error) {
	// VULNERABILITY: No path validation or sanitization
	// PROPAGATION: User-controlled path flows to repository
	data, err := s.storageRepo.ReadFile(req.FilePath)

	if err != nil {
		return &model.FileResponse{
			Success: false,
			Error:   fmt.Sprintf("failed to read file: %v", err),
		}, nil
	}

	// Handle encoding
	var content string
	if req.Encoding == "base64" {
		content = base64.StdEncoding.EncodeToString(data)
	} else {
		content = string(data)
	}

	return &model.FileResponse{
		Success: true,
		Content: content,
		Message: "file read successfully",
	}, nil
}
