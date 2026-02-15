package main

import (
	"log"
	"san3a/internal/config"
	"san3a/internal/delivery/http"
	"san3a/internal/infrastructure/database"
	"san3a/internal/repository"
	"san3a/internal/usecase"
	"san3a/pkg/logger"
)

func main() {
	cfg := config.LoadConfig()

	// Migrate the database
	if err := database.MigrateDatabase(cfg); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	// Initialize logger
	logger.Init()
	// Initialize database connection
	dbPool, err := database.NewPostgresPool(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database: %v", err)
	}
	log.Printf("Connected to database successfully: %s", cfg.DB.Name)
	defer dbPool.Close()

	// Initialize usecases and repositories here
	userRepo := repository.NewUserRepository(dbPool) // Pass database connection or other dependencies
	userUsecase := *usecase.NewUserUsecase(userRepo)

	// Setup router and start server
	r := http.SetupRouter(userUsecase)
	
	r.Run(":" + cfg.App.Port)
}
