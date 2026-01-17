.PHONY: build test clean install lint

# Build the binary
build:
	go build -o bin/skydra cmd/skydra/main.go

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o bin/skydra-linux-amd64 cmd/skydra/main.go
	GOOS=darwin GOARCH=amd64 go build -o bin/skydra-darwin-amd64 cmd/skydra/main.go
	GOOS=darwin GOARCH=arm64 go build -o bin/skydra-darwin-arm64 cmd/skydra/main.go
	GOOS=windows GOARCH=amd64 go build -o bin/skydra-windows-amd64.exe cmd/skydra/main.go

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Install locally
install:
	go install cmd/skydra/main.go

# Lint code
lint:
	golangci-lint run

# Format code
fmt:
	go fmt ./...

# Tidy dependencies
tidy:
	go mod tidy

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Development setup
dev-setup:
	go mod tidy
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run locally
run:
	go run cmd/skydra/main.go

# Help
help:
	@echo "Available targets:"
	@echo "  build        - Build the binary"
	@echo "  build-all    - Build for multiple platforms"
	@echo "  test         - Run tests"
	@echo "  test-coverage- Run tests with coverage"
	@echo "  install      - Install locally"
	@echo "  lint         - Lint code"
	@echo "  fmt          - Format code"
	@echo "  tidy         - Tidy dependencies"
	@echo "  clean        - Clean build artifacts"
	@echo "  dev-setup    - Set up development environment"
	@echo "  run          - Run locally"
	@echo "  help         - Show this help"