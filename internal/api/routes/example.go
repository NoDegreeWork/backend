package routes

import (
	handlers "github.com/ai-workers-army/template/backdend-api-gin/internal/api/handlers/example"
	services "github.com/ai-workers-army/template/backdend-api-gin/internal/services/example"
	"github.com/gin-gonic/gin"
)

// ExampleRoutes registers the routes for example operations
func ExampleRoutes(router *gin.RouterGroup, exampleService services.ExampleService) {
	// Create handlers
	exampleHandler := handlers.NewExampleHandler(exampleService)

	// Register routes
	example := router.Group("/examples")
	{
		example.POST("", exampleHandler.CreateExample)
		example.GET("", exampleHandler.FindExamplesByTitle)
	}
}
