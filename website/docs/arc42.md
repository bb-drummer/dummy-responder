# [dummy-responder] Service Architecture

**Version**: 1.0  
**Status**: Active Development  
**Last Updated**: August 2025  

## Introduction and Goals

The **[dummy-responder] Service** is a lightweight, configurable mock service designed for comprehensive testing and development workflows. It provides simulation capabilities across multiple protocols (HTTP, WebSocket, SSE) with advanced configuration options for realistic testing scenarios.

### Requirements Overview

The [dummy-responder] must deliver flexible testing capabilities that enable:

- **HTTP Response Simulation**: Configurable status codes, delays, failure rates, and content types
- **Real-time Protocol Testing**: WebSocket and Server-Sent Events for real-time communication testing
- **Configuration Flexibility**: Multiple configuration methods (CLI, environment, YAML, defaults)
- **Development Support**: Interactive testing pages, comprehensive API documentation
- **Production Readiness**: Container deployment, health checks, graceful shutdown
- **Configuration Introspection**: Runtime configuration visibility and debugging support

### Quality Goals

| Priority | Quality Goal | Scenario |
|----------|-------------|----------|
| 1 | **Simplicity** | Zero-configuration startup with sensible defaults for immediate use |
| 2 | **Flexibility** | Multi-layered configuration system supporting all common deployment patterns |
| 3 | **Performance** | Handle concurrent requests with minimal resource overhead |
| 4 | **Reliability** | Graceful error handling, proper resource cleanup, and stable operation |
| 5 | **Configuration Introspection** | Runtime configuration visibility, debugging support, and system transparency |

### Stakeholders

| Role | Expectations |
|------|-------------|
| **Development Teams** | Easy integration, realistic testing scenarios, comprehensive documentation |
| **QA Engineers** | Reliable failure simulation, edge case testing, repeatable test conditions |
| **DevOps Engineers** | Container-ready deployment, Kubernetes integration, operational monitoring |
| **Product Teams** | Stable testing environments, consistent behavior across development stages |

### [dummy-responder] Domain Scope

```mermaid
mindmap
  root(([dummy-responder]))
    HTTP Simulation
      Status Codes
      Response Delays
      Failure Rates
      Content Types
      Custom Messages
    Real-time Protocols
      WebSocket Messaging
      Server-Sent Events
      Connection Management
      Auto-reconnection
    Configuration System
      CLI Parameters
      Environment Variables
      YAML Configuration
      Runtime Introspection
    Testing Support
      Interactive Test Pages
      API Documentation
      Load Testing
      Scenario Automation
    Deployment
      Docker Containers
      Kubernetes Manifests
      Health Checks
      Graceful Shutdown
```

## Architecture Constraints

- **Technology Stack**: Go for high-performance concurrent request handling
- **HTTP Framework**: Standard `net/http` library for minimal dependencies
- **Real-time Protocols**: `golang.org/x/net/websocket` for WebSocket support
- **Configuration**: YAML-based configuration with multi-layer priority system
- **Documentation**: Auto-generated OpenAPI/Swagger specifications
- **Deployment**: Container-first design with Kubernetes deployment manifests
- **Dependencies**: Minimal external dependencies for security and maintainability

## Context and Scope

### Business Context

```mermaid
flowchart TB
    subgraph Users["👥 User Types"]
        Developers[👨‍💻 Development Teams]
        QAEngineers[🔬 QA Engineers]
        DevOpsTeams[⚙️ DevOps Teams]
        AutoTools[🤖 Automation Tools]
    end
    
    subgraph DummyResponder["🎯 [dummy-responder]"]
        HTTPHandlers[🌐 HTTP Handlers]
        WSHandlers[⚡ WebSocket Handlers]
        SSEHandlers[📡 SSE Handlers]
        ConfigSystem[⚙️ Configuration System]
        TestPages[🧪 Interactive Testing]
    end
    
    subgraph TestingTools["🔧 Testing Infrastructure"]
        LoadTestTools[📊 Load Testing Tools]
        APIClients[🔌 API Testing Clients]
        CIPipelines[🚀 CI/CD Pipelines]
        MonitoringTools[📈 Monitoring Systems]
    end
    
    subgraph Documentation["📚 Documentation"]
        SwaggerUI[📖 Swagger/OpenAPI]
        ConfigDocs[📋 Configuration Reference]
        UserGuides[📝 User Guides]
        Examples[💡 Code Examples]
    end
    
    Developers --> HTTPHandlers
    Developers --> TestPages
    QAEngineers --> WSHandlers
    QAEngineers --> SSEHandlers
    DevOpsTeams --> ConfigSystem
    AutoTools --> HTTPHandlers
    
    DummyResponder --> LoadTestTools
    DummyResponder --> APIClients
    DummyResponder --> CIPipelines
    DummyResponder --> MonitoringTools
    
    DummyResponder --> SwaggerUI
    DummyResponder --> ConfigDocs
    DummyResponder --> UserGuides
    DummyResponder --> Examples
```

