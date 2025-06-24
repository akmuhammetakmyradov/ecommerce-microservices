DOCKER_COMPOSE = sudo docker-compose -f ./deploy/docker-compose.yml

.PHONY: docker_build docker_up docker_down docker_restart docker_logs create-network

create-network: ## 🌐 Create shared Docker network if not exists
	@sudo docker network inspect services-network >/dev/null 2>&1 || { \
		echo "🔧 Creating shared network: services-network"; \
		sudo docker network create services-network; \
	}

docker_build: ## 🛠 Build Docker image
	$(DOCKER_COMPOSE) build

docker_up: create-network ## 🚀 Start Docker containers
	$(DOCKER_COMPOSE) up --build

docker_restart: docker_down docker_up ## 🔁 Restart Docker containers

docker_down: ## 🧹 Stop and remove containers and volumes
	$(DOCKER_COMPOSE) down -v

docker_logs: ## 📜 View container logs
	$(DOCKER_COMPOSE) logs -f
