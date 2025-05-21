package repositories

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/ai-workers-army/template/backdend-api-gin/internal/config"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// Repository defines the interface for Database operations
type Repository interface {
	// Collection returns a Database collection
	Collection(name string) *mongo.Collection

	// FindOne finds a single document in the specified collection
	FindOne(ctx context.Context, collection string, filter interface{}, result interface{}) error

	// InsertOne inserts a single document into the specified collection
	InsertOne(ctx context.Context, collection string, document interface{}) (primitive.ObjectID, error)

	// Find finds multiple documents in the specified collection
	Find(ctx context.Context, collection string, filter interface{}, results interface{}) error

	// Close closes the Database connection
	Close() error
}

// Database represents a Database client connection
type repository struct {
	Client   *mongo.Client
	Database *mongo.Database
	Config   *config.Config
}

// NewDatabase creates a new Database connection
func NewDatabase(cfg *config.Config) (Repository, error) {
	// Create a context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	// Set client options
	clientOptions := options.Client().ApplyURI(cfg.DatabaseURI)

	// Connect to Database
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	// Ping the Database server to verify connection
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, err
	}

	log.Println("Connected to Database")

	// Get database
	database := client.Database(cfg.Database)

	return &repository{
		Client:   client,
		Database: database,
		Config:   cfg,
	}, nil
}

// Close closes the Database connection
func (m *repository) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := m.Client.Disconnect(ctx); err != nil {
		return err
	}

	log.Println("Disconnected from Database")
	return nil
}

// Collection returns a Database collection
func (m *repository) Collection(name string) *mongo.Collection {
	return m.Database.Collection(name)
}

// FindOne finds a single document in the specified collection
func (m *repository) FindOne(ctx context.Context, collection string, filter interface{}, result interface{}) error {
	err := m.Collection(collection).FindOne(ctx, filter).Decode(result)
	// Check if the error is due to no documents being found
	if err == mongo.ErrNoDocuments {
		return errors.New("no document found matching filter")
	}
	return err
}

// InsertOne inserts a single document into the specified collection
func (m *repository) InsertOne(ctx context.Context, collection string, document interface{}) (primitive.ObjectID, error) {
	res, err := m.Collection(collection).InsertOne(ctx, document)
	if err != nil {
		return primitive.NilObjectID, err
	}

	id, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, err
	}

	return id, nil
}

// Find finds multiple documents in the specified collection
func (m *repository) Find(ctx context.Context, collection string, filter interface{}, results interface{}) error {
	cursor, err := m.Collection(collection).Find(ctx, filter)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)

	return cursor.All(ctx, results)
}
