package service

import (
	"fmt"
	"crmcontact01/internal/model"
	"crmcontact01/internal/repository"
	"crmcontact01/internal/util"
)

type AuthService struct { repo *repository.UserRepository }

func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) Login(req *model.LoginRequest) (*model.LoginResponse, error) {
	user, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		util.LogWarn("login failed: user not found", map[string]interface{}{"username": req.Username})
		return &model.LoginResponse{Success: false, Error: "invalid credentials"}, nil
	}

	if !util.VerifyPassword(req.Password, user.PasswordHash) {
		util.LogWarn("login failed: wrong password", map[string]interface{}{"username": req.Username})
		return &model.LoginResponse{Success: false, Error: "invalid credentials"}, nil
	}

	token, err := util.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil { return nil, fmt.Errorf("token generation failed: %w", err) }

	refreshToken, err := util.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil { return nil, fmt.Errorf("refresh token generation failed: %w", err) }

	_ = s.repo.UpdateLastLogin(user.ID)

	util.LogInfo("user logged in", map[string]interface{}{"user_id": user.ID, "username": user.Username})

	return &model.LoginResponse{
		Success:      true,
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresIn:    86400,
	}, nil
}

func (s *AuthService) RefreshToken(refreshToken string) (*model.LoginResponse, error) {
	claims, err := util.ParseToken(refreshToken)
	if err != nil { return &model.LoginResponse{Success: false, Error: "invalid refresh token"}, nil }

	user, err := s.repo.FindByID(claims.UserID)
	if err != nil { return &model.LoginResponse{Success: false, Error: "user not found"}, nil }
	if !user.IsActive { return &model.LoginResponse{Success: false, Error: "account deactivated"}, nil }

	newToken, err := util.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil { return nil, fmt.Errorf("token generation failed: %w", err) }

	return &model.LoginResponse{
		Success:   true,
		Token:     newToken,
		ExpiresIn: 86400,
	}, nil
}

func (s *AuthService) GetProfile(userID int64) (*model.UserProfile, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil { return nil, fmt.Errorf("user not found: %w", err) }
	return &model.UserProfile{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Role:     user.Role,
	}, nil
}
