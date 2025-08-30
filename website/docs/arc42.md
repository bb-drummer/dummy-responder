# Architecture Documentation (arc42)

## Introduction and Goals

### Requirements Overview

The **Dummy Responder** is a lightweight, configurable mock service designed for testing and development workflows. It provides a simple yet powerful way to simulate various network conditions, response patterns, and failure modes across multiple protocols.

### Quality Goals

| Priority | Quality Goal | Scenario |
|----------|--------------|----------|
| 1 | **Simplicity** | Zero-configuration startup with sensible defaults |
| 2 | **Flexibility** | Configurable responses via query parameters or JSON |
| 3 | **Performance** | Handle concurrent requests with minimal resource usage |
| 4 | **Reliability** | Graceful error handling and proper resource cleanup |
| 5 | **Observability** | Comprehensive logging and metrics |

### Stakeholders

| Role | Contact | Expectations |
|------|---------|--------------|
| **Developers** | Development Teams | Easy integration, comprehensive documentation |
| **QA Engineers** | Testing Teams | Reliable test scenarios, failure simulation |
| **DevOps Engineers** | Infrastructure Teams | Container-ready, K8s deployment |
| **Product Managers** | Product Teams | Stable testing environments |

## Architecture Constraints

### Technical Constraints

- **Programming Language**: Go (for performance and concurrency)
- **HTTP Framework**: Standard `net/http` library
- **WebSocket Support**: `golang.org/x/net/websocket`
- **Documentation**: Auto-generated OpenAPI/Swagger specs
- **Deployment**: Docker containers, Kubernetes manifests

### Organizational Constraints

- **Open Source**: MIT License for maximum reusability
- **Documentation**: Self-documenting through code and examples
- **Dependencies**: Minimal external dependencies for security

## System Scope and Context

### Business Context

```mermaid
graph TB
    Dev[Development Teams] --> DR[Dummy Responder]
    QA[QA Teams] --> DR
    CI[CI/CD Pipelines] --> DR
    LT[Load Testing Tools] --> DR
    
    DR --> Logs[Application Logs]
    DR --> Metrics[Performance Metrics]
    DR --> Swagger[API Documentation]
```

### Technical Context

```mermaid
graph LR
    Client[HTTP Clients] --> |HTTP/REST| DR[Dummy Responder]
    WSClient[WebSocket Clients] --> |WebSocket| DR
    SSEClient[SSE Clients] --> |Server-Sent Events| DR
    Browser[Web Browser] --> |Swagger UI| DR
    
    DR --> Logger[Structured Logging]
    DR --> Health[Health Endpoints]
```

## Solution Strategy

### Technology Decisions

| Aspect | Decision | Rationale |
|--------|----------|-----------|
| **Language** | Go | High performance, excellent concurrency, minimal dependencies |
| **HTTP Server** | `net/http` | Standard library, battle-tested, no external dependencies |
| **WebSocket** | `golang.org/x/net/websocket` | Official Go extension, well-maintained |
| **Documentation** | Swagger/OpenAPI | Industry standard, interactive testing |
| **Deployment** | Docker + K8s | Container-native, cloud-ready |

### Architectural Patterns

- **Single Binary**: Self-contained executable with no external dependencies
- **Handler-Based Routing**: Clean separation of protocol handlers
- **Configuration via Parameters**: Query parameters and environment variables
- **Graceful Shutdown**: Proper resource cleanup and connection handling

## Building Block View

### Level 1: System Overview

```mermaid
graph TB
    subgraph "Dummy Responder Service"
        Main[main.go]
        HTTP[HTTP Handler]
        WS[WebSocket Handler]
        SSE[SSE Handler]
        Config[Configuration]
        Logger[Logging]
    end
    
    Client --> HTTP
    WSClient --> WS
    SSEClient --> SSE
    
    HTTP --> Logger
    WS --> Logger
    SSE --> Logger
```

### Level 2: Component Details

```mermaid
graph TB
    subgraph "HTTP Handler"
        Router[Request Router]
        Params[Parameter Parser]
        Response[Response Builder]
        Delay[Delay Simulator]
        Failure[Failure Simulator]
    end
    
    subgraph "WebSocket Handler"
        WSRouter[WS Router]
        WSConn[Connection Manager]
        WSBroadcast[Broadcast Manager]
    end
    
    subgraph "SSE Handler"
        SSERouter[SSE Router]
        SSEConn[SSE Connections]
        SSEStream[Event Streaming]
    end
```

## Runtime View

### Scenario 1: HTTP Request with Delay

```mermaid
sequenceDiagram
    participant Client
    participant DR as Dummy Responder
    participant Logger
    
    Client->>DR: GET /?delay=2s&status=201
    DR->>Logger: Log incoming request
    DR->>DR: Parse parameters
    DR->>DR: Sleep for 2 seconds
    DR->>DR: Build response (201)
    DR->>Client: HTTP 201 Created
    DR->>Logger: Log response sent
```

### Scenario 2: WebSocket Communication

```mermaid
sequenceDiagram
    participant Client
    participant DR as Dummy Responder
    participant WS as WebSocket Handler
    
    Client->>DR: WebSocket Upgrade Request
    DR->>WS: Initialize WebSocket connection
    WS->>Client: WebSocket connection established
    Client->>WS: Send message: "Hello"
    WS->>Client: Echo: "Echo: Hello"
    WS->>Client: Broadcast: "Client connected"
```

