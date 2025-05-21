package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Example represents a example in the examples collection
type Example struct {
	ID    primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Title string             `bson:"title" json:"title"`
}
