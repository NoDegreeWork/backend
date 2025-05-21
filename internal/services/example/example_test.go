package services

import (
	"context"
	"testing"

	"github.com/ai-workers-army/template/backdend-api-gin/internal/dto"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MockExampleRepository is a mock implementation of the ExampleRepository interface
type MockExampleRepository struct {
	mock.Mock
}

// Create mocks the Create method
func (m *MockExampleRepository) Create(ctx context.Context, example *models.Example) (primitive.ObjectID, error) {
	args := m.Called(ctx, example)
	return args.Get(0).(primitive.ObjectID), args.Error(1)
}

// FindByTitle mocks the FindByTitle method
func (m *MockExampleRepository) FindByTitle(ctx context.Context, title string) ([]models.Example, error) {
	args := m.Called(ctx, title)
	return args.Get(0).([]models.Example), args.Error(1)
}

// TestCreateExample tests the CreateExample method of the ExampleService
func TestCreateExample(t *testing.T) {
	// Create a mock repository
	mockRepo := new(MockExampleRepository)

	// Create an input DTO
	input := &dto.CreateExampleInput{
		Title: "Test Example",
	}

	// Create an expected ID
	expectedID := primitive.NewObjectID()

	// Set up expectations
	mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(example *models.Example) bool {
		return example.Title == input.Title
	})).Return(expectedID, nil)

	// Create the service
	service := NewExampleService(mockRepo)

	// Call the method
	id, err := service.CreateExample(context.Background(), input)

	// Assert expectations
	assert.NoError(t, err)
	assert.Equal(t, expectedID, id)
	mockRepo.AssertExpectations(t)
}

// TestFindExamplesByTitle tests the FindExamplesByTitle method of the ExampleService
func TestFindExamplesByTitle(t *testing.T) {
	// Create a mock repository
	mockRepo := new(MockExampleRepository)

	// Create expected examples
	expectedExamples := []models.Example{
		{ID: primitive.NewObjectID(), Title: "Test Example"},
	}

	// Set up expectations
	mockRepo.On("FindByTitle", mock.Anything, "Test Example").Return(expectedExamples, nil)

	// Create the service
	service := NewExampleService(mockRepo)

	// Call the method
	responses, err := service.FindExamplesByTitle(context.Background(), "Test Example")

	// Assert expectations
	assert.NoError(t, err)
	assert.Len(t, responses, 1)
	assert.Equal(t, expectedExamples, responses)
	mockRepo.AssertExpectations(t)
}
