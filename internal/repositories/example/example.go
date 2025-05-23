package repositories

import (
	"context"

	"github.com/ai-workers-army/template/backdend-api-gin/internal/models"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ExampleRepository defines the interface for example operations
type ExampleRepository interface {
	Create(ctx context.Context, example *models.Example) (primitive.ObjectID, error)
	FindByTitle(ctx context.Context, title string) ([]models.Example, error)
}

// MongoExampleRepository implements the ExampleRepository interface
type exampleRepository struct {
	db repositories.Repository
}

// NewExampleRepository creates a new example repository
func NewExampleRepository(db repositories.Repository) ExampleRepository {
	return &exampleRepository{db: db}
}

// Create adds a new example to the database
func (r *exampleRepository) Create(ctx context.Context, example *models.Example) (primitive.ObjectID, error) {
	// Insert the example into the database
	return r.db.InsertOne(ctx, "examples", example)
}

// FindByTitle finds examples by title in the database
func (r *exampleRepository) FindByTitle(ctx context.Context, title string) ([]models.Example, error) {
	// Create filter for title search
	filter := map[string]interface{}{
		"title": title,
	}

	// Create slice to hold results
	var examples []models.Example

	// Find examples matching the filter
	err := r.db.Find(ctx, "examples", filter, &examples)
	return examples, err
}
