package middleware

import (
	"log"
	"time"
	"wms-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// Logger middleware
func Logger() gin.HandlerFunc {
	return func (c *gin.Context) {
		start := time.Now()
		c.Next()

		duration := time.Since(start)
		log.Printf(
			"[%s] %s %s | Status: %d | Duration: %v | IP: %s",
			time.Now().Format("2006-01-02 15:04:05"),
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			duration,
			c.ClientIP(),
		)
	}
}

// Recovery middleware => biar server tidak crash
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		log.Printf("PANIC RECOVERED: %v", recovered)
		response.InternalServerError(c, "Internal server error", nil)
	})	
}

// CORS middleware
func CORS() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*") 
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")

        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }

        c.Next()
    }
}