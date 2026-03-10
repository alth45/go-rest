package main

import (
	"fmt"
	"log"
	"net/http"

	"book-api/db"
	"book-api/internal/handler"
	"book-api/internal/repository"
	"book-api/internal/usecase"
	"book-api/middleware"
	"book-api/router"
)

func main() {
	// Layer 1: DB
	database := db.Connect("postgres://postgres:12345@localhost:5432/go")
	defer database.Close()

	// Layer 2: Repository (implements domain interface)
	bookRepo := repository.NewBookRepository(database)
	userRepo := repository.NewUserRepository(database)

	// Layer 3: UseCase (implements domain interface)
	bookUC := usecase.NewBookUseCase(bookRepo)
	authUC := usecase.NewAuthUseCase(userRepo)

	// Layer 4: Handler
	bookHandler := handler.NewBookHandler(bookUC)
	authHandler := handler.NewAuthHandler(authUC)

	// Router + Middleware
	mux := router.NewRouter(bookHandler, authHandler)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", middleware.Logger(mux)))
}
