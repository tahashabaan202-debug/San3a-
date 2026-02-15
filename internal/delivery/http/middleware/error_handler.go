package middleware

import (
	"net/http"
	"san3a/pkg/logger"
	"san3a/pkg/error"
	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// recover from panic and return 500 Internal Server Error
		defer                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             func() {
			if r := recover(); r != nil {
				logger.Error("Panic recovered: ", r)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code":    "PANIC",
					"message": "internal server error",
				})
			}
		}()

		c.Next()
		if len(c.Errors) == 0 {
			return
		}

		// log the error and return the first error as JSON response
		err := c.Errors.Last().Err

		switch e := err.(type) {
		case *error.AppError:
			logger.Error(e.Err)
			c.AbortWithStatusJSON(e.Status, gin.H{
				"code":    e.Code,
				"message": e.Message,
			})
		default:
			logger.Error(err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"code":    "INTERNAL_SERVER_ERROR",
				"message": "internal server error",
			})
		}
	}
}