APP_NAME := stocks
BIN_DIR := bin
PORT := 8081

# db parametrs
DB_NAME := stocks
DB_PASSWORD := stocks1234
DB_USER := user_stocks
POSTGRESQL_URL := "postgresql://${DB_USER}:${DB_PASSWORD}@localhost:5432/${DB_NAME}?sslmode=disable"
MIGRATE_VERSION := ${v}

.PHONY: build run test clean migrate migrateup migratedown migratefix

build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/$(APP_NAME) ./cmd/main.go

run: build
	@echo "Running $(APP_NAME) on port $(PORT)..."
	@./$(BIN_DIR)/$(APP_NAME) -port $(PORT)

test:
	@echo "Testing $(APP_NAME)..."
	@go test -v ./...

clean:
	@echo "Cleaning $(APP_NAME)..."
	@rm -rf $(BIN_DIR)
	@go clean

# migration
migrate:
	migrate create -ext sql -dir internal/migrations -seq init_${DB_NAME}

migrateup:
	migrate -database ${POSTGRESQL_URL} -path internal/migrations -verbose up ${MIGRATE_VERSION}

migratedown:
	migrate -database ${POSTGRESQL_URL} -path internal/migrations -verbose down ${MIGRATE_VERSION}

migratefix:
	migrate -database ${POSTGRESQL_URL} -path internal/migrations -verbose force ${MIGRATE_VERSION}

dockercompose_up:
	sudo docker-compose -f ./deploy/docker-compose.yml up
