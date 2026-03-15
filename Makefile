TEST_DATABASE_URL ?= postgres://postgres:postgres@localhost:5433/merchshop?sslmode=disable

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
	TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -v ./...

test-coverage:
	TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -coverprofile=coverage.out ./internal/...
	go tool cover -func=coverage.out
	rm coverage.out