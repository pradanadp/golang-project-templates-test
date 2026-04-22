package domain

import "context"

// User represents the domain entity for a user in the system.
// It contains only the fields relevant to the domain logic.
type User struct {
	ID       int
	Username string
	Email    string
	Password string
}

// UserRepository defines the interface for user-related database operations.
// This interface should be implemented in the repository layer.
type UserRepository interface {
	// Save persists a new user in the database.
	Save(ctx context.Context, user User) error

	// FindByID retrieves a user by their ID.
	FindByID(ctx context.Context, id int) (User, error)

	// FindByUsername retrieves a user by their username.
	FindByUsername(ctx context.Context, username string) (User, error)
}
