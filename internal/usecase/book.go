package usecase

import (
	"book-api/internal/domain"
	"book-api/pkg/apperror"
	"book-api/pkg/utils"
)

type bookUseCase struct {
	repo domain.BookRepository // pegang interface, bukan struct konkret
}

func NewBookUseCase(repo domain.BookRepository) domain.BookUseCase {
	return &bookUseCase{repo: repo}
}

func (uc *bookUseCase) GetAll() ([]domain.Book, error) {
	books, err := uc.repo.FindAll()
	if err != nil {
		return nil, apperror.NewInternal()
	}
	if books == nil {
		return []domain.Book{}, nil
	}
	return books, nil
}

func (uc *bookUseCase) GetByID(id string) (*domain.Book, error) {
	book, err := uc.repo.FindByID(id)
	if err != nil {
		return nil, apperror.NewInternal()
	}
	if book == nil {
		return nil, apperror.NewNotFound("book")
	}
	return book, nil
}

func (uc *bookUseCase) Create(book domain.Book) (*domain.Book, error) {
	// Validasi ada di sini — ini business rule, bukan HTTP concern
	if err := utils.ValidateBook(book); err != nil {
		return nil, err
	}

	created, err := uc.repo.Create(book)
	if err != nil {
		return nil, apperror.NewInternal()
	}
	return created, nil
}

func (uc *bookUseCase) Update(id string, book domain.Book) (*domain.Book, error) {
	if err := utils.ValidateBook(book); err != nil {
		return nil, err
	}

	// Cek dulu exist atau tidak
	existing, err := uc.repo.FindByID(id)
	if err != nil {
		return nil, apperror.NewInternal()
	}
	if existing == nil {
		return nil, apperror.NewNotFound("book")
	}

	updated, err := uc.repo.Update(id, book)
	if err != nil {
		return nil, apperror.NewInternal()
	}
	return updated, nil
}

func (uc *bookUseCase) Delete(id string) error {
	existing, err := uc.repo.FindByID(id)
	if err != nil {
		return apperror.NewInternal()
	}
	if existing == nil {
		return apperror.NewNotFound("book")
	}

	_, err = uc.repo.Delete(id)
	if err != nil {
		return apperror.NewInternal()
	}
	return nil
}
