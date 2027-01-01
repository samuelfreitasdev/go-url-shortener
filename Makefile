.PHONY: run test lint up down

run: ## Run the API on this machine, with Redis in Docker
	docker compose up -d --wait redis
	go run .

test: ## Run all tests
	docker compose up -d --wait redis
	go test ./...

lint: ## Check formatting and vet
	test -z "$$(gofmt -l .)" || { gofmt -d .; exit 1; }
	go vet ./...

up: ## Start the API and Redis in Docker
	docker compose up -d --build --wait

down: ## Stop the containers
	docker compose down
