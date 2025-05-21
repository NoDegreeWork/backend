package routes

import (
	"github.com/ai-workers-army/console/internal/api/handlers"
	"github.com/ai-workers-army/console/internal/api/middleware"
	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all the routes for the application
func SetupRoutes(router *gin.Engine) {
	// Add middleware
	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())

	// Health check endpoint
	router.GET("/health", handlers.HealthCheck)

	// API v1 routes group
	v1 := router.Group("/api/v1")
	{
		// Health check endpoint in v1
		v1.GET("/health", handlers.HealthCheck)
		
		// Add more API endpoints here in future phases
	}
}