.PHONY: build run docker test clean

# Local development
build:
	go mod init dummy-responder 2>/dev/null || true
	go build -o dummy-responder main.go

run: build
	./dummy-responder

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
