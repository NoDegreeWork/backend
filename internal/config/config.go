package config

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Config holds all configuration for the application
type Config struct {
	// Server configuration
	Port        string
	Environment string
	Timeout     time.Duration

	// MongoDB configuration
	DatabaseURI     string
	Database        string
	DatabaseTimeout time.Duration

	// MongoDB Collection Names
	CollectionExamples string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	port := getEnv("PORT", "8080")
	environment := getEnv("GIN_MODE", gin.ReleaseMode)
	timeoutStr := getEnv("SERVER_TIMEOUT", "30")

	// Parse timeout
	timeout, err := strconv.Atoi(timeoutStr)
	if err != nil {
		return nil, errors.New("invalid server timeout value")
	}

	// MongoDB configuration
	databaseURI := getEnv("DATABASE_URI", "mongodb://localhost:27017")
	database := getEnv("DB", "console")
	databaseTimeoutStr := getEnv("DATABASE_TIMEOUT", "10")

	// Parse MongoDB timeout
	databaseTimeout, err := strconv.Atoi(databaseTimeoutStr)
	if err != nil {
		return nil, errors.New("invalid MongoDB timeout value")
	}

	// MongoDB Collection Names
	collectionExamples := getEnv("COLLECTION_EXAMPLES", "examples")

	return &Config{
		Port:               port,
		Environment:        environment,
		Timeout:            time.Duration(timeout) * time.Second,
		DatabaseURI:        databaseURI,
		Database:           database,
		DatabaseTimeout:    time.Duration(databaseTimeout) * time.Second,
		CollectionExamples: collectionExamples,
	}, nil
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
