.PHONY: run test lint up down

run: ## Run the API on this machine, with Redis in Docker
	docker compose up -d --wait redis
	go run .

test: ## Run all tests
	docker compose up -d --wait redis
	go test ./...

lint: ## Check formatting and run golangci-lint in Docker
	test -z "$$(gofmt -l .)" || { gofmt -d .; exit 1; }
	docker run --rm -v "$(CURDIR)":/src -w /src golangci/golangci-lint:v2.16.0 golangci-lint run

up: ## Start the API and Redis in Docker
	docker compose up -d --build --wait

down: ## Stop the containers
	docker compose down
