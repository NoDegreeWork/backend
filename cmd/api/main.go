package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ai-workers-army/template/backdend-api-gin/internal/api/routes"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/config"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/repositories"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/utils"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load .env file from any possible location
	utils.LoadEnv()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Log the MongoDB URI being used for debugging
	log.Printf("Using MongoDB URI: %s", cfg.DatabaseURI)

	// Set Gin mode
	gin.SetMode(cfg.Environment)

	// Initialize MongoDB service
	repo, err := repositories.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer repo.Close()
	log.Println("MongoDB connection established")

	// Initialize router
	router := gin.New()

	// Setup routes
	routes.SetupRoutes(router, repo)

	// Create HTTP server
	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server is running on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}
