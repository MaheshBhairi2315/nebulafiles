.PHONY: help dev-up dev-down build test lint proto dashboard-dev fmt

SERVICES := api-gateway storage-service metadata-service auth-service \
            protocol-gateway snapshot-service replication-service

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

dev-up: ## Start the full stack via Docker Compose
	docker compose -f deploy/docker/docker-compose.yml up -d --build

dev-down: ## Stop the stack
	docker compose -f deploy/docker/docker-compose.yml down

build: ## Build all Go services
	@for s in $(SERVICES); do echo ">> build $$s"; (cd services/$$s && go build ./...); done

test: ## Run all Go tests
	@for s in $(SERVICES); do echo ">> test $$s"; (cd services/$$s && go test ./...); done

lint: ## Lint all services
	@for s in $(SERVICES); do (cd services/$$s && golangci-lint run ./... || true); done

fmt: ## Format Go code
	@for s in $(SERVICES); do (cd services/$$s && gofmt -w .); done

proto: ## Regenerate gRPC stubs from proto/
	@echo "buf generate (configure buf.gen.yaml)"

dashboard-dev: ## Run the dashboard in dev mode
	cd dashboard && npm install && npm run dev
