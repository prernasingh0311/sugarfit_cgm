.PHONY: build run test clean deps lint

# Application
APP_NAME := cgm-spike-predictor
VERSION := 1.0.0

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GORUN := $(GOCMD) run
GOTEST := $(GOCMD) test
GOMOD := $(GOCMD) mod
GOFMT := gofmt

# Build directories
BUILD_DIR := bin
CMD_DIR := cmd/server

# Default target
all: deps build

# Install dependencies
deps:
	@echo "📦 Installing dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

# Build the application
build:
	@echo "🔨 Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) -o $(BUILD_DIR)/$(APP_NAME) ./$(CMD_DIR)
	@echo "✅ Build complete: $(BUILD_DIR)/$(APP_NAME)"

# Run the application
run:
	@echo "🚀 Starting $(APP_NAME)..."
	$(GORUN) ./$(CMD_DIR)

# Run with hot reload (requires air)
dev:
	@which air > /dev/null || go install github.com/cosmtrek/air@latest
	air

# Run tests
test:
	@echo "🧪 Running tests..."
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	@echo "🧪 Running tests with coverage..."
	$(GOTEST) -v -cover -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "📊 Coverage report: coverage.html"

# Format code
fmt:
	@echo "🎨 Formatting code..."
	$(GOFMT) -s -w .

# Lint code
lint:
	@which golangci-lint > /dev/null || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	golangci-lint run

# Clean build artifacts
clean:
	@echo "🧹 Cleaning..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# Build for multiple platforms
build-all:
	@echo "🔨 Building for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(APP_NAME)-linux-amd64 ./$(CMD_DIR)
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(APP_NAME)-darwin-amd64 ./$(CMD_DIR)
	GOOS=darwin GOARCH=arm64 $(GOBUILD) -o $(BUILD_DIR)/$(APP_NAME)-darwin-arm64 ./$(CMD_DIR)
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe ./$(CMD_DIR)
	@echo "✅ Multi-platform build complete"

# Docker build
docker-build:
	docker build -t $(APP_NAME):$(VERSION) .

# Docker run
docker-run:
	docker run -p 8080:8080 $(APP_NAME):$(VERSION)

# Example API calls
demo:
	@echo "🔮 Running demo prediction..."
	@curl -s -X POST http://localhost:8080/predict \
		-H "Content-Type: application/json" \
		-d '{"user_id":"USR_001","recent_data":[{"timestamp":"2024-01-15T08:00:00","glucose":95,"carbs":0},{"timestamp":"2024-01-15T08:15:00","glucose":98,"carbs":45,"meal_type":"Breakfast"},{"timestamp":"2024-01-15T08:30:00","glucose":115,"carbs":0},{"timestamp":"2024-01-15T08:45:00","glucose":140,"carbs":0},{"timestamp":"2024-01-15T09:00:00","glucose":158,"carbs":0}]}' | jq .

help:
	@echo "Available targets:"
	@echo "  deps          - Download and tidy dependencies"
	@echo "  build         - Build the application"
	@echo "  run           - Run the application"
	@echo "  dev           - Run with hot reload"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  fmt           - Format code"
	@echo "  lint          - Lint code"
	@echo "  clean         - Clean build artifacts"
	@echo "  build-all     - Build for multiple platforms"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run Docker container"
	@echo "  demo          - Run demo API call"
