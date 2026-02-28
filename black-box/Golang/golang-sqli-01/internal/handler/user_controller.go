package handler

import (
	"net/http"
	"sqlinjection01/internal/model"
	"sqlinjection01/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// UserController handles HTTP requests for user operations
// ENTRY POINT: This is where user input enters the system
type UserController struct {
	userService *service.UserService
}

func NewUserController(userService *service.UserService) *UserController {
	return &UserController{
		userService: userService,
	}
}

// SearchUsers handles user search requests
// SOURCE POINT - Receives username parameter from query string
// NO VALIDATION: Parameter is passed directly to service layer
func (uc *UserController) SearchUsers(c *gin.Context) {
	// Get username from query parameter - NO sanitization
	username := c.Query("username")

	// Pass unsanitized input to service layer
	users, err := uc.userService.SearchUsersByUsername(username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"count": len(users),
	})
}

