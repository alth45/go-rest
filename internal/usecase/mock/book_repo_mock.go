package mock

import (
	"book-api/internal/domain"

	"github.com/stretchr/testify/mock"
)

// BookRepoMock adalah fake implementasi dari domain.BookRepository
type BookRepoMock struct {
	mock.Mock // embed testify mock
}

func (m *BookRepoMock) FindAll() ([]domain.Book, error) {
	args := m.Called()
	return args.Get(0).([]domain.Book), args.Error(1)
}

func (m *BookRepoMock) FindByID(id string) (*domain.Book, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Book), args.Error(1)
}

func (m *BookRepoMock) Create(book domain.Book) (*domain.Book, error) {
	args := m.Called(book)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Book), args.Error(1)
}

func (m *BookRepoMock) Update(id string, book domain.Book) (*domain.Book, error) {
	args := m.Called(id, book)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Book), args.Error(1)
}

func (m *BookRepoMock) Delete(id string) (bool, error) {
	args := m.Called(id)
	return args.Bool(0), args.Error(1)
}
