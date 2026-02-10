package main

import (
	 "san3a/internal/config"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()
	r := gin.Default()
	// ...existing code...
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to the San3a API",
		})
	})
	r.Run(":" + cfg.App.Port)
}
