.PHONY: build run test clean docker-up docker-down lint

BINARY=sealed-panel
GO=go

build:
	$(GO) build -o $(BINARY) ./cmd/server

run: build
	./$(BINARY)

test:
	$(GO) test ./... -v -cover

test-coverage:
	$(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -html=coverage.out -o coverage.html
	open coverage.html

lint:
	golangci-lint run ./...

clean:
	rm -f $(BINARY) coverage.out coverage.html

docker-up:
	docker compose -f deployments/docker/docker-compose.yml up --build -d

docker-down:
	docker compose -f deployments/docker/docker-compose.yml down

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...
