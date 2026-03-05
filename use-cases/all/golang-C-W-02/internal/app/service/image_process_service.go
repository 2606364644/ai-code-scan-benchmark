package service

import (
	"fmt"

	"github.com/example/golang-path-traversal-2/internal/app/model"
	"github.com/example/golang-path-traversal-2/internal/app/repository"
	"github.com/example/golang-path-traversal-2/internal/app/util"
)

type ImageProcessService struct {
	processRepo *repository.ImageProcessRepository
	fileRepo    *repository.UserFileRepository
	storageDir  string
}

func NewImageProcessService(
	processRepo *repository.ImageProcessRepository,
	fileRepo *repository.UserFileRepository,
	storageDir string,
) *ImageProcessService {
	return &ImageProcessService{processRepo: processRepo, fileRepo: fileRepo, storageDir: storageDir}
}

func (s *ImageProcessService) GenerateThumbnail(fileID uint, preset string) (*model.ImageProcessTask, error) {
	if err := util.ValidateTransformPreset(preset); err != nil {
		return nil, err
	}

	file, err := s.fileRepo.FindByID(fileID)
	if err != nil {
		return nil, fmt.Errorf("文件不存在: %w", err)
	}

	if !util.IsImageFile(file.StoredName) {
		return nil, fmt.Errorf("文件不是图片格式")
	}

	outputPath := util.BuildProcessedFilePath(s.storageDir, fileID, preset)

	task := &model.ImageProcessTask{
		TenantID:   util.SanitizeTenantID(file.TenantID),
		FileID:     fileID,
		Preset:     preset,
		OutputPath: outputPath,
		Status:     model.ImageProcessStatusDone,
	}

	if err := s.processRepo.Create(task); err != nil {
		return nil, fmt.Errorf("创建处理任务失败: %w", err)
	}
	return task, nil
}

func (s *ImageProcessService) GetProcessedImages(fileID uint) ([]model.ImageProcessTask, error) {
	return s.processRepo.FindByFileID(fileID)
}
