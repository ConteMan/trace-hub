package server

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/conteman/trace-hub/internal/pkg/observability"
)

const requestIDHeader = "X-Request-ID"

// RequestID adds a request ID header for every response and stores it in context.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := c.GetHeader(requestIDHeader)
		if reqID == "" {
			reqID = observability.NewRequestID()
		}
		c.Set(requestIDHeader, reqID)
		c.Writer.Header().Set(requestIDHeader, reqID)
		c.Next()
	}
}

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

		reqID, _ := c.Get(requestIDHeader)
		path := c.Request.URL.Path
		if c.Request.URL.RawQuery != "" {
			path += "?" + c.Request.URL.RawQuery
		}

		gin.DefaultWriter.Write([]byte(
			time.Now().Format("2006/01/02 15:04:05") + " | " +
				fmt.Sprintf("request_id=%v", reqID) + " | " +
				itoa(status) + " | " +
				duration.String() + " | " +
				c.Request.Method + " " + path + "\n",
		))
	}
}

func itoa(n int) string {
	return fmt.Sprintf("%d", n)
}
