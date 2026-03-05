package service

import (
	"fmt"
	"crmcontact01/internal/model"
	"crmcontact01/internal/repository"
)

type NotesService struct { repo *repository.NotesRepository }

func NewNotesService(repo *repository.NotesRepository) *NotesService {
	return &NotesService{repo: repo}
}

func (s *NotesService) GetByContactID(contactID int64) (*model.NoteListResponse, error) {
	notes, err := s.repo.FindByContactID(contactID)
	if err != nil { return nil, err }
	return &model.NoteListResponse{
		Success: true,
		Data:    notes,
		Total:   len(notes),
	}, nil
}

func (s *NotesService) Create(req *model.NoteCreateRequest, authorID int64) (int64, error) {
	return s.repo.Create(req, authorID)
}

func (s *NotesService) Update(id int64, req *model.NoteUpdateRequest, requestorID int64) error {
	note, err := s.repo.FindByID(id)
	if err != nil { return fmt.Errorf("note not found: %w", err) }
	if note.AuthorID != requestorID {
		return fmt.Errorf("permission denied: not the author")
	}
	return s.repo.Update(id, req)
}

func (s *NotesService) Delete(id int64, requestorID int64) error {
	note, err := s.repo.FindByID(id)
	if err != nil { return fmt.Errorf("note not found: %w", err) }
	if note.AuthorID != requestorID {
		return fmt.Errorf("permission denied: not the author")
	}
	return s.repo.Delete(id)
}

func (s *NotesService) GetCount(contactID int64) (int, error) {
	return s.repo.CountByContactID(contactID)
}
