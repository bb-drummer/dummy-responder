.PHONY: build run docker test clean

# Local development
build:
	go mod tidy
	go build -o dummy-responder main.go

run: build
	./dummy-responder

clean-deps:
	go mod tidy

# Docker
docker-build:
	docker build -t dummy-responder .

docker-run: docker-build
	docker run -p 8080:8080 dummy-responder

docker-compose:
	docker-compose up --build

# Testing
test:
	@echo "Testing basic functionality..."
	@curl -s "http://localhost:8080/health" | jq .
	@echo "\nTesting random response code..."
	@curl -s "http://localhost:8080/?responseCode=random&message=Hello" | jq .
	@echo "\nTesting delay..."
	@time curl -s "http://localhost:8080/?responseTime=1s&message=Delayed" | jq .

test-realtime:
	@echo "Testing WebSocket and SSE functionality..."
	@./examples/test-realtime.sh

test-sse:
	@echo "Testing SSE (Server-Sent Events) for 5 seconds..."
	@timeout 5s curl -N "http://localhost:8080/sse?sseInterval=1s&message=Test%20SSE" || echo "SSE test completed"

test-all: test test-sse
	@echo "All tests completed!"

# Cleanup
clean:
	rm -f dummy-responder
	docker rmi dummy-responder 2>/dev/null || true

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
