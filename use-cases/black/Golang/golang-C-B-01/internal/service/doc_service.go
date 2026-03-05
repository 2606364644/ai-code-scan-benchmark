package service

import (
	"encoding/base64"
	"fmt"
	"path/filepath"
	"pathtraversal01/internal/model"
	"pathtraversal01/internal/repository"
)

type FileService struct {
	storageRepo *repository.StorageRepository
}

func NewFileService() *FileService {
	return &FileService{
		storageRepo: repository.NewStorageRepository(),
	}
}

func (s *FileService) ReadFile(req *model.FileReadRequest) (*model.FileResponse, error) {

	data, err := s.storageRepo.ReadFile(req.FilePath)

	if err != nil {
		return &model.FileResponse{
			Success: false,
			Error:   fmt.Sprintf("failed to read file: %v", err),
		}, nil
	}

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
