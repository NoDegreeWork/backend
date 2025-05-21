package handlers

import (
	"net/http"

	"github.com/ai-workers-army/template/backdend-api-gin/internal/dto"
	services "github.com/ai-workers-army/template/backdend-api-gin/internal/services/example"
	"github.com/gin-gonic/gin"
)

// ExampleHandler handles HTTP requests related to examples
type ExampleHandler struct {
	exampleService services.ExampleService
}

// NewExampleHandler creates a new example handler
func NewExampleHandler(exampleService services.ExampleService) *ExampleHandler {
	return &ExampleHandler{exampleService: exampleService}
}

// CreateExample handles the creation of a new example
func (h *ExampleHandler) CreateExample(c *gin.Context) {
	var input dto.CreateExampleInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := h.exampleService.CreateExample(c.Request.Context(), &input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// FindExamplesByTitle handles finding examples by title
func (h *ExampleHandler) FindExamplesByTitle(c *gin.Context) {
	title := c.Query("title")
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title parameter is required"})
		return
	}

	examples, err := h.exampleService.FindExamplesByTitle(c.Request.Context(), title)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, examples)
}