**Business Context Description:**

The [dummy-responder] Service operates as a essential testing infrastructure component within development and QA workflows. It serves multiple user types with distinct testing requirements:

- **Development Teams** leverage HTTP handlers for API mocking during development, interactive testing pages for manual verification, and comprehensive documentation for integration guidance
- **QA Engineers** utilize WebSocket and SSE handlers for real-time communication testing, failure simulation capabilities for edge case validation, and repeatable test scenarios for regression testing
- **DevOps Teams** rely on the configuration system for deployment flexibility, container integration for orchestration, and operational monitoring for production-like testing environments
- **Automation Tools** integrate with HTTP endpoints for automated testing pipelines, configuration APIs for dynamic test setup, and health checks for service validation

The service integrates with testing infrastructure including Load Testing Tools for performance validation, API Testing Clients for functional testing, CI/CD Pipelines for continuous integration, and Monitoring Systems for operational insights. Documentation components provide comprehensive support through Swagger/OpenAPI interactive documentation, Configuration Reference for setup guidance, User Guides for implementation patterns, and Code Examples for rapid adoption.

### Technical Context

```mermaid
flowchart TB
    subgraph "🌐 External Clients"
        TestClients[🔧 Testing Clients<br/>Postman, curl, automated tools]
        WebBrowsers[🖥️ Web Browsers<br/>Interactive testing and documentation]
        LoadTestTools[📊 Load Testing Tools<br/>k6, Apache Bench, JMeter]
    end
    
    subgraph "🎯 [dummy-responder] Service"
        HTTPServer[🌐 HTTP Server<br/>Go net/http with custom handlers]
        WSServer[⚡ WebSocket Server<br/>golang.org/x/net/websocket]
        SSEServer[📡 SSE Server<br/>HTTP streaming with event handling]
        ConfigMgmt[⚙️ Configuration Management<br/>Multi-layer config system]
    end
    
    subgraph "📊 Configuration Sources"
        CLIFlags[🚩 CLI Flags<br/>Command-line parameters]
        EnvVars[🌍 Environment Variables<br/>Runtime configuration]
        YAMLConfig[📄 YAML Configuration<br/>File-based settings]
        Defaults[⚙️ Built-in Defaults<br/>Fallback values]
    end
    
    subgraph "📚 Documentation & Testing"
        SwaggerUI[📖 Swagger UI<br/>Interactive API documentation]
        TestPages[🧪 Test Pages<br/>WebSocket and SSE testing interfaces]
        HealthCheck[💚 Health Endpoints<br/>Service status and monitoring]
        ConfigAPI[⚙️ Config Endpoint<br/>Runtime configuration introspection]
    end
    
    %% Client connections
    TestClients -->|HTTP/HTTPS requests<br/>REST API calls| HTTPServer
    WebBrowsers -->|WebSocket connections<br/>Real-time communication| WSServer
    LoadTestTools -->|Server-Sent Events<br/>Streaming connections| SSEServer
    WebBrowsers -->|Interactive testing<br/>Documentation access| SwaggerUI
    
    %% Configuration flow
    CLIFlags -->|Highest priority<br/>Override all others| ConfigMgmt
    EnvVars -->|Second priority<br/>Runtime overrides| ConfigMgmt
    YAMLConfig -->|Third priority<br/>File-based config| ConfigMgmt
    Defaults -->|Lowest priority<br/>Fallback values| ConfigMgmt
    
    %% Internal service flow
    ConfigMgmt --> HTTPServer
    ConfigMgmt --> WSServer
    ConfigMgmt --> SSEServer
    HTTPServer --> TestPages
    HTTPServer --> HealthCheck
    HTTPServer --> ConfigAPI
    
    style HTTPServer fill:#e3f2fd
    style TestClients fill:#fce4ec
    style ConfigMgmt fill:#e8f5e8
    style SwaggerUI fill:#f3e5f5
```

**Technical Context Description:**

