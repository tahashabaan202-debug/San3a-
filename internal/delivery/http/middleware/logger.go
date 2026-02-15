package middleware

import (
	"time"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func LoggerMiddleware(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method
		agent := c.Request.UserAgent()
		userIP := c.ClientIP()
		c.Next()
		latency := time.Since(start)
		log.Info("Request completed", 
		zap.String("path", path), 
		zap.String("method", method), 
		zap.String("userAgent", agent), 
		zap.String("userIP", userIP), 
		zap.Duration("duration", latency))
	}
}