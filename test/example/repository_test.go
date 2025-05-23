package example

import (
	"context"
	"testing"

	"github.com/ai-workers-army/template/backdend-api-gin/internal/config"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/models"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/repositories"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ExampleRepositoryTestSuite struct {
	suite.Suite
	db         repositories.Repository
	repo       repositories.ExampleRepository
	collection *mongo.Collection
	ctx        context.Context
}

func (s *ExampleRepositoryTestSuite) SetupSuite() {
	// Load environment variables
	utils.LoadEnv()

	// Load configuration
	cfg, err := config.Load()
	assert.NoError(s.T(), err)

	// Create database connection
	s.db, err = repositories.NewDatabase(cfg)
	assert.NoError(s.T(), err)

	// Create repository
	s.repo = repositories.NewExampleRepository(s.db)

	// Get collection for direct operations
	s.collection = s.db.Collection("examples")

	// Create context with timeout
	s.ctx = context.Background()
}

func (s *ExampleRepositoryTestSuite) TearDownSuite() {
	// Close database connection
	err := s.db.Close()
	assert.NoError(s.T(), err)
}

func (s *ExampleRepositoryTestSuite) SetupTest() {
	// Clean up collection before each test
	_, err := s.collection.DeleteMany(s.ctx, bson.M{})
	assert.NoError(s.T(), err)
}

func (s *ExampleRepositoryTestSuite) TestCreate() {
	// Create a test example
	example := &models.Example{
		Title: "Test Example",
	}

	// Call Create method
	id, err := s.repo.Create(s.ctx, example)

	// Assert no error
	assert.NoError(s.T(), err)

	// Assert ID is not nil
	assert.NotEqual(s.T(), primitive.NilObjectID, id)

	// Verify example was created in database
	var result models.Example
	err = s.db.FindOne(s.ctx, "examples", bson.M{"_id": id}, &result)

	// Assert no error
	assert.NoError(s.T(), err)

	// Assert example fields
	assert.Equal(s.T(), example.Title, result.Title)
}

func (s *ExampleRepositoryTestSuite) TestFindByTitle() {
	// Create test examples
	examples := []models.Example{
		{Title: "Test Example 1"},
		{Title: "Test Example 2"},
		{Title: "Test Example 1"}, // Duplicate title
	}

	// Insert examples
	for _, example := range examples {
		_, err := s.collection.InsertOne(s.ctx, example)
		assert.NoError(s.T(), err)
	}

	// Test cases
	tests := []struct {
		name          string
		title         string
		expectedCount int
	}{
		{
			name:          "Find by existing title",
			title:         "Test Example 1",
			expectedCount: 2,
		},
		{
			name:          "Find by another existing title",
			title:         "Test Example 2",
			expectedCount: 1,
		},
		{
			name:          "Find by non-existing title",
			title:         "Non-existing Title",
			expectedCount: 0,
		},
	}

	for _, tc := range tests {
		s.T().Run(tc.name, func(t *testing.T) {
			// Call FindByTitle method
			results, err := s.repo.FindByTitle(s.ctx, tc.title)

			// Assert no error
			assert.NoError(t, err)

			// Assert results count
			assert.Len(t, results, tc.expectedCount)

			// Assert all results have the correct title
			for _, result := range results {
				assert.Equal(t, tc.title, result.Title)
			}
		})
	}
}

func TestExampleRepositorySuite(t *testing.T) {
	// Skip if running in CI environment or if MongoDB is not available
	// You can add a check here if needed

	// Run the test suite
	suite.Run(t, new(ExampleRepositoryTestSuite))
}
