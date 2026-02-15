package delivery

// import (
// 	"san3a/pkg/logger"

// 	"github.com/gin-gonic/gin"
// )

// func ErrorHandler() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		c.Next()
// 		if len(c.Errors) > 0 {
// 			logger.Error(c.Errors.String())
// 			c.JSON(-1, gin.H{"error": c.Errors.String()})
// 		}
// 	}
// }
