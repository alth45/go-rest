package main

import (
	"fmt"
	"log"
	"net/http"

	"book-api/config"
	"book-api/db"
	"book-api/internal/handler"
	"book-api/internal/repository"
	"book-api/internal/usecase"
	"book-api/middleware"
	"book-api/router"
)

func main() {
	// Load config dari .env
	cfg := config.Load()

	// Migration
	db.RunMigrations(cfg.DB.DSN())

	// Connect DB
	database := db.Connect(cfg.DB.DSN())
	defer database.Close()

	// Repositories
	bookRepo := repository.NewBookRepository(database)
	userRepo := repository.NewUserRepository(database)

	// UseCases
	bookUC := usecase.NewBookUseCase(bookRepo)
	authUC := usecase.NewAuthUseCase(userRepo)

	// Handlers
	bookHandler := handler.NewBookHandler(bookUC)
	authHandler := handler.NewAuthHandler(authUC)

	// Router
	mux := router.NewRouter(bookHandler, authHandler)

	// Start server
	addr := ":" + cfg.App.Port
	fmt.Printf("Server running on http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, middleware.Logger(mux)))
}
