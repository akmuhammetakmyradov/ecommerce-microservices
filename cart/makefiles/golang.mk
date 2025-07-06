APP_NAME := cart
BIN_DIR := bin
PORT := 8080
COVERAGE_FILE := coverage.out

.PHONY: build run test clean

build: ## 🔨 Build the Cart app
	@echo "🔨 Building $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/$(APP_NAME) ./cmd/main.go

run: build ## 🚀 Run the Cart app locally
	@echo "🚀 Running $(APP_NAME) on port $(PORT)..."
	@./$(BIN_DIR)/$(APP_NAME) -port $(PORT)

clean: ## 🧹 Clean build files
	@echo "🧹 Cleaning $(APP_NAME) build files..."
	@rm -rf $(BIN_DIR)
	@go clean

# 🧪 Testing
test: unit_test test_integration

unit_test: generate_mocks ## 🧪 Run unit tests
	@echo "🧪 Testing $(APP_NAME)..."
	@go test -v ./...

coverage: generate_mocks ## 📊 Generate and view coverage report
	@echo "📊 Generating coverage report..."
	@go test ./... -coverprofile=$(COVERAGE_FILE)
	@go tool cover -html=$(COVERAGE_FILE)

# 🔧 Mocks
generate_mocks: mock_cart_repo mock_stock_service mock_service ## 🔁 Generate all mocks

mock_cart_repo:
	@echo "🧪 Generating CartRepository mock..."
	@mkdir -p internal/repository/mocks
	minimock -i cart/internal/repository/interfaces.CartRepository \
	         -o internal/repository/mocks -s "_mock.go"

mock_stock_service:
	@echo "🧪 Generating StockService mock..."
	@mkdir -p internal/repository/mocks
	minimock -i cart/internal/repository/interfaces.StockService \
	         -o internal/repository/mocks -s "_mock.go"

mock_service:
	@echo "🧪 Generating CartService mock..."
	@mkdir -p internal/delivery/http/handler/mocks
	minimock -i cart/internal/service.CartService \
	         -o internal/delivery/http/handler/mocks -s "_mock.go"

test_integration:##🧪 INTEGRATION TEST
	@echo "🧪 Running integration tests..."
	INTEGRATION_TEST=1 go test -count=1 ./test/integration/ -v
