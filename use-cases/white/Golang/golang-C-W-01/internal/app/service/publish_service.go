package service

import (
	"fmt"

	"github.com/example/golang-path-traversal-1/internal/app/model"
	"github.com/example/golang-path-traversal-1/internal/app/repository"
	"github.com/example/golang-path-traversal-1/internal/app/util"
)

type PublishService struct {
	publishRepo  *repository.PublishRecordRepository
	templateRepo *repository.TemplateRepository
}

func NewPublishService(publishRepo *repository.PublishRecordRepository, templateRepo *repository.TemplateRepository) *PublishService {
	return &PublishService{publishRepo: publishRepo, templateRepo: templateRepo}
}

func (s *PublishService) PublishTemplate(templateID uint, publishedBy, version string) (*model.PublishRecord, error) {
	t, err := s.templateRepo.FindByID(templateID)
	if err != nil {
		return nil, fmt.Errorf("模板不存在: %w", err)
	}

	if t.Status != model.TemplateStatusActive {
		return nil, fmt.Errorf("只有激活状态的模板可以发布")
	}

	if err := util.ValidatePublishVersion(version); err != nil {
		return nil, err
	}

	record := util.BuildPublishRecord(t.TenantID, templateID, version, publishedBy)
	if err := s.publishRepo.Create(record); err != nil {
		return nil, fmt.Errorf("创建发布记录失败: %w", err)
	}
	return record, nil
}

func (s *PublishService) GetPublishHistory(templateID uint, limit, offset int) ([]model.PublishRecord, error) {
	return s.publishRepo.FindByTemplateID(templateID, limit, offset)
}
