COMPOSE_FILE=infra/docker/docker-compose.yml

.PHONY: up down logs build pull-ollama-model test-api tidy test

up:
	docker compose -f $(COMPOSE_FILE) up -d --build

down:
	docker compose -f $(COMPOSE_FILE) down

logs:
	docker compose -f $(COMPOSE_FILE) logs -f api nl-engine dashboard

logs-nl:
	docker compose -f $(COMPOSE_FILE) logs -f nl-engine

build:
	docker compose -f $(COMPOSE_FILE) build api worker dashboard

pull-ollama-model:
	docker compose -f $(COMPOSE_FILE) exec ollama ollama pull llama3.2

test-api:
	curl -s http://localhost:8080/api/v1/health

tidy:
	go mod tidy

test:
	go test ./...
