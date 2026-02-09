.PHONY: build install test clean fmt lint help

BINARY_NAME=edgectl
VERSION?=0.1.0
BUILD_DATE=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

LDFLAGS=-ldflags "-X edgectl/cmd.Version=$(VERSION) -X edgectl/cmd.BuildDate=$(BUILD_DATE) -X edgectl/cmd.GitCommit=$(GIT_COMMIT)"

help:
	@echo "edgectl - Edge node management CLI"
	@echo ""
	@echo "Targets:"
	@echo "  build    - Build the binary"
	@echo "  install  - Install to GOPATH/bin"
	@echo "  test     - Run tests"
	@echo "  coverage - Run tests with coverage"
	@echo "  clean    - Remove build artifacts"
	@echo "  fmt      - Format code"
	@echo "  lint     - Run linter"
	@echo "  run      - Build and run"

build:
	go build $(LDFLAGS) -o $(BINARY_NAME) .

install: build
	go install $(LDFLAGS) .

test:
	go test ./... -v

coverage:
	go test ./... -coverprofile=coverage.out -covermode=atomic
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

clean:
	rm -f $(BINARY_NAME) coverage.out coverage.html

fmt:
	go fmt ./...

lint: fmt
	@which golangci-lint > /dev/null || (echo "Install golangci-lint: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest" && exit 1)
	golangci-lint run ./...

run: build
	./$(BINARY_NAME) $(ARGS)
