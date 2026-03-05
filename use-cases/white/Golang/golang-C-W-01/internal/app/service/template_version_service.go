package service

import (
	"fmt"
	"strings"

	"github.com/example/golang-path-traversal-1/internal/app/model"
	"github.com/example/golang-path-traversal-1/internal/app/repository"
	"github.com/example/golang-path-traversal-1/internal/app/util"
)

type TemplateVersionService struct {
	versionRepo  *repository.TemplateVersionRepository
	templateRepo *repository.TemplateRepository
}

func NewTemplateVersionService(
	versionRepo *repository.TemplateVersionRepository,
	templateRepo *repository.TemplateRepository,
) *TemplateVersionService {
	return &TemplateVersionService{
		versionRepo:  versionRepo,
		templateRepo: templateRepo,
	}
}

func (s *TemplateVersionService) CreateVersion(req *model.CreateVersionRequest) (*model.TemplateVersion, error) {
	t, err := s.templateRepo.FindByID(req.TemplateID)
	if err != nil {
		return nil, fmt.Errorf("模板不存在: %w", err)
	}

	cleanTenantID := util.SanitizeTenantID(req.TenantID)
	if cleanTenantID == "" {
		return nil, fmt.Errorf("无效的 tenant_id")
	}

	safePath, err := util.SafeJoinTemplatePath(t.FileName)
	if err != nil {
		return nil, fmt.Errorf("模板文件路径不合法: %w", err)
	}

	latestNum, err := s.versionRepo.GetLatestVersionNum(req.TemplateID)
	if err != nil {
		return nil, fmt.Errorf("获取版本号失败: %w", err)
	}

	v := &model.TemplateVersion{
		TemplateID:  req.TemplateID,
		TenantID:    cleanTenantID,
		VersionNum:  latestNum + 1,
		FileName:    t.FileName,
		FilePath:    safePath,
		SizeBytes:   t.SizeBytes,
		ChangeNotes: strings.TrimSpace(req.ChangeNotes),
		CreatedBy:   strings.TrimSpace(req.CreatedBy),
		Status:      model.VersionStatusActive,
	}

	if err := s.versionRepo.Create(v); err != nil {
		return nil, fmt.Errorf("创建版本记录失败: %w", err)
	}
	return v, nil
}

func (s *TemplateVersionService) GetVersionHistory(templateID uint) ([]model.TemplateVersion, error) {
	return s.versionRepo.FindByTemplateID(templateID)
}
