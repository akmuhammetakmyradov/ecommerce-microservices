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

# golang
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


# Docker
DOCKER_COMPOSE = sudo docker-compose -f ./deploy/docker-compose.yml

.PHONY: docker_build docker_up docker_down docker_restart docker_logs

docker_build:
	$(DOCKER_COMPOSE) build

docker_up:
	$(DOCKER_COMPOSE) up --build

docker_restart: docker_down docker_up

docker_down:
	$(DOCKER_COMPOSE) down -v

docker_logs:
	$(DOCKER_COMPOSE) logs -f
