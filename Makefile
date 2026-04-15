.PHONY: run test swagger docker-up docker-down seed lint

run:
	go run ./cmd/server

test:
	go test ./internal/... -v -count=1

test-cover:
	go test ./internal/... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

swagger:
	swag init -g cmd/server/main.go

seed:
	go run ./cmd/seed

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down -v

lint:
	golangci-lint run ./...
