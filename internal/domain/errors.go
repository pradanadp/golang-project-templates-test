package domain

import "errors"

// Define domain-specific errors
var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUsernameExists    = errors.New("username already exists")
	ErrInvalidUserInput  = errors.New("invalid user input")
)
