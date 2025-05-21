package services

import "github.com/ai-workers-army/template/backdend-api-gin/internal/repositories"

// Service implements the ExampleService interface
type Service struct {
	repo repositories.ExampleRepository
}
