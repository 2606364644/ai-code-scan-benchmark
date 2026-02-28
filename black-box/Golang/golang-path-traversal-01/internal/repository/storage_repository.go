package repository

import (
	"io"
	"os"
	"path/filepath"
	"pathtraversal01/internal/model"
)

// StorageRepository handles file system operations
type StorageRepository struct {
	baseDir string
}

// NewStorageRepository creates a new instance of StorageRepository
func NewStorageRepository() *StorageRepository {
	// Base directory for file operations
	baseDir := "./storage"
	os.MkdirAll(baseDir, 0755)

	return &StorageRepository{
		baseDir: baseDir,
	}
}

// ReadFile reads a file from the filesystem
// SINK POINT: File read operation without path validation
func (r *StorageRepository) ReadFile(filePath string) ([]byte, error) {
	// VULNERABILITY: Direct file read without path validation
	// SINK POINT: User-controlled path used directly in os.ReadFile
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	return data, nil
}

// GetBaseDir returns the base directory for storage
func (r *StorageRepository) GetBaseDir() string {
	return r.baseDir
}