The [dummy-responder] Service operates as a multi-protocol Go service providing comprehensive testing capabilities through distinct protocol handlers. It runs as a containerized microservice with flexible deployment options for local development, CI/CD pipelines, and Kubernetes environments.

External clients interact through multiple protocols: Testing Clients (Postman, curl, automated tools) communicate via HTTP/HTTPS for REST API simulation and testing, Web Browsers connect through WebSocket protocols for real-time communication testing and access interactive documentation interfaces, and Load Testing Tools utilize Server-Sent Events for streaming connection validation and performance testing.

The service implements a sophisticated multi-layer configuration system with clear priority ordering: CLI Flags provide highest priority for deployment-specific overrides, Environment Variables offer second priority for container and orchestration integration, YAML Configuration files enable third priority for complex, persistent settings, and Built-in Defaults ensure lowest priority fallback values for all scenarios.

Internal architecture centers on protocol-specific servers: HTTP Server handles REST endpoints with custom response simulation, WebSocket Server manages real-time bidirectional communication, and SSE Server provides unidirectional event streaming. The Configuration Management system coordinates all settings and provides runtime introspection through dedicated endpoints.

Documentation and testing integration occurs through Swagger UI for interactive API exploration, Test Pages for WebSocket and SSE validation, Health Endpoints for service monitoring, and Config Endpoint for runtime configuration visibility and debugging support.

## Solution Strategy

### Architecture Patterns

**Multi-Protocol Service Pattern**
- Single service handling HTTP, WebSocket, and SSE protocols
- Protocol-specific handlers with shared configuration system
- Consistent behavior and configuration across all protocols

**Layered Configuration Pattern**
- CLI flags override environment variables
- Environment variables override configuration files  
- Configuration files override built-in defaults
- Runtime introspection for debugging and automation

**Self-Documenting Service Pattern**
- Auto-generated API documentation with Swagger/OpenAPI
- Interactive testing interfaces for manual validation
- Comprehensive configuration reference and examples

## Building Block View

### Level 1: System Overview

```mermaid
flowchart TB
    subgraph "🎯 [dummy-responder] Service"
        subgraph "cmd/dummy-responder"
            MainApp[📋 main.go<br/>Application bootstrap and routing]
        end
        
        subgraph "internal/config"
            ConfigSystem[⚙️ Configuration System<br/>Multi-layer config management]
        end
        
        subgraph "internal/handlers"
            HTTPHandlers[🌐 HTTP Handlers<br/>REST API and response simulation]
            TestPage[🧪 Test Page Handler<br/>Interactive testing interface]
        end
        
        subgraph "internal/websocket"
            WSHandlers[⚡ WebSocket Handlers<br/>Real-time bidirectional communication]
        end
        
        subgraph "internal/sse"
            SSEHandlers[📡 SSE Handlers<br/>Server-sent event streaming]
        end
        
        subgraph "internal/types"
            Types[� Type Definitions<br/>Constants and data structures]
        end
        
        subgraph "internal/utils"
            Utils[🛠️ Utilities<br/>CORS, delays, IP detection]
        end
    end
    
    MainApp --> ConfigSystem
    MainApp --> HTTPHandlers
    MainApp --> WSHandlers
    MainApp --> SSEHandlers
    
    ConfigSystem --> HTTPHandlers
    ConfigSystem --> WSHandlers
    ConfigSystem --> SSEHandlers
    
    HTTPHandlers --> Utils
    WSHandlers --> Utils
    SSEHandlers --> Utils
    
    HTTPHandlers --> Types
    WSHandlers --> Types
    SSEHandlers --> Types
    
    style MainApp fill:#e1f5fe
    style ConfigSystem fill:#f3e5f5
    style HTTPHandlers fill:#e8f5e8
    style WSHandlers fill:#fff3e0
    style SSEHandlers fill:#fce4ec
    style Types fill:#f1f8e9
    style Utils fill:#fafafa
```

**Level 1 Building Block Description:**

The [dummy-responder] Service follows a modular architecture with clear separation of concerns across specialized packages:

- **cmd/dummy-responder/main.go** serves as the application bootstrap, handling startup sequence, graceful shutdown, route registration, and HTTP server initialization
- **internal/config** manages the multi-layer configuration hierarchy (CLI → Environment → YAML → Defaults) and provides runtime configuration introspection capabilities
- **internal/handlers** implements REST API endpoints with configurable response simulation including status codes, delays, failure rates, and content types, plus the interactive test page
- **internal/websocket** manages real-time bidirectional communication with connection lifecycle management, message streaming, and client management capabilities
- **internal/sse** provides server-sent event streaming for unidirectional real-time data flow with configurable event intervals and client management
- **internal/types** defines shared constants and type definitions used across the application for consistency and maintainability
- **internal/utils** implements utility functions for CORS handling, response delays, random generation, and IP address detection

