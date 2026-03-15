up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f

run:
	go run ./cmd/api

test:
	go test -v ./...

test-coverage:
	go test -coverprofile=coverage.out ./internal/...
	go tool cover -func=coverage.out
	rm coverage.out