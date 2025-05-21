# Build stage
FROM golang:1.24.3-alpine AS builder

# Set working directory
WORKDIR /app

# Install necessary build tools
RUN apk add --no-cache git

# Copy go.mod and go.sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o console ./cmd/api

# Final stage
FROM alpine:3.19

# Set working directory
WORKDIR /app

# Install necessary runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Create a non-root user
RUN adduser -D -g '' appuser

# Copy the binary from the builder stage
COPY --from=builder /app/console /app/

# Use non-root user
USER appuser

# Expose port
EXPOSE 8080

# Command to run the application
CMD ["/app/console"]