COMPOSE_FILE=docker-compose.yml
COMPOSE_LUMI=-f docker-compose.yml -f docker-compose.lumi-dev.yml

.PHONY: up down up-lumi logs build pull-ollama-model test-api tidy test test-integration test-e2e smoke

up:
	docker compose -f $(COMPOSE_FILE) up -d --build

up-lumi:
	chmod +x scripts/dev-up-with-lumi.sh
	./scripts/dev-up-with-lumi.sh

down:
	docker compose -f $(COMPOSE_FILE) down --remove-orphans
	-docker compose -f infra/docker/docker-compose.yml -p docker down --remove-orphans 2>/dev/null || true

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

# Unit tests (no DB required for most packages).
test:
	go test ./internal/...

# Integration tests against Postgres (docker compose db on :5434).
test-integration:
	DATABASE_URL=postgres://erpchat:erpchat@localhost:5434/erpchat?sslmode=disable \
	go test -tags=integration -count=1 ./tests/integration/...

# Playwright E2E (starts stack if not running).
test-e2e:
	chmod +x scripts/testing/run_e2e.sh
	./scripts/testing/run_e2e.sh smoke

smoke:
	chmod +x scripts/smoke/datalayer_e2e.sh
	./scripts/smoke/datalayer_e2e.sh
