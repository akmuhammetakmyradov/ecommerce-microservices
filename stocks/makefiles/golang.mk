APP_NAME := stocks
BIN_DIR := bin
PORT := 8081
COVERAGE_FILE := coverage.out

.PHONY: build run test clean coverage generate_mocks mock_repo mock_tm mock_service test_integration

# 🔨 Build & Run
build: ## 🔨 Build the $(APP_NAME) app
	@echo "🔨 Building $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/$(APP_NAME) ./cmd/main.go

run: build ## 🚀 Run the $(APP_NAME) app locally
	@echo "🚀 Running $(APP_NAME) on port $(PORT)..."
	@./$(BIN_DIR)/$(APP_NAME) -port $(PORT)

clean: ## 🧹 Clean build files
	@echo "🧹 Cleaning $(APP_NAME) build files..."
	@rm -rf $(BIN_DIR) $(COVERAGE_FILE)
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
generate_mocks: mock_repo mock_tm mock_service ## 🔁 Generate all mocks

mock_repo:
	@echo "🧪 Generating StockRepository mock..."
	@mkdir -p internal/repository/mocks
	minimock -i stocks/internal/repository/interfaces.StockRepository \
	         -o internal/repository/mocks -s "_mock.go"

mock_tm:
	@echo "🧪 Generating TransactionManager mock..."
	@mkdir -p internal/service/mocks
	minimock -i github.com/avito-tech/go-transaction-manager/trm/v2.Manager \
	         -o internal/service/mocks -s "_mock.go"

mock_service:
	@echo "🧪 Generating StockService mock..."
	@mkdir -p internal/delivery/http/handler/mocks
	minimock -i stocks/internal/service.StockService \
	         -o internal/delivery/http/handler/mocks -s "_mock.go"


test_integration:##🧪 INTEGRATION TEST
	@echo "🧪 Running integration tests..."
	INTEGRATION_TEST=1 go test -count=1 ./test/integration/ -v