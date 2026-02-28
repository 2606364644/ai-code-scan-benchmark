package service

import (
	"fmt"
	"sqlinjection01/internal/model"
	"sqlinjection01/internal/repository"
	"strings"
)

// UserService handles business logic for user operations
// DATA FLOW: Receives input from controller, processes it, passes to repository
// NO PROTECTION: This layer performs no security validation
type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// SearchUsersByUsername searches for users by username
// PROPAGATION: Passes unsanitized username to repository
func (us *UserService) SearchUsersByUsername(username string) ([]model.User, error) {
	// Pass unsanitized username directly to repository - NO VALIDATION
	return us.userRepo.FindByUsername(username)
}

