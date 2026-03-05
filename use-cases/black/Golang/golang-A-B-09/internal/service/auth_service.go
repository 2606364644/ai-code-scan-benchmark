package service

import (
	"crypto/sha256"
	"fmt"

	"finquery09/internal/model"
	"finquery09/internal/repository"
	"finquery09/internal/util"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Login(req *model.LoginRequest) (*model.LoginResponse, error) {
	hash, err := s.userRepo.GetPasswordHash(req.Username)
	if err != nil {
		return nil, fmt.Errorf("invalid username or password")
	}

	inputHash := fmt.Sprintf("%x", sha256.Sum256([]byte(req.Password)))
	if inputHash != hash {
		return nil, fmt.Errorf("invalid username or password")
	}

	user, err := s.userRepo.GetByUsername(req.Username)
	if err != nil {
		return nil, fmt.Errorf("user lookup failed: %w", err)
	}

	token, expiresAt, err := util.GenerateToken(user.ID, user.Username, string(user.Role))
	if err != nil {
		return nil, fmt.Errorf("token generation failed: %w", err)
	}

	_ = s.userRepo.UpdateLastLogin(user.ID)

	return &model.LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user,
	}, nil
}

func (s *AuthService) GetProfile(userID int64) (*model.User, error) {
	return s.userRepo.GetByID(userID)
}
