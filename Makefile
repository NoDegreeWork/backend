# Makefile for Console API

.PHONY: build dev test run clean docker-build docker-run docker-stop

# Go related variables
GO=go
GOFMT=gofmt
GOLINT=golint
GOBUILD=$(GO) build
GOTEST=$(GO) test
GOCLEAN=$(GO) clean
GOGET=$(GO) get
BINARY_NAME=app
BINARY_UNIX=$(BINARY_NAME)_unix

# Docker related variables
DOCKER=docker
DOCKER_COMPOSE=docker-compose

# Build the project
build:
	$(GOBUILD) -o $(BINARY_NAME) -v ./cmd/api

# Run tests
test:
	$(GOTEST) -v ./...

# Run the application
run: build
	./$(BINARY_NAME)

# Run the application in development mode
dev:
	go run ./cmd/api	

# Clean build files
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_UNIX)

# Format code
fmt:
	$(GOFMT) -s -w .

# Build docker image
docker-build:
	$(DOCKER_COMPOSE) build

# Run with docker-compose
docker-run:
	$(DOCKER_COMPOSE) up -d

# Stop docker containers
docker-stop:
	$(DOCKER_COMPOSE) down

# Run tests in docker
docker-test:
	$(DOCKER_COMPOSE) run --rm app go test -v ./...

# Show docker logs
docker-logs:
	$(DOCKER_COMPOSE) logs -f

# Enter the container shell
docker-shell:
	$(DOCKER_COMPOSE) exec app sh