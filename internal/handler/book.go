package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"book-api/internal/domain"
	"book-api/pkg/apperror"
	"book-api/pkg/utils"
)

type BookHandler struct {
	UC domain.BookUseCase // pegang interface
}

func NewBookHandler(uc domain.BookUseCase) *BookHandler {
	return &BookHandler{UC: uc}
}

func (h *BookHandler) BooksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getBooks(w, r)
	case http.MethodPost:
		h.createBook(w, r)
	default:
		utils.WriteError(w, apperror.NewValidation("method not allowed"))
	}
}

func (h *BookHandler) BookHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/books/")
	if id == "" {
		utils.WriteError(w, apperror.NewValidation("missing id"))
		return
	}
	switch r.Method {
	case http.MethodGet:
		h.getBook(w, r, id)
	case http.MethodPut:
		h.updateBook(w, r, id)
	case http.MethodDelete:
		h.deleteBook(w, r, id)
	default:
		utils.WriteError(w, apperror.NewValidation("method not allowed"))
	}
}

func (h *BookHandler) getBooks(w http.ResponseWriter, r *http.Request) {
	books, err := h.UC.GetAll()
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusOK, books)
}

func (h *BookHandler) createBook(w http.ResponseWriter, r *http.Request) {
	var book domain.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		utils.WriteError(w, apperror.NewValidation("invalid JSON body"))
		return
	}
	created, err := h.UC.Create(book)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusCreated, created)
}

func (h *BookHandler) getBook(w http.ResponseWriter, r *http.Request, id string) {
	book, err := h.UC.GetByID(id)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusOK, book)
}

func (h *BookHandler) updateBook(w http.ResponseWriter, r *http.Request, id string) {
	var book domain.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		utils.WriteError(w, apperror.NewValidation("invalid JSON body"))
		return
	}
	updated, err := h.UC.Update(id, book)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusOK, updated)
}

func (h *BookHandler) deleteBook(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.UC.Delete(id); err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteSuccess(w, http.StatusOK, map[string]string{"message": "deleted"})
}
