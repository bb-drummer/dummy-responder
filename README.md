# 🤖 Dummy Responder Service

A simple, standalone HTTP service that responds with configurable status codes, delays, and failure rates. Perfect for testing external API integrations, simulating network conditions, and mocking services.

## 🚀 Quick Start

### Option 1: Direct Go
```bash
go run main.go
```

### Option 2: Docker
```bash
docker build -t dummy-responder .
docker run -p 8080:8080 dummy-responder
```

### Option 3: Docker Compose
```bash
docker-compose up --build
```

### Option 4: Makefile
```bash
make run          # Local build & run
make docker-run   # Docker build & run
make test         # Test functionality
```

## 📖 Usage Examples

### Basic Usage
```bash
# Simple OK response
curl http://localhost:8080/

# Custom response code
curl http://localhost:8080/?responseCode=404

# Random response code
curl http://localhost:8080/?responseCode=random
```

### Advanced Configuration
```bash
# 500ms delay + 10% failure rate
curl "http://localhost:8080/?responseTime=500ms&failureRate=0.1"

# Random delay + custom message
curl "http://localhost:8080/?responseTime=random&message=Hello%20World"

# Different content types
curl "http://localhost:8080/?contentType=text/plain&message=Plain%20text"
curl "http://localhost:8080/?contentType=text/html&message=HTML%20response"
```

### Real-world Testing Scenarios
```bash
# Simulate slow API
curl "http://localhost:8080/?responseTime=2s&message=Slow%20API"

# Simulate unreliable service (30% failure rate)
curl "http://localhost:8080/?failureRate=0.3&responseCode=200"

# Simulate random network conditions
curl "http://localhost:8080/?responseCode=random&responseTime=random&failureRate=0.1"
```

## 🔧 Configuration Parameters

| Parameter | Description | Examples | Default |
|-----------|-------------|----------|---------|
| `responseCode` | HTTP status code to return | `200`, `404`, `500`, `random` | `200` |
| `failureRate` | Probability of returning error (0-1) | `0.1` (10%), `0.5` (50%) | `0.0` |
| `responseTime` | Delay before response | `100ms`, `2s`, `random` | `0ms` |
| `message` | Custom response message | `Hello World`, `API Down` | `OK` |
| `contentType` | Response content type | `application/json`, `text/plain`, `text/html` | `application/json` |

## 🎯 Use Cases

### Development & Testing
- **Mock external APIs** during development
- **Test timeout handling** with `responseTime`
- **Test error handling** with `failureRate`
- **Simulate various HTTP status codes** for edge cases

### Load Testing
- **Baseline performance testing** without external dependencies
- **Network condition simulation** with random delays
- **Failure scenario testing** with controlled failure rates

### Demo & Prototyping
- **Quick API endpoint** for demos
- **Placeholder service** during development
- **Testing service discovery** and routing

## 🏗️ Deployment Options

### Local Development
```bash
# Just run it
go run main.go

# Or build first
go build -o dummy-responder main.go
./dummy-responder
```

### Docker
```bash
# Build and run
docker build -t dummy-responder .
docker run -p 8080:8080 dummy-responder

# Or use docker-compose
docker-compose up
```

### Kubernetes
```bash
# Apply the example manifests
kubectl apply -f k8s-example.yaml

# Port forward for local access
kubectl port-forward service/dummy-responder 8080:80
```

### Cloud Deployment
The service is stateless and lightweight (~10MB container), making it perfect for:
- **Heroku/Railway**: Single-click deployment
- **AWS Lambda**: Serverless deployment
- **Google Cloud Run**: Auto-scaling container
- **DigitalOcean Apps**: Simple container hosting

## 🔍 Response Format

### JSON Response (default)
```json
{
  "message": "Custom message or OK",
  "requestInfo": {
    "method": "GET",
    "path": "/",
    "userAgent": "curl/7.68.0",
    "remoteAddr": "127.0.0.1:12345",
    "query": "responseCode=200&message=Hello"
  },
  "timestamp": "2025-08-29T14:30:00Z",
  "config": {
    "responseCode": 200,
    "failureRate": 0.1,
    "responseTime": "500ms",
    "message": "Hello",
    "contentType": "application/json"
  }
}
```

### Health Endpoint
```bash
curl http://localhost:8080/health
```
```json
{
  "status": "healthy",
  "service": "dummy-responder",
  "timestamp": "2025-08-29T14:30:00Z"
}
```

## 🤝 Integration Examples

### Testing HTTP Clients
```go
// Test with Go
resp, err := http.Get("http://localhost:8080/?responseCode=404")
// Handle 404 error case

// Test timeout handling
client := &http.Client{Timeout: 1 * time.Second}
resp, err := client.Get("http://localhost:8080/?responseTime=2s")
// Should timeout
```

### Kubernetes Service Mesh Testing
```yaml
# Test service discovery
apiVersion: v1
kind: Service
metadata:
  name: external-api-mock
spec:
  selector:
    app: dummy-responder
  ports:
  - port: 80
    targetPort: 8080
```

### CI/CD Pipeline Testing
```yaml
# .github/workflows/test.yml
- name: Start dummy service
  run: docker run -d -p 8080:8080 dummy-responder

- name: Test API integration
  run: |
    # Test success case
    curl -f http://localhost:8080/?responseCode=200
    
    # Test error handling
    curl -f http://localhost:8080/?responseCode=500 || echo "Error handled correctly"
```

## 🎉 Why This is Useful

1. **No Dependencies**: Single binary, no database, no configuration files
2. **Fast Startup**: Starts in milliseconds
3. **Flexible**: Configure everything via URL parameters
4. **Realistic**: Simulates real-world network conditions
5. **Portable**: Runs anywhere Go runs
6. **Lightweight**: <10MB Docker image
7. **Debuggable**: Returns request information for troubleshooting

Perfect for testing, mocking, and simulating external services! 🚀

## 🛠️ Development

### Project Structure
```
dummy-responder/
├── main.go              # Main application
├── Dockerfile           # Container build
├── docker-compose.yml   # Local development
├── Makefile            # Build automation
├── k8s-example.yaml    # Kubernetes deployment
├── README.md           # This file
└── examples/           # Usage examples
```

### Building
```bash
# Initialize Go module
go mod init dummy-responder

# Build binary
go build -o dummy-responder main.go

# Run tests (if any)
go test ./...
```

### Contributing
This is a simple utility service. Feel free to extend it with:
- Additional response formats
- More sophisticated delay patterns
- Request/response logging
- Metrics collection
- Configuration files
- Rate limiting simulation

---

*Created: August 29, 2025*
*A simple but powerful tool for testing and development* 🎯
