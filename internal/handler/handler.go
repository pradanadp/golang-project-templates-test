package handler

import (
	"backend-template-1/internal/domain"
	"backend-template-1/internal/usecase"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// UserHandler handles HTTP requests for user operations.
type UserHandler struct {
	userUsecase usecase.UserUsecase
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(userUsecase usecase.UserUsecase) *UserHandler {
	return &UserHandler{userUsecase: userUsecase}
}

// RegisterUserRequest represents the request payload for registering a user.
type RegisterUserRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// RegisterUserResponse represents the response payload after registering a user.
type RegisterUserResponse struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func handleError(c *gin.Context, err error) {
	var code int
	var message string

	switch {
	case errors.Is(err, domain.ErrUsernameExists):
		code = http.StatusConflict
		message = "Username already exists"
	case errors.Is(err, domain.ErrUserNotFound):
		code = http.StatusNotFound
		message = "User not found"
	case errors.Is(err, domain.ErrInvalidUserInput):
		code = http.StatusBadRequest
		message = "Invalid user input"
	default:
		code = http.StatusInternalServerError
		message = "Internal server error"
	}

	c.JSON(code, gin.H{
		"code":    code,
		"message": message,
		"details": err.Error(),
	})
}

// RegisterUser handles the registration of a new user.
func (h *UserHandler) RegisterUser(c *gin.Context) {
	var req RegisterUserRequest

	// Gin's binding feature is used to validate the request payload.
	// It ensures that required fields are present and correctly formatted.
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := domain.User{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	}

	err := h.userUsecase.RegisterUser(c.Request.Context(), user)
	if err != nil {
		handleError(c, err)
		return
	}

	// RegisterUserRequest and RegisterUserResponse are used to separate
	// the transport layer from the domain entity. They define the structure of
	// the request and response payloads.

	resp := RegisterUserResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
	}

	// HTTP Status Mapping: The handler maps errors to appropriate HTTP status codes,
	// such as 400 Bad Request for validation errors, 409 Conflict for existing usernames,
	// and 500 Internal Server Error for other errors. Successful user
	// registration returns a 201 Created status.
	c.JSON(http.StatusCreated, resp)
}
