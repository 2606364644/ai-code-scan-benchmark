package repository

import (
	"io"
	"os"
	"path/filepath"
	"pathtraversal01/internal/model"
)

type StorageRepository struct {
	baseDir string
}

func NewStorageRepository() *StorageRepository {

	baseDir := "./storage"
	os.MkdirAll(baseDir, 0755)

	return &StorageRepository{
		baseDir: baseDir,
	}
}

func (r *StorageRepository) ReadFile(filePath string) ([]byte, error) {

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	return data, nil
}

func (r *StorageRepository) GetBaseDir() string {
	return r.baseDir
}
