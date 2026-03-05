package service

import (
	"fmt"
	"strings"

	"github.com/example/golang-rce-5/internal/app/model"
	"github.com/example/golang-rce-5/internal/app/repository"
)

type TagService struct {
	tagRepo *repository.TagRepository
}

func NewTagService(tagRepo *repository.TagRepository) *TagService {
	return &TagService{tagRepo: tagRepo}
}

func (s *TagService) AddTag(req *model.AddTagRequest) (*model.DocumentTag, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("标签名称不能为空")
	}
	if len(name) > model.TagMaxLength {
		return nil, fmt.Errorf("标签名称超过最大长度 %d", model.TagMaxLength)
	}

	color := req.Color
	if color == "" {
		color = "gray"
	}
	if !model.AllowedTagColors[color] {
		return nil, fmt.Errorf("不支持的标签颜色: %s，允许值: red, blue, green, yellow, purple, gray", color)
	}

	count, err := s.tagRepo.CountByDocumentID(req.DocumentID)
	if err != nil {
		return nil, fmt.Errorf("查询标签数量失败: %w", err)
	}
	if count >= model.TagMaxCount {
		return nil, fmt.Errorf("文档标签数量已达上限 %d", model.TagMaxCount)
	}

	tag := &model.DocumentTag{
		TenantID:   req.TenantID,
		DocumentID: req.DocumentID,
		Name:       name,
		Color:      color,
	}

	if err := s.tagRepo.Create(tag); err != nil {
		return nil, fmt.Errorf("创建标签失败: %w", err)
	}
	return tag, nil
}

func (s *TagService) GetDocumentTags(documentID uint) ([]model.DocumentTag, error) {
	return s.tagRepo.FindByDocumentID(documentID)
}

func (s *TagService) RemoveTag(id uint) error {
	return s.tagRepo.Delete(id)
}
