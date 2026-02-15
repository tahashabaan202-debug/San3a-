package http

import (
	"san3a/internal/usecase"
	"san3a/pkg/logger"
	"san3a/internal/delivery/http/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRouter(userUsecase usecase.UserUsecase) *gin.Engine {
	r := gin.Default()
	// ...existing code...
	// Add middleware
	r.Use(middleware.LoggerMiddleware(logger.GetLogger()))
	r.Use(middleware.ErrorHandler())

	// Setup routes here
     // Example: r.GET("/users/:id", GetUserHandler(userUsecase))
	 r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	// public routes without authentication
	public := r.Group("/api")
	logger.Info("Setting up public routes", public.BasePath())
	{
		// public.POST("/register", RegisterHandler(userUsecase))
		// public.POST("/login", LoginHandler(userUsecase))
	}

	// protected routes with authentication
	protected := r.Group("/api")
	logger.Info("Setting up protected routes", protected.BasePath())
	// protected.Use(middleware.AuthMiddleware())
	return r
}