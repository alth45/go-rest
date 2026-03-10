package usecase_test

import (
	"testing"

	"book-api/internal/domain"
	"book-api/internal/usecase"
	"book-api/pkg/apperror"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock untuk UserRepository
type userRepoMock struct {
	mock.Mock
}

func (m *userRepoMock) FindByEmail(email string) (*domain.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *userRepoMock) Create(email, hashedPassword string) (*domain.User, error) {
	args := m.Called(email, hashedPassword)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

// ── Register ──────────────────────────────────────────────────────────────────

func TestRegister_ValidationError(t *testing.T) {
	repo := new(userRepoMock)
	uc := usecase.NewAuthUseCase(repo)

	_, err := uc.Register("bukan-email", "123") // password terlalu pendek

	assert.Error(t, err)
	var appErr *apperror.AppError
	assert.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.ErrCodeValidation, appErr.Code)
	repo.AssertNotCalled(t, "FindByEmail")
}

func TestRegister_EmailAlreadyExists(t *testing.T) {
	repo := new(userRepoMock)
	uc := usecase.NewAuthUseCase(repo)

	existing := &domain.User{ID: "1", Email: "john@example.com"}
	repo.On("FindByEmail", "john@example.com").Return(existing, nil)

	_, err := uc.Register("john@example.com", "password123")

	assert.Error(t, err)
	var appErr *apperror.AppError
	assert.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.ErrCodeConflict, appErr.Code)
	repo.AssertNotCalled(t, "Create")
}

// ── Login ─────────────────────────────────────────────────────────────────────

func TestLogin_UserNotFound(t *testing.T) {
	repo := new(userRepoMock)
	uc := usecase.NewAuthUseCase(repo)

	repo.On("FindByEmail", "ghost@example.com").Return(nil, nil)

	token, err := uc.Login("ghost@example.com", "password123")

	assert.Empty(t, token)
	assert.Error(t, err)
	var appErr *apperror.AppError
	assert.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.ErrCodeUnauthorized, appErr.Code)
}

func TestLogin_WrongPassword(t *testing.T) {
	repo := new(userRepoMock)
	uc := usecase.NewAuthUseCase(repo)

	// Hash "correctpassword" manual buat test
	// Pakai hardcoded bcrypt hash supaya test ga lambat
	hashed := "$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj/o8J0XZJWW"
	existing := &domain.User{ID: "1", Email: "john@example.com", Password: hashed}
	repo.On("FindByEmail", "john@example.com").Return(existing, nil)

	token, err := uc.Login("john@example.com", "wrongpassword")

	assert.Empty(t, token)
	assert.Error(t, err)
	var appErr *apperror.AppError
	assert.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.ErrCodeUnauthorized, appErr.Code)
}
