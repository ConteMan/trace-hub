package server

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// ServeStatic registers a catch-all handler to serve the Vue SPA from distDir.
// Any path that is not an API route will serve index.html (SPA fallback).
func ServeStatic(r *gin.Engine, distDir string) {
	r.Use(spaHandler(distDir))
}

func spaHandler(distDir string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip API and health routes — already handled.
		c.Next()

		// If the response was already written, leave it alone.
		if c.Writer.Written() {
			return
		}

		// Try to serve the file directly.
		filePath := filepath.Join(distDir, c.Request.URL.Path)
		if fi, err := os.Stat(filePath); err == nil && !fi.IsDir() {
			c.File(filePath)
			return
		}

		// Fall back to index.html for SPA routing.
		index := filepath.Join(distDir, "index.html")
		if _, err := os.Stat(index); err == nil {
			c.File(index)
			return
		}

		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("static dir %q not found — run scripts/build.sh first", distDir)})
	}
}
