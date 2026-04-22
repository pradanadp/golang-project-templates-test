package usecase

import (
	"context"
	"testing"

	"backend-template-1/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository is a mock implementation of the UserRepository interface.
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Save(ctx context.Context, user domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) FindByID(ctx context.Context, id int) (domain.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(domain.User), args.Error(1)
}

func (m *MockUserRepository) FindByUsername(ctx context.Context, username string) (domain.User, error) {
	args := m.Called(ctx, username)
	return args.Get(0).(domain.User), args.Error(1)
}

func TestRegisterUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	usecase := NewUserUsecase(mockRepo)

	tests := []struct {
		name      string
		user      domain.User
		mockSetup func()
		wantErr   error
	}{
		{
			name: "successful registration",
			user: domain.User{Username: "testuser", Email: "test@example.com"},
			mockSetup: func() {
				mockRepo.On("FindByUsername", mock.Anything, "testuser").Return(domain.User{}, domain.ErrUserNotFound)
				mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)
			},
			wantErr: nil,
		},
		{
			name: "username already exists",
			user: domain.User{Username: "existinguser", Email: "test@example.com"},
			mockSetup: func() {
				mockRepo.On("FindByUsername", mock.Anything, "existinguser").Return(domain.User{Username: "existinguser"}, nil)
			},
			wantErr: domain.ErrUsernameExists,
		},
		{
			name:      "invalid user input",
			user:      domain.User{Username: "", Email: ""},
			mockSetup: func() {},
			wantErr:   domain.ErrInvalidUserInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()
			err := usecase.RegisterUser(context.Background(), tt.user)
			assert.Equal(t, tt.wantErr, err)
			mockRepo.AssertExpectations(t)
		})
	}
}
