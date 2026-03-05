package service

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/example/golang-path-traversal-1/internal/app/model"
	"github.com/example/golang-path-traversal-1/internal/app/repository"
	"github.com/example/golang-path-traversal-1/internal/app/util"
)

type TemplateService struct {
	templateRepo *repository.TemplateRepository
	downloadRepo *repository.DownloadRecordRepository
}

func NewTemplateService(templateRepo *repository.TemplateRepository, downloadRepo *repository.DownloadRecordRepository) *TemplateService {
	return &TemplateService{
		templateRepo: templateRepo,
		downloadRepo: downloadRepo,
	}
}

func (s *TemplateService) CreateTemplate(req *model.CreateTemplateRequest) (*model.Template, error) {
	if err := util.ValidateTemplateCategory(req.Category); err != nil {
		return nil, err
	}
	if err := util.ValidateTemplateFileName(req.FileName); err != nil {
		return nil, err
	}

	_, err := util.SafeJoinTemplatePath(req.FileName)
	if err != nil {
		return nil, fmt.Errorf("文件名不合法: %w", err)
	}

	t := &model.Template{
		TenantID:    util.SanitizeTenantID(req.TenantID),
		Name:        strings.TrimSpace(req.Name),
		Category:    strings.ToLower(req.Category),
		FileName:    req.FileName,
		Description: strings.TrimSpace(req.Description),
		Version:     req.Version,
		Status:      model.TemplateStatusActive,
	}
	if t.Version == "" {
		t.Version = "1.0"
	}

	if err := s.templateRepo.Create(t); err != nil {
		return nil, fmt.Errorf("创建模板记录失败: %w", err)
	}
	return t, nil
}

func (s *TemplateService) GetTemplate(id uint) (*model.Template, error) {
	return s.templateRepo.FindByID(id)
}

func (s *TemplateService) ListTemplates(tenantID string, limit, offset int) ([]model.Template, error) {
	return s.templateRepo.FindByTenantID(tenantID, limit, offset)
}

func (s *TemplateService) ListByCategory(tenantID, category string) ([]model.Template, error) {
	if err := util.ValidateTemplateCategory(category); err != nil {
		return nil, err
	}
	return s.templateRepo.FindByCategory(tenantID, category)
}

func (s *TemplateService) UpdateTemplate(id uint, req *model.UpdateTemplateRequest) (*model.Template, error) {
	t, err := s.templateRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		t.Name = strings.TrimSpace(req.Name)
	}
	if req.Description != "" {
		t.Description = strings.TrimSpace(req.Description)
	}
	if req.Version != "" {
		t.Version = req.Version
	}
	if req.Status != "" {
		if !util.IsValidTemplateStatus(req.Status) {
			return nil, fmt.Errorf("无效的状态: %s", req.Status)
		}
		t.Status = req.Status
	}
	if err := s.templateRepo.Update(t); err != nil {
		return nil, fmt.Errorf("更新模板失败: %w", err)
	}
	return t, nil
}

func (s *TemplateService) DeleteTemplate(id uint) error {
	return s.templateRepo.Delete(id)
}

func (s *TemplateService) DownloadTemplate(req *model.DownloadRequest, ipAddress string) (string, string, error) {
	t, err := s.templateRepo.FindByID(req.TemplateID)
	if err != nil {
		return "", "", fmt.Errorf("模板不存在: %w", err)
	}

	if t.Status != model.TemplateStatusActive {
		return "", "", fmt.Errorf("模板当前不可用")
	}

	safePath, err := util.SafeJoinTemplatePath(t.FileName)
	if err != nil {
		return "", "", fmt.Errorf("文件路径不合法: %w", err)
	}

	if _, statErr := os.Stat(safePath); os.IsNotExist(statErr) {
		return "", "", fmt.Errorf("模板文件不存在")
	}

	record := &model.TemplateDownloadRecord{
		TemplateID: t.ID,
		TenantID:   util.SanitizeTenantID(req.TenantID),
		UserID:     req.UserID,
		IPAddress:  ipAddress,
		DownloadAt: time.Now(),
	}
	s.downloadRepo.Create(record)

	contentType := util.GetTemplateContentType(t.FileName)
	return safePath, contentType, nil
}

func (s *TemplateService) GetDownloadHistory(templateID uint, limit, offset int) ([]model.TemplateDownloadRecord, error) {
	return s.downloadRepo.FindByTemplateID(templateID, limit, offset)
}
