# Console API Service

A Golang Gin framework backend API service that will eventually return MongoDB requirements data to the frontend.

## Project Structure

```
├── cmd/
│   └── api/
│       └── main.go       # Entry point for the API server
├── internal/
│   ├── api/
│   │   ├── handlers/     # HTTP request handlers
│   │   ├── middleware/   # Middleware components
│   │   └── routes/       # Route definitions
│   ├── models/           # Data models and database entities
│   ├── config/           # Application configuration
│   └── services/         # Business logic services
├── pkg/                  # Library code for external applications
├── configs/              # Configuration files
└── test/                 # Test applications and test data
```

## Features

- Gin framework with proper router configuration
- Health check endpoint (`/health`)
- MongoDB connection configuration
- Middleware for logging and recovery
- Configuration from environment variables
- Graceful shutdown

## Getting Started

### Prerequisites

- Go 1.16 or higher
- MongoDB (for phase 2)

### Environment Variables

```
PORT=8080                         # Server port
GIN_MODE=release                  # Gin mode (debug, release, test)
SERVER_TIMEOUT=30                 # Server timeout in seconds
MONGO_URI=mongodb://localhost:27017  # MongoDB connection URI
MONGO_DATABASE=console            # MongoDB database name
MONGO_TIMEOUT=10                  # MongoDB connection timeout in seconds
```

### Running the Application

```bash
# Run the application
go run cmd/api/main.go

# Build the application
go build -o console cmd/api/main.go

# Run tests
go test ./test/...
```

## API Endpoints

- `GET /health` - Health check endpoint

## Development Approach

This project follows Test-Driven Development (TDD) principles:

1. Write failing tests first
2. Implement minimal code to make tests pass
3. Refactor while maintaining passing tests