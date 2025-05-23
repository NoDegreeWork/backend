package services

import exampleRepository "github.com/ai-workers-army/template/backdend-api-gin/internal/repositories/example"

// Service implements the ExampleService interface
type Service struct {
	repo exampleRepository.ExampleRepository
}