::: warning Limited Logging Implementation
The current implementation provides minimal console output for essential operations only. Extensive structured logging is not implemented. For production environments requiring detailed observability, consider integrating a comprehensive logging framework.
:::

### Level 2: Component Details

```mermaid
flowchart TB
    subgraph "🌐 HTTP Handler Components"
        HTTPRouter[📍 Request Router<br/>URL pattern matching and routing]
        ParamParser[🔍 Parameter Parser<br/>Query parameter extraction and validation]
        ResponseBuilder[🏗️ Response Builder<br/>Dynamic response construction]
        DelaySimulator[⏱️ Delay Simulator<br/>Configurable response timing]
        FailureSimulator[💥 Failure Simulator<br/>Probabilistic error injection]
    end
    
    subgraph "⚡ WebSocket Handler Components"
        WSRouter[📍 WS Router<br/>WebSocket endpoint routing]
        WSConnMgr[🔗 Connection Manager<br/>Client connection lifecycle]
        WSBroadcast[📢 Broadcast Manager<br/>Multi-client message distribution]
        WSEcho[🔄 Echo Handler<br/>Message reflection and processing]
    end
    
    subgraph "📡 SSE Handler Components"
        SSERouter[📍 SSE Router<br/>Server-sent event endpoint routing]
        SSEConnMgr[🔗 SSE Connection Manager<br/>Client stream management]
        SSEEventGen[📊 Event Generator<br/>Automated event production]
        SSEFormatter[📝 Event Formatter<br/>SSE protocol compliance]
    end
    
    subgraph "⚙️ Configuration Components"
        CLIParser[🚩 CLI Parser<br/>Command-line argument processing]
        EnvReader[🌍 Environment Reader<br/>Environment variable loading]
        YAMLLoader[📄 YAML Loader<br/>Configuration file parsing]
        ConfigMerger[🔄 Config Merger<br/>Priority-based configuration merging]
        ConfigValidator[✅ Config Validator<br/>Configuration validation and defaults]
    end
    
    HTTPRouter --> ParamParser
    ParamParser --> ResponseBuilder
    ResponseBuilder --> DelaySimulator
    DelaySimulator --> FailureSimulator
    
    WSRouter --> WSConnMgr
    WSConnMgr --> WSBroadcast
    WSConnMgr --> WSEcho
    
    SSERouter --> SSEConnMgr
    SSEConnMgr --> SSEEventGen
    SSEEventGen --> SSEFormatter
    
    CLIParser --> ConfigMerger
    EnvReader --> ConfigMerger
    YAMLLoader --> ConfigMerger
    ConfigMerger --> ConfigValidator
```

**Level 2 Component Description:**

Each building block contains specialized components with distinct responsibilities:

**HTTP Handler Components** implement a request processing pipeline: Request Router matches incoming URLs to appropriate handlers, Parameter Parser extracts and validates query parameters with type checking, Response Builder constructs HTTP responses based on configuration and parameters, Delay Simulator introduces configurable latency for realistic testing, and Failure Simulator provides probabilistic error injection for resilience testing.

**WebSocket Handler Components** manage real-time communication: WS Router handles WebSocket upgrade requests and endpoint routing, Connection Manager tracks client connections with proper lifecycle management, Broadcast Manager distributes messages to multiple connected clients, and Echo Handler processes incoming messages with configurable response patterns.

**SSE Handler Components** provide streaming capabilities: SSE Router manages server-sent event endpoint routing, SSE Connection Manager maintains client streaming connections, Event Generator produces automated events with configurable intervals, and Event Formatter ensures SSE protocol compliance with proper headers and formatting.

**Configuration Components** implement the multi-layer configuration system: CLI Parser processes command-line arguments with validation, Environment Reader loads configuration from environment variables, YAML Loader parses configuration files with schema validation, Config Merger combines all sources with proper priority handling, and Config Validator ensures configuration consistency with sensible defaults.

## Runtime View

### Scenario 1: HTTP Request Processing with Configuration

