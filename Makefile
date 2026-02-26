.PHONY: lint test build clean docker-build docker-run

# Lint runs custom namedreturns linter followed by golangci-lint.
lint:
	@echo "Running namedreturns linter..."
	namedreturns ./...
	@echo "Running golangci-lint..."
	golangci-lint run

# Test runs all tests.
test:
	go test -v -race -cover ./...

# Build compiles the terraform-monitor binary.
build:
	mkdir -p bin
	go build -o bin/terraform-monitor .

# Clean removes build artifacts.
clean:
	rm -rf bin/

# Docker build creates the container image.
docker-build:
	docker build -t terraform-monitor:latest .

# Docker run starts the container with a local config.
docker-run:
	docker run -p 9090:9090 -v $(PWD)/examples/config.yaml:/etc/terraform-monitor/config.yaml:ro terraform-monitor:latest
