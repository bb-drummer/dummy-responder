.PHONY: build run docker test clean docs

default: update lint build

update:
	go get -u ./...
	go mod tidy

lint:
	set -e
	go install honnef.co/go/tools/cmd/staticcheck@latest
	go vet ./...
	staticcheck -fail -SA1019 ./...

fmt:
	go fmt ./...
	go mod tidy

# Local development
build:
	go mod tidy
	go build -o dummy-responder ./cmd/dummy-responder

run: build
	./dummy-responder

run-custom-port: build
	./dummy-responder -port 9090

run-env-port: build
	PORT=3000 ./dummy-responder

run-config: build
	./dummy-responder -config config.yml

gen-config: build
	./dummy-responder -gen-config

help: build
	./dummy-responder -help

clean-deps:
	go mod tidy

run-dev:
	go install github.com/mitranim/gow@latest
	DEBUG=1 gow -c run -ldflags "-X 'gitlab.bjoernbartels.earth/devops/dummy-responder/cli.GitCommit=dev'" ./cmd/dummy-responder/main.go

# API Documentation with Swagger
ci-docs:
	@echo "Generating Swagger documentation..."
	@go install github.com/swaggo/swag/cmd/swag@latest
	@cd cmd/dummy-responder && swag init -g main.go -o ../../docs --parseDependency --parseInternal
	@echo "Swagger docs generated at ./docs/"

docs:
	@echo "Generating Swagger documentation with Docker..."
	rm -rf docs; mkdir -p docs
	@docker run --rm -v $(shell pwd):/code ghcr.io/swaggo/swag:v1.16.6 init -g ./cmd/dummy-responder/main.go -o ./docs
	@echo "Swagger docs generated at ./docs/"

# Docker
docker-build:
	docker build -t dummy-responder .

docker-run: docker-build
	docker run -p 8080:8080 dummy-responder

docker-compose:
	docker-compose up --build

# Testing
test-basic:
	@echo "Starting dummy-responder in the background..."
	./dummy-responder &
	@sleep 2
	@echo "Testing basic functionality..."
	@curl -vvv -s "http://localhost:8080/health" | jq .
	@echo "\nTesting random response code..."
	@curl -vvv -s "http://localhost:8080/?responseCode=random&message=Hello" | jq .
	@echo "\nTesting delay..."
	@time curl -vvv -s "http://localhost:8080/?responseTime=1s&message=Delayed" | jq .
	@echo "Stopping dummy-responder..."
	@pkill dummy-responder
	@sleep 2

# Testing targets
test-realtime:
	@echo "Testing WebSocket and SSE functionality..."
	./dummy-responder &
	@sleep 2
	./examples/test-realtime.sh
	@pkill dummy-responder

test-scenarios:
	@echo "Testing WebSocket and SSE functionality..."
	./dummy-responder &
	@sleep 2
	./examples/test-scenarios.sh
	@pkill dummy-responder
	@sleep 2

test-sse:
	@echo "Testing SSE (Server-Sent Events) for 5 seconds..."
	./dummy-responder &
	@sleep 2
	@timeout 5s curl -N "http://localhost:8080/sse?sseInterval=1s&message=Test%20SSE" || echo "SSE test completed"
	@pkill dummy-responder
	@sleep 2

test-config:
	@echo "Testing configuration system..."
	./examples/test-configuration.sh

test-e2e:
	@echo "Running End-to-End Tests..."
	@$(MAKE) test-config
	@$(MAKE) test-basic
	@$(MAKE) test-realtime
	@$(MAKE) test-scenarios
	@$(MAKE) test-sse
	@echo "All tests completed!"

test:
	@echo "Running Unit Tests..."
	go test -v ./...

# update version info in source files
version-tag:
	@echo "Dummy Responder Version: $(shell git describe --tags --always)"
	@sed -i '' 's/<VERSION>/$(shell git tag | tail -n 1)/g' ./cmd/dummy-responder/main.go
	@sed -i '' 's/<VERSION>/$(shell git tag | tail -n 1)/g' ./website/docs/.vitepress/config.js

version-commit:
	@echo "Embedding Git Commit Hash: $(shell git rev-parse --short HEAD)"
	@sed -i '' 's/<VERSION>/$(shell git tag | tail -n 1)-$(shell git rev-parse --short HEAD)/g' ./cmd/dummy-responder/main.go
	@sed -i '' 's/<VERSION>/$(shell git tag | tail -n 1)-$(shell git rev-parse --short HEAD)/g' ./website/docs/.vitepress/config.js

# create certificates for localhost and other dev domains
# requires mkcert:
# @see https://github.com/FiloSottile/mkcert
cert:
	rm -rf .cert && mkdir -p .cert && mkcert -key-file ./.cert/key.pem -cert-file ./.cert/cert.pem "localhost" "host.docker.internal" "responder.bjoernbartels.tech" "api.responder.bjoernbartels.tech" "responder-local.bjoernbartels.tech" "api-local.responder.bjoernbartels.tech"

# Cleanup
clean:
	rm -f dummy-responder
	rm -f config.yml
	docker rmi dummy-responder 2>/dev/null || true

clean-docs:
	rm -rf ./docs/

clean-all: clean clean-docs

# Quick deployment examples
deploy-k8s:
	@echo "Example Kubernetes deployment:"
	@cat k8s-example.yaml

install:
	@echo "Quick install options:"
	@echo "1. Local:        make run"
	@echo "2. Docker:       make docker-run"
	@echo "3. Compose:      make docker-compose"
	@echo "4. Direct Go:    go run main.go"
	@echo "5. Docs:         make docs"
	@echo "6. Test all:     make test-all"
	@echo "7. Test config:  make test-config"
