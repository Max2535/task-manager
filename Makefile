.PHONY: help build run-api run-cli test clean deps

help:
	@echo "Task Manager - Available commands:"
	@echo "  make deps        - Download dependencies"
	@echo "  make build       - Build both API and CLI"
	@echo "  make build-api   - Build API server"
	@echo "  make build-cli   - Build CLI"
	@echo "  make run-api     - Run API server"
	@echo "  make run-cli     - Run CLI"
	@echo "  make test        - Run tests"
	@echo "  make clean       - Clean build artifacts"

deps:
	go mod download
	go mod tidy

build: build-api build-cli

build-api:
	go build -o bin/task-api cmd/api/main.go

build-cli:
	go build -o bin/task-cli cmd/cli/main.go

run-api:
	go run cmd/api/main.go

run-cli:
	go run cmd/cli/main.go

test:
	go test -v ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

clean:
	rm -rf bin/
	rm -f coverage.out

fmt:
	go fmt ./...

lint:
	golangci-lint run

docker-build:
	docker build -t task-manager-api .

docker-run:
	docker run -p 8080:8080 task-manager-api
