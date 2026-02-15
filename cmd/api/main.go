package main

import (
	"san3a/internal/config"
	"san3a/internal/delivery/http"
	"san3a/internal/repository"
	"san3a/pkg/logger"
	"san3a/internal/usecase"
)

func main() {
	cfg := config.LoadConfig()
	logger.Init()
	// Initialize usecases and repositories here
	userRepo := repository.NewUserRepository(nil) // Pass database connection or other dependencies
	userUsecase := *usecase.NewUserUsecase(userRepo)

	// Setup router and start server
	r := http.SetupRouter(userUsecase)
	
	r.Run(":" + cfg.App.Port)
}
