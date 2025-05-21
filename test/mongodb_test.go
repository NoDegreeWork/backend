package test

import (
	"testing"

	"github.com/ai-workers-army/console/internal/config"
	"github.com/ai-workers-army/console/internal/services"
	"github.com/stretchr/testify/assert"
)

func TestMongoDBConnection(t *testing.T) {
	// Skip this test in CI environments or when MongoDB is not available
	t.Skip("Skipping MongoDB connection test - requires a running MongoDB instance")

	// Load configuration
	cfg, err := config.Load()
	assert.NoError(t, err)
	assert.NotNil(t, cfg)

	// Connect to MongoDB
	mongoDB, err := services.NewMongoDB(cfg)
	assert.NoError(t, err)
	assert.NotNil(t, mongoDB)

	// Close connection
	err = mongoDB.Close()
	assert.NoError(t, err)
}