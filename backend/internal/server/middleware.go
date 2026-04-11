package server

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestLogger returns a Gin middleware that logs request duration.
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)
		status := c.Writer.Status()

		if c.Request.URL.Path == "/health" {
			return // skip noisy health checks
		}

		gin.DefaultWriter.Write([]byte(
			time.Now().Format("2006/01/02 15:04:05") + " | " +
				itoa(status) + " | " +
				duration.String() + " | " +
				c.Request.Method + " " + c.Request.URL.Path + "\n",
		))
	}
}

func itoa(n int) string {
	return fmt.Sprintf("%d", n)
}
