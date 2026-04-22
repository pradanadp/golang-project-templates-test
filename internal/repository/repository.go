package repository

import (
	"backend-template-1/internal/domain"
	"context"
	"errors"

	"gorm.io/gorm"
)

// UserRepositoryImpl implements the domain.UserRepository interface using GORM.
// It holds a reference to the GORM database instance.
type UserRepositoryImpl struct {
	db *gorm.DB
}

// NewUserRepository creates a new instance of UserRepositoryImpl.
// Allowing for dependency injection of the database instance.
func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &UserRepositoryImpl{db: db}
}

// Save persists a new user in the database.
// Use context.Context to allow for request-scoped operations and cancellation.
func (r *UserRepositoryImpl) Save(ctx context.Context, user domain.User) error {
	if err := r.db.WithContext(ctx).Create(&user).Error; err != nil {
		return wrapDBError(err)
	}
	return nil
}

// FindByID retrieves a user by their ID.
func (r *UserRepositoryImpl) FindByID(ctx context.Context, id int) (domain.User, error) {
	var user domain.User

	if err := r.db.WithContext(ctx).First(&user, id).Error; err != nil {
		return domain.User{}, wrapDBError(err)
	}
	return user, nil
}

// FindByUsername retrieves a user by their username.
func (r *UserRepositoryImpl) FindByUsername(ctx context.Context, username string) (domain.User, error) {
	var user domain.User

	if err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error; err != nil {
		return domain.User{}, wrapDBError(err)
	}
	return user, nil
}

// wrapDBError wraps database errors to provide more context.
// It specifically checks for gorm.ErrRecordNotFound to handle not found errors separately,
// returning a more descriptive error message.
func wrapDBError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("user not found")
	}
	return err
}

//Let's review the project for production-grade concerns and make necessary improvements:
//
//1 Context Propagation: Ensure that context is properly propagated through all layers.
//2 Timeouts: Ensure that timeouts are set for database operations.
//3 Transactions: Use transactions where multiple database operations need to be atomic.
//4 Idempotency Risks: Consider idempotency for operations like user registration.
//5 N+1 Query Risks: Ensure that queries are optimized to avoid N+1 problems.
//6 Config Safety: Ensure that sensitive information is not logged.
//7 Security Basics: Ensure basic security practices are followed.
//
//Improvements:
//
//1 Context Propagation and Timeouts: Ensure that context with timeout is used for database operations.
//2 Transactions: Use transactions for operations that require multiple database changes.
//3 Config Safety: Avoid logging sensitive information.
