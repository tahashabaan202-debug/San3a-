package http

import (
	"san3a/internal/usecase"

	"github.com/gin-gonic/gin"
)

func SetupRouter(userUsecase usecase.UserUsecase) *gin.Engine {
	r := gin.Default()
	// ...existing code...
	return r
}