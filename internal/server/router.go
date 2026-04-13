package server

import (
	"github.com/gin-gonic/gin"
)

// SetupRouter creates and configures the Gin engine
func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Configure CORS
	r.Use(corsMiddleware())

	// Serve static files from web/ directory
	r.Static("/static", "./web")
	r.StaticFile("/", "./web/index.html")

	// Register routes
	registerRoutes(r)

	return r
}

// registerRoutes registers all API routes
func registerRoutes(r *gin.Engine) {
	// Health check
	r.GET("/api/health", healthHandler)

	// API group
	api := r.Group("/api")
	{
		api.GET("/clauses", getClausesHandler)
		api.POST("/simulate", simulateHandler)
		api.GET("/report/:id", getReportHandler)
		api.GET("/report/:id/export/html", exportHTMLReportHandler)
	}
}
