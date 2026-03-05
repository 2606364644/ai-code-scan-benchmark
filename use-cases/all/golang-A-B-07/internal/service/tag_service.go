package service

import (
	"errors"

	"cmstag07/internal/model"
	"cmstag07/internal/repository"
	"cmstag07/internal/util"
)

type TagService struct {
	tagRepo     *repository.TagRepository
	articleRepo *repository.ArticleRepository
}

func NewTagService(tagRepo *repository.TagRepository, articleRepo *repository.ArticleRepository) *TagService {
	return &TagService{tagRepo: tagRepo, articleRepo: articleRepo}
}

func (s *TagService) GetByID(id int64) (*model.Tag, error) {
	if id <= 0 {
		return nil, errors.New("invalid tag id")
	}
	return s.tagRepo.FindByID(id)
}

func (s *TagService) ListAll() (*model.TagListResponse, error) {
	tags, err := s.tagRepo.ListAll()
	if err != nil {
		return nil, err
	}
	return &model.TagListResponse{Tags: tags, Total: len(tags)}, nil
}

func (s *TagService) ListByCategory(category string) (*model.TagListResponse, error) {
	if category == "" {
		return nil, errors.New("category is required")
	}
	tags, err := s.tagRepo.FindByCategory(category)
	if err != nil {
		return nil, err
	}
	return &model.TagListResponse{Tags: tags, Total: len(tags)}, nil
}

func (s *TagService) GetTree(rootID int64) (*model.TagTreeNode, error) {
	root, err := s.tagRepo.FindByID(rootID)
	if err != nil {
		return nil, err
	}
	node := &model.TagTreeNode{Tag: *root}
	children, err := s.tagRepo.FindChildren(rootID)
	if err != nil {
		return nil, err
	}
	for _, child := range children {
		childNode := model.TagTreeNode{Tag: child}
		node.Children = append(node.Children, childNode)
	}
	return node, nil
}

func (s *TagService) CreateTag(req *model.TagCreateRequest) (int64, error) {
	if !util.ValidateSlug(req.Slug) {
		return 0, errors.New("invalid slug format")
	}
	return s.tagRepo.Create(req)
}

func (s *TagService) GetTagWithStats(id int64) (*model.Tag, int, error) {
	tag, err := s.tagRepo.FindByID(id)
	if err != nil {
		return nil, 0, err
	}
	count, err := s.articleRepo.CountByTag(id)
	if err != nil {
		return nil, 0, err
	}
	return tag, count, nil
}
