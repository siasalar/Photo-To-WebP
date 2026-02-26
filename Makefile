.PHONY: run stop build test lint clean help
.DEFAULT_GOAL := help

## run          Start the application (requires Docker)
run:
	@docker compose up --build -d
	@echo ""
	@echo "  Photo-To-WebP is running at http://localhost:8080"
	@echo "  Run 'make stop' to stop the server."
	@echo ""

## stop         Stop the running application
stop:
	@docker compose down

## build        Build the Docker image
build:
	@docker compose build

## test         Run all tests
test:
	@docker build --target builder -t photo-to-webp-test .
	@docker run --rm photo-to-webp-test go test -v -race ./...

## lint         Run Go linter
lint:
	@docker build --target builder -t photo-to-webp-test .
	@docker run --rm photo-to-webp-test go vet ./...

## clean        Remove containers and images
clean:
	@docker compose down --rmi local --volumes 2>/dev/null || true

## help         Show available commands
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@awk '/^## /{sub(/^## /,"  "); print}' $(MAKEFILE_LIST)
