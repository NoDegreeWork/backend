package example

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	handlers "github.com/ai-workers-army/template/backdend-api-gin/internal/api/handlers/example"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/config"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/models"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/repositories"
	exampleRepository "github.com/ai-workers-army/template/backdend-api-gin/internal/repositories/example"
	services "github.com/ai-workers-army/template/backdend-api-gin/internal/services/example"
	"github.com/ai-workers-army/template/backdend-api-gin/test/testutils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ExampleIntegrationTestSuite struct {
	suite.Suite
	db         repositories.Repository
	collection *mongo.Collection
	ctx        context.Context
	router     *gin.Engine
	repo       exampleRepository.ExampleRepository
}

func (s *ExampleIntegrationTestSuite) SetupSuite() {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Load config to get collection name
	cfg, err := config.Load()
	assert.NoError(s.T(), err)

	// Connect to the real database
	env := testutils.SetupTestEnv(s.T(), cfg.Collections.Examples)
	s.ctx = env.Ctx
	s.db = env.DB
	s.collection = env.Collection
	s.repo = exampleRepository.NewExampleRepository(s.db, cfg)
	// Setup router with real dependencies
	s.setupRouter()
}

func (s *ExampleIntegrationTestSuite) setupRouter() {

	// Create service
	exampleService := services.NewExampleService(s.repo)

	// Create handler
	exampleHandler := handlers.NewExampleHandler(exampleService)

	// Create router
	router := gin.New()
	router.Use(gin.Recovery())

	// Register routes
	router.POST("/examples", exampleHandler.CreateExample)
	router.GET("/examples", exampleHandler.FindExamplesByTitle)

	s.router = router
}

func (s *ExampleIntegrationTestSuite) TearDownSuite() {
	// Close database connection
	err := s.db.Close()
	assert.NoError(s.T(), err)
}

func (s *ExampleIntegrationTestSuite) SetupTest() {
	// Clean up collection before each test
	_, err := s.collection.DeleteMany(s.ctx, bson.M{})
	assert.NoError(s.T(), err)
}

func (s *ExampleIntegrationTestSuite) TestCreateExample() {
	// Create test request
	reqBody := `{"title":"Integration Test Example"}`
	req, _ := http.NewRequest("POST", "/examples", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	// Serve the request
	s.router.ServeHTTP(rec, req)

	// Assert status code
	assert.Equal(s.T(), http.StatusCreated, rec.Code)

	// Parse response
	var response map[string]string
	json.Unmarshal(rec.Body.Bytes(), &response)

	// Assert response has ID
	id, ok := response["id"]
	assert.True(s.T(), ok)

	// Convert ID to ObjectID
	objectID, err := primitive.ObjectIDFromHex(id)
	assert.NoError(s.T(), err)

	// Load config to get collection name
	cfg, err := config.Load()
	assert.NoError(s.T(), err)

	// Verify example was created in database
	var result models.Example
	err = s.db.FindOne(s.ctx, cfg.Collections.Examples, bson.M{"_id": objectID}, &result)

	// Assert no error
	assert.NoError(s.T(), err)

	// Assert example fields
	assert.Equal(s.T(), "Integration Test Example", result.Title)
}

func (s *ExampleIntegrationTestSuite) TestFindExamplesByTitle() {
	// Create test examples
	examples := []models.Example{
		{Title: "Integration Test Example 1"},
		{Title: "Integration Test Example 2"},
		{Title: "Integration Test Example 1"}, // Duplicate title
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
		expectedCode  int
		expectedCount int
	}{
		{
			name:          "Find by existing title",
			title:         "Integration Test Example 1",
			expectedCode:  http.StatusOK,
			expectedCount: 2,
		},
		{
			name:          "Find by another existing title",
			title:         "Integration Test Example 2",
			expectedCode:  http.StatusOK,
			expectedCount: 1,
		},
		{
			name:          "Find by non-existing title",
			title:         "Non-existing Title",
			expectedCode:  http.StatusOK,
			expectedCount: 0,
		},
		{
			name:          "Missing title parameter",
			title:         "",
			expectedCode:  http.StatusBadRequest,
			expectedCount: 0,
		},
	}

	for _, tc := range tests {
		s.T().Run(tc.name, func(t *testing.T) {
			// Create test request
			url := "/examples"
			if tc.title != "" {
				url = fmt.Sprintf("/examples?title=%s", tc.title)
			}
			req, _ := http.NewRequest("GET", url, nil)
			rec := httptest.NewRecorder()

			// Serve the request
			s.router.ServeHTTP(rec, req)

			// Assert status code
			assert.Equal(t, tc.expectedCode, rec.Code)

			// If success, check response body
			if tc.expectedCode == http.StatusOK {
				// Parse response
				var response []models.Example
				json.Unmarshal(rec.Body.Bytes(), &response)

				// Assert response length
				assert.Len(t, response, tc.expectedCount)

				// Assert all results have the correct title
				for _, result := range response {
					assert.Equal(t, tc.title, result.Title)
				}
			}
		})
	}
}

func (s *ExampleIntegrationTestSuite) TestEndToEndFlow() {
	// 1. Create an example
	createReqBody := `{"title":"End-to-End Test Example"}`
	createReq, _ := http.NewRequest("POST", "/examples", bytes.NewBufferString(createReqBody))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()

	// Serve the create request
	s.router.ServeHTTP(createRec, createReq)

	// Assert status code
	assert.Equal(s.T(), http.StatusCreated, createRec.Code)

	// Parse response
	var createResponse map[string]string
	json.Unmarshal(createRec.Body.Bytes(), &createResponse)

	// Assert response has ID
	_, ok := createResponse["id"]
	assert.True(s.T(), ok)

	// 2. Find the created example
	findReq, _ := http.NewRequest("GET", "/examples?title=End-to-End Test Example", nil)
	findRec := httptest.NewRecorder()

	// Serve the find request
	s.router.ServeHTTP(findRec, findReq)

	// Assert status code
	assert.Equal(s.T(), http.StatusOK, findRec.Code)

	// Parse response
	var findResponse []models.Example
	json.Unmarshal(findRec.Body.Bytes(), &findResponse)

	// Assert response length
	assert.Len(s.T(), findResponse, 1)

	// Assert example fields
	assert.Equal(s.T(), "End-to-End Test Example", findResponse[0].Title)
}

func TestExampleIntegrationSuite(t *testing.T) {
	// Skip if running in CI environment or if Database is not available
	// You can add a check here if needed

	// Run the test suite
	suite.Run(t, new(ExampleIntegrationTestSuite))
}
