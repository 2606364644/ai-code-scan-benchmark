package service

import (
	"crypto/sha256"
	"errors"
	"fmt"

	"analytics05/internal/model"
	"analytics05/internal/repository"
	"analytics05/internal/util"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) List(page, size int) (*model.UserListResponse, error) {
	p := &util.PageParams{Page: page, Size: size}
	util.NormalizePageParams(p)

	users, total, err := s.repo.List(p.Page, p.Size)
	if err != nil {
		return nil, err
	}

	return &model.UserListResponse{
		Items: users,
		Total: total,
		Page:  p.Page,
		Size:  p.Size,
	}, nil
}

func (s *UserService) GetByID(id int64) (*model.User, error) {
	if id <= 0 {
		return nil, errors.New("invalid user id")
	}
	return s.repo.GetByID(id)
}

func (s *UserService) Create(req *model.UserCreateRequest) (*model.User, error) {
	if !util.ValidateUsername(req.Username) {
		return nil, errors.New("invalid username: must be 3-32 alphanumeric characters or underscore")
	}
	if !util.ValidateEmail(req.Email) {
		return nil, errors.New("invalid email format")
	}
	if len(req.Password) < 8 {
		return nil, errors.New("password must be at least 8 characters")
	}

	passwordHash := hashUserPassword(req.Password)
	id, err := s.repo.Create(req, passwordHash)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return s.repo.GetByID(id)
}

func (s *UserService) Update(id int64, req *model.UserUpdateRequest) (*model.User, error) {
	if id <= 0 {
		return nil, errors.New("invalid user id")
	}
	if req.Email != "" && !util.ValidateEmail(req.Email) {
		return nil, errors.New("invalid email format")
	}

	if err := s.repo.Update(id, req); err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}

func (s *UserService) Delete(id int64) error {
	if id <= 0 {
		return errors.New("invalid user id")
	}
	return s.repo.Delete(id)
}

func hashUserPassword(password string) string {
	h := sha256.Sum256([]byte(password))
	return fmt.Sprintf("%x", h)
}
