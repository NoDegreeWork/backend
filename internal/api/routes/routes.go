package routes

import (
	"github.com/ai-workers-army/template/backdend-api-gin/internal/api/handlers"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/api/middleware"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/config"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/repositories"
	exampleRepository "github.com/ai-workers-army/template/backdend-api-gin/internal/repositories/example"
	services "github.com/ai-workers-army/template/backdend-api-gin/internal/services/example"
	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all the routes for the application
func SetupRoutes(router *gin.Engine, repo repositories.Repository) {
	// Add middleware
	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())

	// Health check endpoint
	router.GET("/health", handlers.HealthCheck)

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		// Log error but continue with default values
		// In a production environment, you might want to handle this differently
		cfg = &config.Config{}
	}

	// Create repositories
	exampleRepo := exampleRepository.NewExampleRepository(repo, cfg)

	// Create services
	exampleService := services.NewExampleService(exampleRepo)

	// API v1 routes group
	v1 := router.Group("/api/v1")
	{
		// Health check endpoint in v1
		v1.GET("/health", handlers.HealthCheck)

		ExampleRoutes(v1, exampleService)
	}
}
