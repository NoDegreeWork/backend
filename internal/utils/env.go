package utils

import (
	"log"
	"path/filepath"
	"runtime"

	"github.com/joho/godotenv"
)

// LoadEnv loads environment variables from .env file.
// It tries multiple possible locations to find the .env file:
// 1. Current directory
// 2. Project root directory
// Returns true if a .env file was successfully loaded, false otherwise.
func LoadEnv() bool {
	// Try loading from current directory first
	if err := godotenv.Load(); err == nil {
		log.Println("Loaded .env file from current directory")
		return true
	}

	// Try loading from project root
	if err := godotenv.Load(".env"); err == nil {
		log.Println("Loaded .env file from project root")
		return true
	}

	// Try loading from one directory up (useful for test packages)
	if err := godotenv.Load("../.env"); err == nil {
		log.Println("Loaded .env file from parent directory")
		return true
	}

	// Try to determine project root and load from there
	_, filename, _, ok := runtime.Caller(0)
	if ok {
		// Get the project root directory (assuming this file is in internal/utils)
		projectRoot := filepath.Join(filepath.Dir(filename), "../..")
		envPath := filepath.Join(projectRoot, ".env")

		if err := godotenv.Load(envPath); err == nil {
			log.Printf("Loaded .env file from determined project root: %s", envPath)
			return true
		}
	}

	log.Println("No .env file found, proceeding with default values")
	return false
}
