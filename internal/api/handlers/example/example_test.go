package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ai-workers-army/template/backdend-api-gin/internal/dto"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MockExampleService is a mock implementation of the ExampleService interface
type MockExampleService struct {
	mock.Mock
}

// CreateExample mocks the CreateExample method
func (m *MockExampleService) CreateExample(ctx context.Context, input *dto.CreateExampleInput) (primitive.ObjectID, error) {
	args := m.Called(ctx, input)
	return args.Get(0).(primitive.ObjectID), args.Error(1)
}

// FindExamplesByTitle mocks the FindExamplesByTitle method
func (m *MockExampleService) FindExamplesByTitle(ctx context.Context, title string) ([]models.Example, error) {
	args := m.Called(ctx, title)
	return args.Get(0).([]models.Example), args.Error(1)
}

func TestCreateExample(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)

	// Test cases
	tests := []struct {
		name           string
		inputJSON      string
		expectedStatus int
		expectedBody   map[string]interface{}
		serviceError   error
	}{
		{
			name:           "Success",
			inputJSON:      `{"title":"Test Example"}`,
			expectedStatus: http.StatusCreated,
			expectedBody:   map[string]interface{}{"id": "5f8d0f1c0b5a7c1c9c9b0b0b"},
			serviceError:   nil,
		},
		{
			name:           "Invalid Input",
			inputJSON:      `{"invalid":"json"}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   map[string]interface{}{"error": "Key: 'CreateExampleInput.Title' Error:Field validation for 'Title' failed on the 'required' tag"},
			serviceError:   nil,
		},
		{
			name:           "Service Error",
			inputJSON:      `{"title":"Test Example"}`,
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   map[string]interface{}{"error": "service error"},
			serviceError:   errors.New("service error"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Create a mock service
			mockService := new(MockExampleService)

			// Create a test ID
			testID, _ := primitive.ObjectIDFromHex("5f8d0f1c0b5a7c1c9c9b0b0b")

			// Set up expectations
			if tc.name != "Invalid Input" {
				mockService.On("CreateExample", mock.Anything, mock.MatchedBy(func(input *dto.CreateExampleInput) bool {
					return input.Title == "Test Example"
				})).Return(testID, tc.serviceError)
			}

			// Create a handler with the mock service
			handler := NewExampleHandler(mockService)

			// Create a test router
			router := gin.New()
			router.POST("/examples", handler.CreateExample)

			// Create a test request
			req, _ := http.NewRequest("POST", "/examples", bytes.NewBufferString(tc.inputJSON))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			// Serve the request
			router.ServeHTTP(rec, req)

			// Assert status code
			assert.Equal(t, tc.expectedStatus, rec.Code)

			// Parse response body
			var response map[string]interface{}
			json.Unmarshal(rec.Body.Bytes(), &response)

			// Assert response body
			for k, v := range tc.expectedBody {
				assert.Equal(t, v, response[k])
			}

			// Assert expectations
			mockService.AssertExpectations(t)
		})
	}
}

func TestFindExamplesByTitle(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)

	// Create a test ID
	testID, _ := primitive.ObjectIDFromHex("5f8d0f1c0b5a7c1c9c9b0b0b")

	// Test cases
	tests := []struct {
		name           string
		title          string
		expectedStatus int
		expectedBody   interface{}
		serviceResult  []models.Example
		serviceError   error
	}{
		{
			name:           "Success",
			title:          "Test Example",
			expectedStatus: http.StatusOK,
			expectedBody:   []interface{}{map[string]interface{}{"id": "5f8d0f1c0b5a7c1c9c9b0b0b", "title": "Test Example"}},
			serviceResult:  []models.Example{{ID: testID, Title: "Test Example"}},
			serviceError:   nil,
		},
		{
			name:           "Missing Title",
			title:          "",
			expectedStatus: http.StatusBadRequest,
			expectedBody:   map[string]interface{}{"error": "title parameter is required"},
			serviceResult:  nil,
			serviceError:   nil,
		},
		{
			name:           "Service Error",
			title:          "Test Example",
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   map[string]interface{}{"error": "service error"},
			serviceResult:  nil,
			serviceError:   errors.New("service error"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Create a mock service
			mockService := new(MockExampleService)

			// Set up expectations
			if tc.title != "" {
				mockService.On("FindExamplesByTitle", mock.Anything, tc.title).Return(tc.serviceResult, tc.serviceError)
			}

			// Create a handler with the mock service
			handler := NewExampleHandler(mockService)

			// Create a test router
			router := gin.New()
			router.GET("/examples", handler.FindExamplesByTitle)

			// Create a test request
			url := "/examples"
			if tc.title != "" {
				url += "?title=" + tc.title
			}
			req, _ := http.NewRequest("GET", url, nil)
			rec := httptest.NewRecorder()

			// Serve the request
			router.ServeHTTP(rec, req)

			// Assert status code
			assert.Equal(t, tc.expectedStatus, rec.Code)

			// Parse response body
			var response interface{}
			json.Unmarshal(rec.Body.Bytes(), &response)

			// Assert response body
			assert.Equal(t, tc.expectedBody, response)

			// Assert expectations
			mockService.AssertExpectations(t)
		})
	}
}
