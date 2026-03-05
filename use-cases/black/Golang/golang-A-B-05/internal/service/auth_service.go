package service

import (
	"crypto/sha256"
	"errors"
	"fmt"

	"analytics05/internal/model"
	"analytics05/internal/repository"
	"analytics05/internal/util"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token   string      `json:"token"`
	User    *model.User `json:"user"`
}

func (s *AuthService) Login(req *LoginRequest) (*LoginResponse, error) {
	if !util.ValidateUsername(req.Username) {
		return nil, errors.New("invalid username format")
	}

	passwordHash, err := s.userRepo.GetPasswordHash(req.Username)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if hashPassword(req.Password) != passwordHash {
		return nil, errors.New("invalid credentials")
	}

	user, err := s.userRepo.GetByUsername(req.Username)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if !user.Active {
		return nil, errors.New("account is disabled")
	}

	token, err := util.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &LoginResponse{Token: token, User: user}, nil
}

func (s *AuthService) RefreshToken(tokenStr string) (string, error) {
	return util.RefreshToken(tokenStr)
}

func (s *AuthService) GetProfile(userID int64) (*model.User, error) {
	return s.userRepo.GetByID(userID)
}

func hashPassword(password string) string {
	h := sha256.Sum256([]byte(password))
	return fmt.Sprintf("%x", h)
}
