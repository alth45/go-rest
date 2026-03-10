package utils

import (
	"book-api/internal/domain"
	"book-api/pkg/apperror"
)

func ValidateBook(b domain.Book) *apperror.AppError {
	var errs []string

	if b.Title == "" {
		errs = append(errs, "title is required")
	}
	if len(b.Title) > 255 {
		errs = append(errs, "title must be less than 255 characters")
	}
	if b.Author == "" {
		errs = append(errs, "author is required")
	}
	if b.Year < 1000 || b.Year > 2100 {
		errs = append(errs, "year must be between 1000 and 2100")
	}

	if len(errs) > 0 {
		return apperror.NewValidation(errs...)
	}
	return nil
}

func ValidateRegister(email, password string) *apperror.AppError {
	var errs []string

	if email == "" {
		errs = append(errs, "email is required")
	}
	// Simple email check
	if !containsAt(email) {
		errs = append(errs, "email is invalid")
	}
	if len(password) < 8 {
		errs = append(errs, "password must be at least 8 characters")
	}

	if len(errs) > 0 {
		return apperror.NewValidation(errs...)
	}
	return nil
}

func containsAt(s string) bool {
	for _, c := range s {
		if c == '@' {
			return true
		}
	}
	return false
}
