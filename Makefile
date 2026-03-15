.PHONY: up down logs run test test-coverage

up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f

run:
	export $(shell grep -v '^#' .env.local | xargs) && go run ./cmd/api

test:
	export $(shell grep -v '^#' .env.local | xargs) && go test -v ./...

test-coverage:
	export $(shell grep -v '^#' .env.local | xargs) && go test -coverprofile=coverage.out ./internal/...
	go tool cover -func=coverage.out
	rm coverage.out