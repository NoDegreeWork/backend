package dto

// CreateExampleInput represents the input for creating a new example
type CreateExampleInput struct {
	Title string `json:"title" binding:"required"`
}
