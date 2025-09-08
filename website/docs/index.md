---
layout: home

hero:
  name: "[dummy-responder]"
  text: "Configurable Mock Service"
  tagline: "Perfect for testing, load testing, and development workflows with HTTP, WebSocket & SSE support"
  image:
    src: /bg.png
    alt: [dummy-responder]
  actions:
    - theme: brand
      text: Get Started
      link: /user-guide
    - theme: brand
      text: Live API
      link: https://api.responder.bjoernbartels.tech/
    - theme: alt
      text: API Docs
      link: https://api.responder.bjoernbartels.tech/swagger/
    - theme: alt
      text: Developer
      link: /developer-guide
    - theme: alt
      text: '@GitLab'
      link: https://gitlab.bjoernbartels.earth/devops/dummy-responder

features:
  - icon: 🚀
    title: Multi-Protocol Support
    details: HTTP REST, WebSocket real-time messaging, and Server-Sent Events (SSE) for comprehensive testing scenarios.
  - icon: ⚙️
    title: Configurable Responses
    details: Customize response codes, delays, content, and failure rates through query parameters or JSON configuration.
  - icon: 📊
    title: Auto-Generated Documentation
    details: Interactive OpenAPI/Swagger documentation with live testing capabilities built right in.
  - icon: 🐳
    title: Container Ready
    details: Docker, Docker Compose, and Kubernetes manifests included for easy deployment in any environment.
  - icon: 🧪
    title: Load Testing Friendly
    details: Built-in examples and scripts for k6, curl, and CI/CD integration to stress-test your applications.
  - icon: 🏗️
    title: Modular Architecture
    details: Clean package structure with separated concerns for easy maintenance, testing, and extension.
  - icon: 📝
    title: Lightweight & Simple
    details: Minimal console output focused on essential information. Clean, simple design without extensive logging overhead.

footer:
  message: Released under the MIT License
  copyright: Copyright © 2024 [dummy-responder] Project
---

## Quick Start

Get up and running in seconds:

::: code-group

```bash [Go Binary]
# Build and run directly
make build
./dummy-responder

# Or use go run
go run ./cmd/dummy-responder
```

```bash [Docker]
# Using Docker
docker build -t dummy-responder .
docker run -p 8080:8080 dummy-responder

# Using Docker Compose
docker-compose up
```

```bash [Kubernetes]
# Deploy to Kubernetes
kubectl apply -f k8s-example.yaml
```

:::

## Example Usage

::: code-group

```bash [Basic HTTP]
# Simple request
curl http://localhost:8080/

# With custom status code and delay
curl "http://localhost:8080/?status=201&delay=2s"

# JSON response with failure simulation
curl "http://localhost:8080/?content-type=json&failure-rate=20"
```

```javascript [WebSocket]
const ws = new WebSocket('ws://localhost:8080/ws');
ws.onopen = () => ws.send('Hello Server!');
ws.onmessage = (event) => console.log('Received:', event.data);
```

```javascript [Server-Sent Events]
const eventSource = new EventSource('http://localhost:8080/events');
eventSource.onmessage = (event) => {
  console.log('SSE Event:', event.data);
};
```

:::

## What Makes It Special?

**🎯 Purpose-Built for Testing**  
Unlike generic mock services, [dummy-responder] is specifically designed for testing scenarios. It provides the exact features you need to simulate various network conditions, response patterns, and failure modes.

**🔧 Zero Configuration Required**  
Works out of the box with sensible defaults, but highly configurable when you need specific behaviors. No complex setup files or external dependencies.

**📈 Production-Ready Architecture**  
Built with Go for performance and reliability using a modular package structure. Includes proper error handling, graceful shutdowns, and essential operational visibility.

**🌐 Modern Web Standards**  
Supports the latest web technologies including WebSockets for real-time communication and Server-Sent Events for live data streaming.

---

*Ready to start testing? Check out our [User Guide](/user-guide) or dive into the [Developer Documentation](/developer-guide).*
- [License](./LICENSE.md)