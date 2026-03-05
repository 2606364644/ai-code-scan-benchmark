package service

import (
	"fmt"
	"crmcontact01/internal/model"
	"crmcontact01/internal/repository"
)

type TagService struct { repo *repository.TagRepository }

func NewTagService(repo *repository.TagRepository) *TagService { return &TagService{repo: repo} }

func (s *TagService) ListAll() ([]model.Tag, error) { return s.repo.ListAll() }

func (s *TagService) Assign(req *model.TagAssignRequest) error {
	return s.repo.AssignToContact(req.ContactID, req.TagIDs)
}

func (s *TagService) GetByID(id int64) (*model.TagResponse, error) {
	tag, err := s.repo.FindByID(id)
	if err != nil { return nil, fmt.Errorf("tag not found: %w", err) }
	count, err := s.repo.CountContactsByTagID(id)
	if err != nil { count = 0 }
	return &model.TagResponse{
		ID:            tag.ID,
		Name:          tag.Name,
		Color:         tag.Color,
		ContactsCount: count,
		CreatedAt:     tag.CreatedAt,
	}, nil
}

func (s *TagService) Create(req *model.TagCreateRequest) (int64, error) {
	return s.repo.Create(req)
}

func (s *TagService) Update(id int64, req *model.TagUpdateRequest) error {
	_, err := s.repo.FindByID(id)
	if err != nil { return fmt.Errorf("tag not found: %w", err) }
	return s.repo.Update(id, req)
}

func (s *TagService) Delete(id int64) error {
	count, err := s.repo.CountContactsByTagID(id)
	if err != nil { return err }
	if count > 0 {
		return fmt.Errorf("cannot delete tag: still assigned to %d contacts", count)
	}
	return s.repo.Delete(id)
}

func (s *TagService) ListAllWithStats() ([]model.TagResponse, error) {
	tags, err := s.repo.ListAll()
	if err != nil { return nil, err }
	var result []model.TagResponse
	for _, tag := range tags {
		count, _ := s.repo.CountContactsByTagID(tag.ID)
		result = append(result, model.TagResponse{
			ID:            tag.ID,
			Name:          tag.Name,
			Color:         tag.Color,
			ContactsCount: count,
			CreatedAt:     tag.CreatedAt,
		})
	}
	return result, nil
}
