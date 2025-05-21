package test

import (
	"log"
	"testing"

	"github.com/ai-workers-army/template/backdend-api-gin/internal/config"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/repositories"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestMongoDBConnection(t *testing.T) {
	// Skip this test in CI environments or when MongoDB is not available
	// t.Skip("Skipping MongoDB connection test - requires a running MongoDB instance")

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

	// Close repository connection if successful
	defer func() {
		if database != nil {
			err = database.Close()
			assert.NoError(t, err)
		}
	}()
}
