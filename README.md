# 🤖 Dummy Responder Service

A simple, standalone HTTP service that responds with configurable status codes, delays, and failure rates. Now with **WebSocket** and **Server-Sent Events (SSE)** support for real-time communication testing! Perfect for testing external API integrations, simulating network conditions, and mocking services.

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

### Basic HTTP Usage
```bash
# Simple OK response
curl http://localhost:8080/

# Custom response code
curl http://localhost:8080/?responseCode=404

# Random response code
curl http://localhost:8080/?responseCode=random
```

### Advanced HTTP Configuration
```bash
# 500ms delay + 10% failure rate
curl "http://localhost:8080/?responseTime=500ms&failureRate=0.1"

# Random delay + custom message
curl "http://localhost:8080/?responseTime=random&message=Hello%20World"

# Different content types
curl "http://localhost:8080/?contentType=text/plain&message=Plain%20text"
curl "http://localhost:8080/?contentType=text/html&message=HTML%20response"
```

### 🌐 WebSocket Usage
```bash
# Test WebSocket connection with wscat or websocat
# Install: npm install -g wscat
wscat -c "ws://localhost:8080/ws?message=Hello%20WebSocket&wsInterval=3s"

# Or use the built-in test page
open http://localhost:8080/test
```

### 📡 Server-Sent Events (SSE) Usage
```bash
# Test SSE with curl
curl "http://localhost:8080/sse?message=Hello%20SSE&sseInterval=2s"

# Or use the built-in test page
open http://localhost:8080/test
```

### Real-world Testing Scenarios
```bash
# Simulate slow API
curl "http://localhost:8080/?responseTime=2s&message=Slow%20API"

# Simulate unreliable service (30% failure rate)
curl "http://localhost:8080/?failureRate=0.3&responseCode=200"

# WebSocket with fast updates
wscat -c "ws://localhost:8080/ws?wsInterval=500ms&message=Fast%20Updates"

# SSE with custom intervals
curl "http://localhost:8080/sse?sseInterval=5s&message=Slow%20Events"
```

## 🔧 Configuration Parameters

| Parameter | Description | Examples | Default | Applies To |
|-----------|-------------|----------|---------|------------|
| `responseCode` | HTTP status code to return | `200`, `404`, `500`, `random` | `200` | HTTP |
| `failureRate` | Probability of returning error (0-1) | `0.1` (10%), `0.5` (50%) | `0.0` | HTTP |
| `responseTime` | Delay before response | `100ms`, `2s`, `random` | `0ms` | HTTP |
| `message` | Custom response message | `Hello World`, `API Down` | `OK` | All |
| `contentType` | Response content type | `application/json`, `text/plain`, `text/html` | `application/json` | HTTP |
| `wsInterval` | WebSocket message interval | `1s`, `500ms`, `5s` | `5s` | WebSocket |
| `sseInterval` | SSE event interval | `1s`, `2s`, `10s` | `3s` | SSE |

## 🎯 Use Cases

### Development & Testing
- **Mock external APIs** during development
- **Test timeout handling** with `responseTime`
- **Test error handling** with `failureRate`
- **Simulate various HTTP status codes** for edge cases
- **Test WebSocket connections** and real-time features
- **Test Server-Sent Events** for live updates

### Real-time Communication Testing
- **WebSocket connection stability** testing
- **SSE event streaming** validation
- **Real-time notification** system testing
- **Live dashboard** data simulation
- **Chat application** backend simulation

### Load Testing
- **Baseline performance testing** without external dependencies
- **Network condition simulation** with random delays
- **Failure scenario testing** with controlled failure rates
- **Real-time connection** load testing

### Demo & Prototyping
- **Quick API endpoint** for demos
- **Placeholder service** during development
- **Testing service discovery** and routing
- **Real-time feature** demonstrations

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
    "contentType": "application/json",
    "wsInterval": "5s",
    "sseInterval": "3s"
  }
}
```

### WebSocket Message Format
```json
{
  "message": "Hello WebSocket",
  "counter": 1,
  "timestamp": "2025-08-29T14:30:00Z",
  "service": "dummy-responder",
  "type": "websocket"
}
```

### SSE Event Format
```
id: 1
event: message
data: {"message":"Hello SSE","counter":1,"timestamp":"2025-08-29T14:30:00Z","service":"dummy-responder","type":"sse"}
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

## 🧪 Built-in Test Page

Visit `http://localhost:8080/test` for an interactive test page where you can:
- Test WebSocket connections with custom intervals and messages
- Test SSE streams with configurable parameters
- See real-time connection status and message logs
- Easily connect/disconnect and experiment with different settings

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

### Available Endpoints

| Endpoint | Protocol | Description | Example |
|----------|----------|-------------|---------|
| `/` | HTTP | Main endpoint with configurable responses | `/?responseCode=200&message=Hello` |
| `/health` | HTTP | Health check endpoint | Always returns service status |
| `/ws` | WebSocket | WebSocket endpoint with streaming messages | `ws://localhost:8080/ws?wsInterval=2s` |
| `/sse` | HTTP | Server-Sent Events endpoint | `/sse?sseInterval=1s&message=Event` |
| `/events` | HTTP | Alternative SSE endpoint | Same as `/sse` |
| `/test` | HTTP | Interactive test page | Built-in UI for testing WebSocket & SSE |
| `/swagger/` | HTTP | **OpenAPI documentation** | **Interactive API documentation** |

### 📚 API Documentation

The service automatically generates **OpenAPI/Swagger documentation** with interactive API explorer:

```bash
# Generate documentation (included in build)
make docs

# View interactive API docs
open http://localhost:8080/swagger/

# Access raw OpenAPI spec
curl http://localhost:8080/swagger/doc.json
```

**Features:**
- ✅ **Complete API documentation** for all endpoints
- ✅ **Interactive testing** directly from the docs
- ✅ **Request/response examples** with proper schemas
- ✅ **Parameter descriptions** and validation
- ✅ **Response format specifications** for all content types
- ✅ **WebSocket and SSE endpoint** documentation

### Project Structure
```
dummy-responder/
├── main.go              # Main application with WebSocket & SSE support
├── Dockerfile           # Container build
├── docker-compose.yml   # Local development
├── Makefile            # Build automation with Swagger generation
├── k8s-example.yaml    # Kubernetes deployment
├── README.md           # This file
├── docs/               # Auto-generated Swagger documentation
│   ├── docs.go         # Generated Go docs
│   ├── swagger.json    # OpenAPI JSON spec
│   └── swagger.yaml    # OpenAPI YAML spec
└── examples/           # Usage examples
    ├── test-scenarios.sh     # Executable test script
    ├── client-test.go        # Go client testing example
    ├── load-testing.md       # Load testing examples
    ├── ci-cd-integration.md  # CI/CD pipeline examples
    └── realtime-test.html    # WebSocket & SSE test page
```

### Building
```bash
# Build with documentation generation
make build

# Generate API documentation only
make docs

# Initialize Go module (if needed)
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
