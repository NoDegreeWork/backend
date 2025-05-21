package test

import (
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ai-workers-army/template/backdend-api-gin/internal/api/routes"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/config"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/repositories"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHealthEndpoint(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Load .env file before tests run
	utils.LoadEnv()

	// Load configuration
	cfg, err := config.Load()
	assert.NoError(t, err)
	assert.NotNil(t, cfg)

	// Log the MongoDB URI being used for debugging
	log.Printf("Using Database URI: %s", cfg.DatabaseURI)

	// Test repository layer
	database, err := repositories.NewDatabase(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to Database: %v", err)
	}
	assert.NotNil(t, database)

	// Create a new router
	router := gin.New()

	// Setup routes
	routes.SetupRoutes(router, database)

	// Create a test request
	req, err := http.NewRequest(http.MethodGet, "/health", nil)
	if err != nil {
		t.Fatalf("Couldn't create request: %v\n", err)
	}

	// Create a response recorder
	w := httptest.NewRecorder()

	// Perform the request
	router.ServeHTTP(w, req)

	// Assert the response
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "status")
	assert.Contains(t, w.Body.String(), "ok")
}
