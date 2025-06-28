APP_NAME := stocks
BIN_DIR := bin
PORT := 8081

.PHONY: build run test clean

build: ## 🔨 Build the Cart app
	@echo "🔨 Building $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/$(APP_NAME) ./cmd/main.go

run: build ## 🚀 Run the Cart app locally
	@echo "🚀 Running $(APP_NAME) on port $(PORT)..."
	@./$(BIN_DIR)/$(APP_NAME) -port $(PORT)

test: ## 🧪 Run unit tests
	@echo "🧪 Testing $(APP_NAME)..."
	@go test -v ./...

clean: ## 🧹 Clean build files
	@echo "🧹 Cleaning $(APP_NAME) build files..."
	@rm -rf $(BIN_DIR)
	@go clean

