.PHONY: up down logs run test test-coverage load-test

BASE_URL ?= http://localhost:8080
AUTH_RATE ?= 100
TRANSFER_RATE ?= 100
DURATION ?= 30s
PRE_ALLOCATED_VUS ?= 200
MAX_VUS ?= 2000
TRANSFER_USERS ?= 300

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

load-test:
	k6 run \
		-e BASE_URL=$(BASE_URL) \
		-e AUTH_RATE=$(AUTH_RATE) \
		-e TRANSFER_RATE=$(TRANSFER_RATE) \
		-e DURATION=$(DURATION) \
		-e PRE_ALLOCATED_VUS=$(PRE_ALLOCATED_VUS) \
		-e MAX_VUS=$(MAX_VUS) \
		-e TRANSFER_USERS=$(TRANSFER_USERS) \
		test/load/k6.js