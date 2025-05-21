package test

import (
	"testing"

	"github.com/ai-workers-army/console/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestServerConfiguration(t *testing.T) {
	// Load configuration
	cfg, err := config.Load()
	assert.NoError(t, err)
	assert.NotNil(t, cfg)

	// Verify default configuration values
	assert.Equal(t, "8080", cfg.Port)
	assert.Equal(t, "release", cfg.Environment)
	assert.NotZero(t, cfg.Timeout)

	// Verify MongoDB configuration
	assert.Equal(t, "mongodb://localhost:27017", cfg.MongoURI)
	assert.Equal(t, "console", cfg.MongoDatabase)
	assert.NotZero(t, cfg.MongoTimeout)
}