```mermaid
sequenceDiagram
    participant Client as 🔧 Testing Client
    participant Router as 📍 HTTP Router
    participant Parser as 🔍 Parameter Parser
    participant Config as ⚙️ Config System
    participant Builder as 🏗️ Response Builder
    
    Client->>Router: GET /?responseCode=201&delay=500ms&failureRate=0.1
    Router->>Parser: Extract and validate query parameters
    Parser->>Config: Get default values and validation rules
    Config-->>Parser: Return merged configuration
    Parser->>Builder: Pass validated parameters + config
    
    alt Success Path (90% probability)
        Builder->>Builder: Apply configured delay (500ms)
        Builder->>Builder: Build success response (201)
        Builder->>Client: HTTP 201 Created with custom message
    else Failure Path (10% probability)
        Builder->>Builder: Apply configured delay (500ms)
        Builder->>Builder: Build failure response (500)
        Builder->>Client: HTTP 500 Internal Server Error
    end
```

### Scenario 2: WebSocket Real-time Communication

```mermaid
sequenceDiagram
    participant Client as 🖥️ Web Browser
    participant Router as 📍 WS Router
    participant ConnMgr as 🔗 Connection Manager
    participant Echo as 🔄 Echo Handler
    participant Broadcast as 📢 Broadcast Manager
    participant OtherClients as 👥 Other Connected Clients
    
    Client->>Router: WebSocket Upgrade Request /ws?wsInterval=2s
    Router->>ConnMgr: Initialize new WebSocket connection
    ConnMgr->>ConnMgr: Register client connection
    ConnMgr->>Client: WebSocket connection established
    ConnMgr->>Broadcast: Notify new client connected
    Broadcast->>OtherClients: Broadcast: "New client joined"
    
    loop Message Exchange
        Client->>Echo: Send message: "Hello from client"
        Echo->>ConnMgr: Process incoming message
        Echo->>Client: Echo response: "Echo: Hello from client"
        Echo->>Broadcast: Forward to broadcast manager
        Broadcast->>OtherClients: Broadcast: "Client message: Hello from client"
    end
    
    loop Auto-generated Messages (every 2s)
        ConnMgr->>Client: Auto message: {"timestamp": "...", "type": "heartbeat"}
    end
    
    Client->>ConnMgr: Close WebSocket connection
    ConnMgr->>ConnMgr: Unregister client connection
    ConnMgr->>Broadcast: Notify client disconnected
    Broadcast->>OtherClients: Broadcast: "Client disconnected"
```

### Scenario 3: Server-Sent Events Streaming

```mermaid
sequenceDiagram
    participant Client as 📊 Load Testing Tool
    participant Router as 📍 SSE Router
    participant ConnMgr as 🔗 SSE Connection Manager
    participant EventGen as 📊 Event Generator
    participant Formatter as 📝 Event Formatter
    
    Client->>Router: GET /sse?sseInterval=1s&message=CustomEvent
    Router->>ConnMgr: Initialize SSE stream connection
    ConnMgr->>ConnMgr: Register SSE client
    ConnMgr->>Client: Headers: Content-Type: text/event-stream
    ConnMgr->>Client: Headers: Cache-Control: no-cache
    ConnMgr->>Client: Headers: Connection: keep-alive
    
    loop Event Streaming (every 1s)
        EventGen->>Formatter: Generate event data
        Formatter->>Formatter: Format SSE compliant message
        Note over Formatter: data: {"timestamp": "2025-08-30T14:30:00Z",<br/>"message": "CustomEvent", "sequence": 1}
        Formatter->>Client: Send formatted SSE event
    end
    
    loop Keep-alive (every 30s)
        ConnMgr->>Client: Send SSE keep-alive comment
        Note over ConnMgr,Client: : keep-alive ping
    end
    
    Client->>ConnMgr: Close SSE connection
    ConnMgr->>ConnMgr: Unregister SSE client
    ConnMgr->>EventGen: Stop event generation for client
```

### Scenario 4: Configuration Management Lifecycle

```mermaid
sequenceDiagram
    participant Admin as 👨‍💼 DevOps Engineer
    participant CLI as 🚩 CLI Parser
    participant Env as 🌍 Environment Reader
    participant YAML as 📄 YAML Loader
    participant Merger as 🔄 Config Merger
    participant Validator as ✅ Config Validator
    participant Service as 🎯 Service Components
    
    Admin->>CLI: ./dummy-responder -port 9090 -config prod.yml
    CLI->>Merger: CLI config: {port: "9090", configFile: "prod.yml"}
    
    par Environment Loading
        Env->>Merger: ENV config: {MAX_CONNECTIONS: "2000"}
    and YAML Loading
        YAML->>YAML: Read and parse prod.yml
        YAML->>Merger: YAML config: {server: {...}, defaults: {...}}
    and Default Loading
        Validator->>Merger: Built-in defaults: {port: "8080", ...}
    end
    
    Merger->>Merger: Apply priority: CLI > ENV > YAML > Defaults
    Merger->>Validator: Merged configuration
    Validator->>Validator: Validate configuration consistency
    Validator->>Service: Final validated configuration
    
    Service->>Service: Initialize with merged config
    Service->>Admin: Service started on port 9090
    
    Note over Admin,Service: Admin can query /config endpoint<br/>to inspect runtime configuration
    
    Admin->>Service: GET /config
    Service->>Admin: JSON response with current configuration
```

