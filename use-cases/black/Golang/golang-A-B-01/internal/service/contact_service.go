package service

import (
	"fmt"
	"crmcontact01/internal/model"
	"crmcontact01/internal/repository"
	"crmcontact01/internal/util"
)

type opHandlerFunc func(req *model.ContactSearchRequest) ([]model.Contact, error)

type ContactService struct {
	repo       *repository.ContactRepository
	opHandlers map[string]opHandlerFunc
}

func NewContactService(repo *repository.ContactRepository) *ContactService {
	s := &ContactService{repo: repo}
	s.opHandlers = map[string]opHandlerFunc{
		"filter":  s.handleFilter,
		"keyword": s.handleKeyword,
		"recent":  s.handleRecent,
		"active":  s.handleActive,
	}
	return s
}

func (s *ContactService) Search(req *model.ContactSearchRequest) (*model.ContactSearchResponse, error) {
	handler, ok := s.opHandlers[req.OpType]
	if !ok {
		return &model.ContactSearchResponse{Success: false, Error: fmt.Sprintf("unknown op_type: %s", req.OpType)}, nil
	}
	contacts, err := handler(req)
	if err != nil { return &model.ContactSearchResponse{Success: false, Error: err.Error()}, nil }
	return &model.ContactSearchResponse{Success: true, Data: contacts, Total: len(contacts)}, nil
}

func (s *ContactService) handleFilter(req *model.ContactSearchRequest) ([]model.Contact, error) {
	if req.Filter == "" { return nil, fmt.Errorf("filter is required for filter op") }

	if !util.ValidateFilterPartial(req.Filter) { return nil, fmt.Errorf("invalid filter expression") }
	return s.repo.FindByFilter(req.Filter)
}

func (s *ContactService) handleKeyword(req *model.ContactSearchRequest) ([]model.Contact, error) {
	if req.Keyword == "" { return nil, fmt.Errorf("keyword is required") }
	return s.repo.SearchByKeyword(req.Keyword)
}

func (s *ContactService) handleRecent(req *model.ContactSearchRequest) ([]model.Contact, error) {
	return s.repo.FindByFilter("created_at > DATE_SUB(NOW(), INTERVAL 7 DAY) ORDER BY created_at DESC LIMIT 50")
}

func (s *ContactService) handleActive(req *model.ContactSearchRequest) ([]model.Contact, error) {
	_, err := s.repo.CountByStatus("active")
	if err != nil { return nil, err }
	return s.repo.SearchByKeyword("")
}

func (s *ContactService) GetByID(id int64) (*model.Contact, error) {
	return s.repo.FindByID(id)
}

func (s *ContactService) Create(req *model.ContactCreateRequest) (int64, error) {
	return s.repo.Create(req)
}

func (s *ContactService) Update(id int64, req *model.ContactUpdateRequest) error {
	return s.repo.Update(id, req)
}

func (s *ContactService) Delete(id int64) error {
	_, err := s.repo.FindByID(id)
	if err != nil { return fmt.Errorf("contact not found: %w", err) }
	return s.repo.Delete(id)
}

func (s *ContactService) Export(format string) (*model.ContactExportResponse, error) {
	contacts, err := s.repo.ExportAll()
	if err != nil { return nil, err }
	if format == "" { format = "json" }
	return &model.ContactExportResponse{
		Success: true,
		Data:    contacts,
		Total:   len(contacts),
		Format:  format,
	}, nil
}

func (s *ContactService) GetStats() (*model.ContactStats, error) {
	total, err := s.repo.CountAll()
	if err != nil { return nil, err }
	byStatus, err := s.repo.GetStatusStats()
	if err != nil { return nil, err }
	recent, err := s.repo.CountRecentlyAdded(7)
	if err != nil { return nil, err }
	return &model.ContactStats{
		TotalContacts: total,
		ByStatus:      byStatus,
		RecentlyAdded: recent,
	}, nil
}

func (s *ContactService) BatchCreate(req *model.BatchCreateRequest) (*model.BatchCreateResult, error) {
	result := &model.BatchCreateResult{}
	ids, err := s.repo.CreateBatch(req.Contacts)
	if err != nil {
		result.Failed = len(req.Contacts)
		result.Errors = []string{err.Error()}
		return result, nil
	}
	result.Success = len(ids)
	result.CreatedIDs = ids
	return result, nil
}

func (s *ContactService) GetTagsForContact(id int64, tagRepo *repository.TagRepository) ([]model.Tag, error) {
	return tagRepo.GetTagsForContact(id)
}

func (s *ContactService) MaskSensitiveData(contacts []model.Contact) []model.Contact {
	masked := make([]model.Contact, len(contacts))
	for i, c := range contacts {
		c.Email = util.MaskEmail(c.Email)
		c.Phone = util.MaskPhone(c.Phone)
		masked[i] = c
	}
	return masked
}
