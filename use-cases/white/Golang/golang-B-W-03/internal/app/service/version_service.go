package service

import (
	"fmt"

	"github.com/example/golang-rce-3/internal/app/model"
	"github.com/example/golang-rce-3/internal/app/repository"
	"github.com/example/golang-rce-3/internal/app/util"
)

type VersionService struct {
	versionRepo  *repository.VersionRepository
	documentRepo *repository.DocumentRepository
}

func NewVersionService(versionRepo *repository.VersionRepository, documentRepo *repository.DocumentRepository) *VersionService {
	return &VersionService{versionRepo: versionRepo, documentRepo: documentRepo}
}

func (s *VersionService) CreateVersion(documentID uint) (*model.DocumentVersion, error) {
	doc, err := s.documentRepo.FindByID(documentID)
	if err != nil {
		return nil, fmt.Errorf("文档不存在: %w", err)
	}

	versionNum, err := s.versionRepo.GetLatestVersionNum(documentID)
	if err != nil {
		return nil, fmt.Errorf("获取版本号失败: %w", err)
	}

	version := &model.DocumentVersion{
		DocumentID: documentID,
		TenantID:   util.SanitizeTenantID(doc.TenantID),
		VersionNum: versionNum + 1,
		FileName:   doc.FileName,
		FilePath:   doc.FilePath,
		SizeBytes:  doc.SizeBytes,
		Status:     model.VersionStatusActive,
	}

	if err := s.versionRepo.Create(version); err != nil {
		return nil, fmt.Errorf("创建版本失败: %w", err)
	}
	return version, nil
}

func (s *VersionService) GetVersionHistory(documentID uint) ([]model.DocumentVersion, error) {
	return s.versionRepo.FindByDocumentID(documentID)
}
