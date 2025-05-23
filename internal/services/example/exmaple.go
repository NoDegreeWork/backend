package services

import (
	"context"

	"github.com/ai-workers-army/template/backdend-api-gin/internal/dto"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/models"
	repositories "github.com/ai-workers-army/template/backdend-api-gin/internal/repositories/example"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ExampleService defines the interface for example business logic
type ExampleService interface {
	CreateExample(ctx context.Context, input *dto.CreateExampleInput) (primitive.ObjectID, error)
	FindExamplesByTitle(ctx context.Context, title string) ([]models.Example, error)
}

// ExampleService handles business logic for examples
type exampleService struct {
	exampleRepo repositories.ExampleRepository
}

// NewExampleService creates a new example service
func NewExampleService(exampleRepo repositories.ExampleRepository) ExampleService {
	return &exampleService{exampleRepo: exampleRepo}
}

// CreateExample handles the creation of a new example
func (s *exampleService) CreateExample(ctx context.Context, input *dto.CreateExampleInput) (primitive.ObjectID, error) {

	example := &models.Example{
		Title: input.Title,
	}

	// Create the example
	return s.exampleRepo.Create(ctx, example)
}

// FindExamplesByTitle handles finding examples by title
func (s *exampleService) FindExamplesByTitle(ctx context.Context, title string) ([]models.Example, error) {
	// Find examples by title
	return s.exampleRepo.FindByTitle(ctx, title)
}