### Scenario 3: Server-Sent Events

```mermaid
sequenceDiagram
    participant Client
    participant DR as Dummy Responder
    participant SSE as SSE Handler
    
    Client->>DR: GET /events
    DR->>SSE: Initialize SSE stream
    SSE->>Client: Connection: keep-alive
    loop Every 5 seconds
        SSE->>Client: data: {"timestamp": "...", "message": "..."}
    end
```

## Deployment View

### Container Deployment

```mermaid
graph TB
    subgraph "Container Runtime"
        subgraph "Dummy Responder Container"
            App[Go Binary]
            Config[Environment Variables]
        end
    end
    
    subgraph "Network"
        Port8080[Port 8080]
    end
    
    App --> Port8080
    Config --> App
```

### Kubernetes Deployment

```mermaid
graph TB
    subgraph "Kubernetes Cluster"
        subgraph "Namespace"
            Deployment[Deployment]
            Service[Service]
            ConfigMap[ConfigMap]
        end
        
        subgraph "Pod"
            Container[Dummy Responder Container]
        end
    end
    
    Deployment --> Container
    Service --> Container
    ConfigMap --> Container
```

## Cross-cutting Concepts

### Logging Strategy

```mermaid
graph LR
    Request[HTTP Request] --> Handler[Request Handler]
    Handler --> Logger[Structured Logger]
    Logger --> Stdout[Standard Output]
    Logger --> Metrics[Request Metrics]
```

**Log Levels:**
- `INFO`: Normal operations, request/response logging
- `WARN`: Unusual conditions, parameter validation issues  
- `ERROR`: System errors, connection failures
- `DEBUG`: Detailed diagnostic information

### Error Handling

```mermaid
graph TB
    Error[Error Occurs] --> Check{Error Type}
    Check -->|Client Error| Client4xx[Return 4xx]
    Check -->|Server Error| Server5xx[Return 5xx]
    Check -->|System Error| Log[Log Error]
    
    Client4xx --> Response[Send Response]
    Server5xx --> Response
    Log --> Response
```

### Configuration Management

| Parameter | Source | Default | Description |
|-----------|--------|---------|-------------|
| `PORT` | Environment | `8080` | HTTP server port |
| `status` | Query Parameter | `200` | HTTP response status |
| `delay` | Query Parameter | `0` | Response delay |
| `content-type` | Query Parameter | `text/plain` | Response content type |
| `failure-rate` | Query Parameter | `0` | Failure simulation percentage |

## Design Decisions

### ADR-001: Use Standard Library HTTP Server

**Status**: Accepted

**Context**: Need performant, reliable HTTP server with minimal dependencies.

**Decision**: Use Go's standard `net/http` library.

**Consequences**: 
- ✅ Zero external dependencies for HTTP
- ✅ Battle-tested, well-documented
- ✅ Excellent performance characteristics
- ❌ More verbose than some frameworks

### ADR-002: Parameter-Based Configuration

**Status**: Accepted

**Context**: Need flexible configuration without complex setup files.

**Decision**: Use query parameters and environment variables for configuration.

**Consequences**:
- ✅ Zero-configuration startup
- ✅ Easy to use in tests and scripts
- ✅ Self-documenting through URL structure
- ❌ Limited nested configuration support

### ADR-003: Single Binary Distribution

**Status**: Accepted

**Context**: Need easy deployment across different environments.

**Decision**: Compile to single, self-contained binary.

**Consequences**:
- ✅ Simple deployment and distribution
- ✅ No runtime dependencies
- ✅ Fast startup times
- ❌ Larger binary size

## Quality Requirements

### Performance

| Requirement | Target | Measurement |
|-------------|--------|-------------|
| **Response Time** | < 10ms (without delay) | p95 latency |
| **Throughput** | > 1000 req/s | Concurrent connections |
| **Memory Usage** | < 50MB | Steady state |
| **CPU Usage** | < 5% | Idle state |

### Reliability

| Requirement | Target | Strategy |
|-------------|--------|----------|
| **Uptime** | 99.9% | Graceful error handling |
| **Error Rate** | < 0.1% | Comprehensive testing |
| **Recovery Time** | < 30s | Health checks |

### Security

| Aspect | Implementation |
|--------|----------------|
| **Input Validation** | Parameter sanitization |
| **Resource Limits** | Connection limits, timeouts |
| **Information Disclosure** | Minimal error responses |
| **DoS Protection** | Rate limiting considerations |

## Risks and Technical Debt

### Known Risks

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| **Memory Leaks** | Low | High | Connection cleanup, testing |
| **DoS Attacks** | Medium | Medium | Rate limiting, monitoring |
| **Protocol Upgrades** | Low | Low | Versioned API, backward compatibility |

### Technical Debt

| Item | Priority | Effort | Plan |
|------|----------|--------|------|
| **Metrics Endpoint** | Medium | Small | Add Prometheus metrics |
| **Configuration File** | Low | Medium | YAML/JSON config support |
| **Rate Limiting** | Medium | Medium | Token bucket implementation |

## Glossary

| Term | Definition |
|------|------------|
| **Dummy Responder** | The main service providing configurable mock responses |
| **SSE** | Server-Sent Events - HTTP-based event streaming |
| **Failure Rate** | Percentage of requests that should return error responses |
| **WebSocket** | Full-duplex communication protocol over HTTP |
| **Mock Service** | A service that simulates real service behavior for testing |