## Deployment View

### Container Infrastructure

```mermaid
flowchart TB
    subgraph "🐳 Container Runtime Environment"
        subgraph "📦 [dummy-responder] Container"
            Binary[🎯 Go Binary<br/>Single executable with all dependencies]
            ConfigFiles[📄 Configuration Files<br/>config.yml, environment-specific configs]
        end
        
        subgraph "🌐 Network Layer"
            Port8080[🔌 Port 8080<br/>HTTP/WebSocket/SSE traffic]
            HealthPort[💚 Health Check Port<br/>Internal monitoring endpoint]
        end
        
        subgraph "💾 Storage Layer"
            TempStorage[📁 Temporary Storage<br/>Runtime data and cache]
            ConfigMount[📂 Config Mount<br/>External configuration volume]
        end
    end
    
    Binary --> Port8080
    Binary --> HealthPort
    ConfigFiles --> Binary
    ConfigMount --> ConfigFiles
    Binary --> TempStorage
    
    style Binary fill:#e3f2fd
    style Port8080 fill:#e8f5e8
    style ConfigFiles fill:#f3e5f5
```

### Kubernetes Deployment Architecture

```mermaid
flowchart TB
    subgraph "☸️ Kubernetes Cluster"
        subgraph "🏠 Namespace: testing"
            subgraph "🚀 Deployment"
                Pod1[📦 Pod 1<br/>dummy-responder:latest]
                Pod2[📦 Pod 2<br/>dummy-responder:latest] 
                Pod3[📦 Pod 3<br/>dummy-responder:latest]
            end
            
            subgraph "⚖️ Service Layer"
                Service[🌐 Service: dummy-responder<br/>ClusterIP load balancing]
                Ingress[🚪 Ingress: dummy-responder<br/>External traffic routing]
            end
            
            subgraph "⚙️ Configuration"
                ConfigMap[📋 ConfigMap<br/>Application configuration]
                Secret[🔐 Secret<br/>Sensitive configuration]
            end
            
            subgraph "📊 Monitoring"
                ServiceMonitor[📈 ServiceMonitor<br/>Prometheus metrics collection]
            end
        end
        
        subgraph "🌍 External Access"
            LoadBalancer[⚖️ Load Balancer<br/>External traffic entry]
            DNS[🌐 DNS Resolution<br/>dummy-responder.test.local]
        end
    end
    
    subgraph "👥 External Clients"
        TestingTools[🔧 Testing Tools<br/>Postman, curl, automation]
        WebBrowsers[🖥️ Web Browsers<br/>Interactive testing]
        CIPipelines[🚀 CI/CD Pipelines<br/>Automated validation]
    end
    
    DNS --> LoadBalancer
    LoadBalancer --> Ingress
    Ingress --> Service
    Service --> Pod1
    Service --> Pod2
    Service --> Pod3
    
    ConfigMap --> Pod1
    ConfigMap --> Pod2
    ConfigMap --> Pod3
    
    Secret --> Pod1
    Secret --> Pod2
    Secret --> Pod3
    
    Pod1 --> ServiceMonitor
    Pod2 --> ServiceMonitor
    Pod3 --> ServiceMonitor
    
    TestingTools --> DNS
    WebBrowsers --> DNS
    CIPipelines --> DNS
```

**Kubernetes Deployment Description:**

The [dummy-responder] deploys as a highly available service across multiple Kubernetes pods with automatic scaling and health monitoring. The deployment follows cloud-native patterns:

**Pod Architecture**: Each pod runs a single dummy-responder container with minimal resource requirements, enabling dense packing and efficient resource utilization across the cluster.

**Service Layer**: A ClusterIP service provides internal load balancing across all healthy pods, while an Ingress controller manages external traffic routing with SSL termination and path-based routing.

**Configuration Management**: ConfigMaps store non-sensitive configuration including default response settings and protocol configurations, while Secrets manage sensitive data like TLS certificates and authentication tokens.

