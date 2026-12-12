package server

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/conteman/trace-hub/internal/api"
)

// NewRouter wires all HTTP routes.
func NewRouter(
	sourceH *api.SourceHandler,
	eventH *api.EventHandler,
	dashH *api.DashboardHandler,
	syncH *api.SyncHandler,
	settingsH *api.SettingsHandler,
	distDir string,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(RequestID())
	r.Use(RequestLogger())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api")
	{
		// Sources
		v1.GET("/source-descriptors", sourceH.ListDescriptors)
		v1.GET("/source-descriptors/:type", sourceH.GetDescriptor)
		v1.POST("/source-descriptors/:type/validate", sourceH.ValidateDescriptor)
		v1.GET("/sources", sourceH.List)
		v1.POST("/sources", sourceH.Create)
		v1.PUT("/sources/:id", sourceH.Update)
		v1.PATCH("/sources/:id", sourceH.Update)
		v1.DELETE("/sources/:id", sourceH.Delete)
		v1.POST("/sources/:id/sync", sourceH.TriggerSync)

		// Events
		v1.GET("/events/calendar", eventH.Calendar)
		v1.GET("/events/:id/detail", eventH.GetDetail)
		v1.GET("/events", eventH.List)
		v1.GET("/events/:id", eventH.GetByID)

		// Dashboard
		v1.GET("/dashboard/summary", dashH.Summary)
		v1.GET("/dashboard/domains", dashH.Domains)
		v1.GET("/dashboard/recent", dashH.Recent)

		// Sync runs + raw records
		v1.GET("/sync-runs", syncH.ListRuns)
		v1.GET("/sync-runs/:id", syncH.GetRun)
		v1.GET("/sync-runs/:id/raw-records", syncH.ListRawRecordsByRun)
		v1.GET("/raw-records/:id", syncH.GetRawRecord)

		// Settings
		v1.GET("/settings", settingsH.Get)
		v1.PATCH("/settings", settingsH.Patch)
	}

	// Serve Vue SPA static files (catch-all, must be after API routes).
	ServeStatic(r, distDir)

	return r
}
