package usecase_test

import (
	"testing"

	"book-api/internal/domain"
	"book-api/internal/usecase"
	"book-api/internal/usecase/mock"
	"book-api/pkg/apperror"

	"github.com/stretchr/testify/assert"
)

// ── GetAll ────────────────────────────────────────────────────────────────────

func TestGetAll_Success(t *testing.T) {
	repo := new(mock.BookRepoMock)
	uc := usecase.NewBookUseCase(repo)

	expected := []domain.Book{
		{ID: "1", Title: "Go Programming", Author: "Donovan", Year: 2015},
	}

	// Setup ekspektasi: kalau FindAll dipanggil, return expected
	repo.On("FindAll").Return(expected, nil)

	result, err := uc.GetAll()

	assert.NoError(t, err)
	assert.Equal(t, expected, result)
	repo.AssertExpectations(t) // pastiin FindAll beneran dipanggil
}

func TestGetAll_EmptySlice(t *testing.T) {
	repo := new(mock.BookRepoMock)
	uc := usecase.NewBookUseCase(repo)

	repo.On("FindAll").Return([]domain.Book{}, nil)

	result, err := uc.GetAll()

	assert.NoError(t, err)
	assert.Empty(t, result)
	repo.AssertExpectations(t)
}

// ── GetByID ───────────────────────────────────────────────────────────────────

func TestGetByID_Success(t *testing.T) {
	repo := new(mock.BookRepoMock)
	uc := usecase.NewBookUseCase(repo)

	expected := &domain.Book{ID: "abc", Title: "Clean Code", Author: "Martin", Year: 2008}
	repo.On("FindByID", "abc").Return(expected, nil)

	result, err := uc.GetByID("abc")

	assert.NoError(t, err)
	assert.Equal(t, expected, result)
	repo.AssertExpectations(t)
}

func TestGetByID_NotFound(t *testing.T) {
	repo := new(mock.BookRepoMock)
	uc := usecase.NewBookUseCase(repo)

	repo.On("FindByID", "xxx").Return(nil, nil)

	result, err := uc.GetByID("xxx")

	assert.Nil(t, result)
	assert.Error(t, err)

	// Pastiin error code-nya NOT_FOUND
	var appErr *apperror.AppError
	assert.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.ErrCodeNotFound, appErr.Code)
	repo.AssertExpectations(t)
}

// ── Create ────────────────────────────────────────────────────────────────────

func TestCreate_Success(t *testing.T) {
	repo := new(mock.BookRepoMock)
	uc := usecase.NewBookUseCase(repo)

	input := domain.Book{Title: "The Pragmatic Programmer", Author: "Hunt", Year: 1999}
	created := &domain.Book{ID: "xyz", Title: input.Title, Author: input.Author, Year: input.Year}

	repo.On("Create", input).Return(created, nil)

	result, err := uc.Create(input)

	assert.NoError(t, err)
	assert.Equal(t, "xyz", result.ID)
	repo.AssertExpectations(t)
}

func TestCreate_ValidationError(t *testing.T) {
	repo := new(mock.BookRepoMock)
	uc := usecase.NewBookUseCase(repo)

	// Title kosong → harusnya gagal validasi sebelum nyentuh repo
	input := domain.Book{Title: "", Author: "Hunt", Year: 1999}

	result, err := uc.Create(input)

	assert.Nil(t, result)
	assert.Error(t, err)

	var appErr *apperror.AppError
	assert.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.ErrCodeValidation, appErr.Code)

	// Repo ga boleh dipanggil sama sekali
	repo.AssertNotCalled(t, "Create")
}

// ── Delete ────────────────────────────────────────────────────────────────────

func TestDelete_Success(t *testing.T) {
	repo := new(mock.BookRepoMock)
	uc := usecase.NewBookUseCase(repo)

	existing := &domain.Book{ID: "abc", Title: "Go", Author: "Donovan", Year: 2015}
	repo.On("FindByID", "abc").Return(existing, nil)
	repo.On("Delete", "abc").Return(true, nil)

	err := uc.Delete("abc")

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestDelete_NotFound(t *testing.T) {
	repo := new(mock.BookRepoMock)
	uc := usecase.NewBookUseCase(repo)

	repo.On("FindByID", "xyz").Return(nil, nil)

	err := uc.Delete("xyz")

	assert.Error(t, err)

	var appErr *apperror.AppError
	assert.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.ErrCodeNotFound, appErr.Code)

	// Delete ga boleh dipanggil kalau book ga ketemu
	repo.AssertNotCalled(t, "Delete")
}