**Monitoring Integration**: ServiceMonitor resources enable Prometheus to automatically discover and scrape metrics from all service instances, providing comprehensive observability.

### Multi-Environment Deployment Strategy

```mermaid
flowchart LR
    subgraph "🏗️ Development Environment"
        DevLocal[💻 Local Development<br/>Direct binary execution]
        DevDocker[🐳 Docker Compose<br/>Container testing]
    end
    
    subgraph "🧪 Testing Environment"
        TestK8s[☸️ Test Cluster<br/>Feature validation]
        IntegrationTests[🔧 Integration Testing<br/>Automated test suites]
    end
    
    subgraph "🚀 Staging Environment"
        StagingK8s[☸️ Staging Cluster<br/>Production simulation]
        LoadTesting[📊 Load Testing<br/>Performance validation]
    end
    
    subgraph "🏭 Production Environment"
        ProdK8s[☸️ Production Cluster<br/>Live service deployment]
        Monitoring[📈 Production Monitoring<br/>Operational observability]
    end
    
    DevLocal -->|Build & Test| DevDocker
    DevDocker -->|Deploy| TestK8s
    TestK8s -->|Validate| IntegrationTests
    IntegrationTests -->|Promote| StagingK8s
    StagingK8s -->|Performance Test| LoadTesting
    LoadTesting -->|Deploy| ProdK8s
    ProdK8s -->|Monitor| Monitoring
    
    style DevLocal fill:#e8f5e8
    style TestK8s fill:#fff3e0
    style StagingK8s fill:#fce4ec
    style ProdK8s fill:#e3f2fd
```

**Multi-Environment Strategy Description:**

The deployment pipeline progresses through four distinct environments with increasing production-readiness:

**Development Environment** supports rapid iteration with local binary execution for immediate feedback and Docker Compose for container behavior validation.

**Testing Environment** runs on a dedicated Kubernetes cluster for feature validation with comprehensive integration test suites covering all protocols and configuration scenarios.

**Staging Environment** provides production simulation with identical infrastructure configuration, enabling load testing and performance validation under realistic conditions.

**Production Environment** delivers the live service with comprehensive monitoring, alerting, and operational dashboards for service reliability and performance tracking.

## Cross-cutting Concepts

### Configuration Management Strategy

```mermaid
flowchart TB
    subgraph "📊 Configuration Sources"
        CLI[🚩 CLI Flags<br/>--port, --config]
        ENV[🌍 Environment Variables<br/>PORT, MAX_CONNECTIONS, etc.]
        YAML[📄 YAML Files<br/>config.yml, prod.yml]
        Defaults[⚙️ Built-in Defaults<br/>Fallback values]
    end
    
    subgraph "🔄 Priority Resolution"
        Merger[Configuration Merger<br/>Priority: CLI > ENV > YAML > Defaults]
    end
    
    subgraph "✅ Validation & Application"
        Validator[Configuration Validator<br/>Type checking, range validation]
        Runtime[Runtime Application<br/>Service configuration]
    end
    
    CLI --> Merger
    ENV --> Merger
    YAML --> Merger
    Defaults --> Merger
    
    Merger --> Validator
    Validator --> Runtime
    
    style CLI fill:#e3f2fd
    style ENV fill:#e8f5e8
    style YAML fill:#f3e5f5
    style Defaults fill:#fff3e0
```

### Observability and Debugging Strategy

::: warning Limited Logging Implementation
The current implementation provides minimal console output for essential operations only. The service focuses on simplicity and lightweight operation. For production environments requiring detailed observability, consider integrating structured logging frameworks.
:::

**Current Output Capabilities:**
- Basic startup and shutdown messages
- Configuration loading status
- Critical error reporting
- Service health indicators

**Debugging Support:**
- `/config` endpoint for runtime configuration introspection  
- Interactive test pages for manual validation
- Configuration file generation for troubleshooting
- Health check endpoints for monitoring

**Future Enhancement Opportunities:**
- Structured JSON logging for request/response details
- Metrics collection for performance monitoring  
- Distributed tracing for complex scenarios
- Log aggregation integration for production deployments

### Error Handling Strategy

