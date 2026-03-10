package router

import (
	"net/http"

	"book-api/internal/handler"
	"book-api/middleware"
)

func NewRouter(bookHandler *handler.BookHandler, authHandler *handler.AuthHandler) *http.ServeMux {
	mux := http.NewServeMux()

	// Public routes
	mux.HandleFunc("/auth/register", authHandler.Register)
	mux.HandleFunc("/auth/login", authHandler.Login)

	// Protected routes — wrap dengan middleware Auth
	protectedBooks := middleware.Auth(http.HandlerFunc(bookHandler.BooksHandler))
	protectedBook := middleware.Auth(http.HandlerFunc(bookHandler.BookHandler))

	mux.Handle("/books", protectedBooks)
	mux.Handle("/books/", protectedBook)

	return mux
}
