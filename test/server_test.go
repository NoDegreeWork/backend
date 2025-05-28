package test

import (
	"os"
	"testing"

	"github.com/ai-workers-army/template/backdend-api-gin/internal/config"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestServerConfiguration(t *testing.T) {
	// Load .env file before tests run
	utils.LoadEnv()

	// Load configuration
	cfg, err := config.Load()
	assert.NoError(t, err)
	assert.NotNil(t, cfg)

	// Verify configuration values
	assert.Equal(t, "8080", cfg.Port)

	// Check environment from .env file or default
	ginMode := os.Getenv("GIN_MODE")
	if ginMode == "" {
		ginMode = "release" // Default value if not set
	}
	assert.Equal(t, ginMode, cfg.Environment)
	assert.NotZero(t, cfg.Timeout)

	// Verify MongoDB configuration
	// In container environment, we use the service name as hostname
	databaseURI := os.Getenv("DATABASE_URI")
	if databaseURI == "" {
		// Default for local development
		assert.Equal(t, "mongodb://localhost:27017", cfg.DatabaseURI)
	} else {
		// Container environment
		assert.Equal(t, databaseURI, cfg.DatabaseURI)
	}

	databaseName := os.Getenv("DB")
	assert.Equal(t, databaseName, cfg.Database)
	assert.NotZero(t, cfg.Timeout)
}