```mermaid
flowchart TB
    subgraph "🔧 Error Categories"
        ConfigErrors[⚙️ Configuration Errors<br/>Invalid YAML, missing values]
        NetworkErrors[🌐 Network Errors<br/>Port binding, connection issues]
        ProtocolErrors[📡 Protocol Errors<br/>WebSocket/SSE failures]
        ValidationErrors[✅ Validation Errors<br/>Parameter validation]
    end
    
    subgraph "🛡️ Error Handling"
        GracefulDegradation[Graceful Degradation<br/>Continue with defaults]
        ErrorResponses[Error Responses<br/>Proper HTTP status codes]
        Logging[Error Logging<br/>Structured error information]
        Recovery[Recovery Mechanisms<br/>Retry logic, reconnection]
    end
    
    subgraph "👤 User Experience"
        UserFeedback[User Feedback<br/>Clear error messages]
        Documentation[Error Documentation<br/>Troubleshooting guides]
        Debugging[Debugging Support<br/>Verbose logging, config endpoint]
    end
    
    ConfigErrors --> GracefulDegradation
    NetworkErrors --> ErrorResponses
    ProtocolErrors --> Recovery
    ValidationErrors --> UserFeedback
    
    GracefulDegradation --> Logging
    ErrorResponses --> Logging
    Recovery --> Logging
    UserFeedback --> Documentation
    Logging --> Debugging
```

## Architecture Decisions

### ADR-001: Configuration Priority System

**Status**: Accepted  
**Date**: August 2025  

**Context**: Multiple configuration sources needed (CLI, environment, files) with clear precedence rules.

**Decision**: Implement layered configuration with priority order: CLI flags > Environment variables > YAML files > Built-in defaults.

**Consequences**:
- ✅ Flexible deployment across all environments
- ✅ Clear override behavior for operators
- ✅ Backwards compatible with simple usage
- ⚠️ Requires careful documentation of priority rules

### ADR-002: Multi-Protocol Support in Single Service

**Status**: Accepted  
**Date**: August 2025  

**Context**: Need to test HTTP, WebSocket, and SSE protocols without deploying multiple services.

**Decision**: Implement all protocols in single Go service with shared configuration and state.

**Consequences**:
- ✅ Simplified deployment and management
- ✅ Consistent configuration across protocols
- ✅ Reduced resource overhead
- ⚠️ Increased complexity in single binary

### ADR-003: Swagger/OpenAPI Documentation

**Status**: Accepted  
**Date**: August 2025  

**Context**: Need interactive API documentation for development and testing teams.

**Decision**: Integrate swaggo/swag for automatic OpenAPI specification generation from code annotations.

**Consequences**:
- ✅ Self-documenting API with code changes
- ✅ Interactive testing interface
- ✅ Industry-standard documentation format
- ⚠️ Additional build step and dependencies

## Quality Requirements

### Performance Requirements

| Requirement | Target | Measurement Method |
|-------------|--------|--------------------|
| **Request Latency** | < 10ms baseline (excluding simulated delays) | HTTP request timing |
| **Concurrent Connections** | Support 1000+ concurrent HTTP connections | Load testing with k6 |
| **WebSocket Throughput** | Handle 100+ concurrent WebSocket connections | Connection stress testing |
| **Memory Usage** | < 50MB baseline memory footprint | Resource monitoring |
| **CPU Usage** | < 10% CPU under normal load | Performance profiling |

### Reliability Requirements

| Requirement | Target | Measurement Method |
|-------------|--------|--------------------|
| **Uptime** | 99.9% availability during testing periods | Health check monitoring |
| **Graceful Shutdown** | < 5 seconds for clean shutdown | Termination testing |
| **Error Recovery** | Automatic recovery from transient failures | Failure injection testing |
| **Configuration Validation** | 100% of invalid configs rejected with clear messages | Configuration testing |

### Security Requirements

| Requirement | Implementation | Validation Method |
|-------------|----------------|-------------------|
| **Input Validation** | Sanitize all query parameters and WebSocket messages | Security testing |
| **Resource Limits** | Implement connection limits and rate limiting | Abuse testing |
| **No Sensitive Data** | No storage or logging of sensitive information | Code review |
| **Container Security** | Minimal attack surface, non-root execution | Security scanning |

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
| **[dummy-responder]** | The main service providing configurable mock responses |
| **SSE** | Server-Sent Events - HTTP-based event streaming |
| **Failure Rate** | Percentage of requests that should return error responses |
| **WebSocket** | Full-duplex communication protocol over HTTP |
| **Mock Service** | A service that simulates real service behavior for testing |

---

**Document Information:**
- **Architecture Framework**: arc42 Template
- **Version**: 1.0
- **Authors**: [[bjoernbartels.earth]](https://bjoernbartels.earth)
- **Review Status**: Current
