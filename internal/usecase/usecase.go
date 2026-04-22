package usecase

import (
	"backend-template-1/internal/domain"
	"context"
	"errors"

)

// UserUsecase defines the usecase interface for user operations.
type UserUsecase interface {
	RegisterUser(ctx context.Context, user domain.User) error
}

// userUsecaseImpl implements the UserUsecase interface.
type userUsecaseImpl struct {
	userRepo domain.UserRepository
}

// NewUserUsecase creates a new instance of userUsecaseImpl.
func NewUserUsecase(userRepo domain.UserRepository) UserUsecase {
	return &userUsecaseImpl{userRepo: userRepo}
}

// RegisterUser handles the business logic for registering a new user.
func (u *userUsecaseImpl) RegisterUser(ctx context.Context, user domain.User) error {
	// Business validation: Ensure username and email are not empty
	if user.Username == "" || user.Email == "" {
		return domain.ErrInvalidUserInput
	}

	// Check if the username already exists
	_, err := u.userRepo.FindByUsername(ctx, user.Username)
	if err == nil {
		return domain.ErrUsernameExists
	} else if err != domain.ErrUserNotFound {
		return err // Return other errors
	}

	// Save the new user
	return u.userRepo.Save(ctx, user)
}
