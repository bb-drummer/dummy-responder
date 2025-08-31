# CI/CD Pipeline Testing Examples

## GitHub Actions Example

```yaml
# .github/workflows/test-integration.yml
name: Integration Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Go
      uses: actions/setup-go@v3
      with:
        go-version: 1.21
    
    # Start dummy responder for testing
    - name: Start dummy responder
      run: |
        cd dummy-responder
        go run main.go &
        echo $! > responder.pid
        
        # Wait for service to start
        sleep 2
        
        # Verify it's running
        curl -f http://localhost:8080/health
    
    # Run your actual tests
    - name: Run integration tests
      run: |
        # Test success scenarios
        curl -f "http://localhost:8080/?responseCode=200&message=CI%20Test"
        
        # Test error handling
        response=$(curl -s -o /dev/null -w "%{http_code}" "http://localhost:8080/?responseCode=404")
        if [ "$response" != "404" ]; then
          echo "Expected 404, got $response"
          exit 1
        fi
        
        # Test timeout behavior (your app should handle this)
        timeout 1s curl "http://localhost:8080/?responseTime=5s" || echo "Timeout handled correctly"
    
    - name: Cleanup
      run: |
        if [ -f dummy-responder/responder.pid ]; then
          kill $(cat dummy-responder/responder.pid) || true
        fi
```

## GitLab CI Example

```yaml
# .gitlab-ci.yml
stages:
  - test

integration_test:
  stage: test
  image: golang:1.21
  services:
    - name: dummy-responder:latest
      alias: responder
  
  before_script:
    # Build and start dummy responder
    - cd dummy-responder
    - go build -o responder main.go
    - ./responder &
    - sleep 2
  
  script:
    # Test external API integration
    - curl -f "http://localhost:8080/health"
    - curl -f "http://localhost:8080/?responseCode=200"
    
    # Test your application against dummy responder
    - ./run-your-integration-tests.sh
```

## Docker Compose for CI

```yaml
# docker-compose.test.yml
version: '3.8'

services:
  dummy-responder:
    build: ./dummy-responder
    ports:
      - "8080:8080"
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/health"]
      interval: 10s
      timeout: 5s
      retries: 3
  
  test-runner:
    image: curlimages/curl:latest
    depends_on:
      dummy-responder:
        condition: service_healthy
    command: |
      sh -c "
        echo 'Testing dummy responder...'
        curl -f http://dummy-responder:8080/health
        curl -f 'http://dummy-responder:8080/?responseCode=200&message=Docker%20Test'
        echo 'Tests completed!'
      "
```

## Kubernetes Testing

```yaml
# k8s-test-job.yaml
apiVersion: batch/v1
kind: Job
metadata:
  name: integration-test
spec:
  template:
    spec:
      containers:
      - name: test-runner
        image: curlimages/curl:latest
        command:
        - sh
        - -c
        - |
          echo "Testing dummy responder service..."
          curl -f http://dummy-responder/health
          curl -f "http://dummy-responder/?responseCode=200&message=K8s%20Test"
          echo "Integration tests passed!"
      restartPolicy: Never
  backoffLimit: 3
```

## Testing Different Scenarios

### Test HTTP Client Resilience
```bash
#!/bin/bash
# test-resilience.sh

echo "Testing application resilience..."

# Test 1: Service unavailable
echo "1. Testing service unavailable (should fail gracefully)"
curl -f "http://localhost:8080/?responseCode=503" || echo "✅ 503 handled"

# Test 2: Timeout scenarios
echo "2. Testing timeout handling"
timeout 2s curl "http://localhost:8080/?responseTime=5s" || echo "✅ Timeout handled"

# Test 3: Random failures
echo "3. Testing random failures (30% failure rate)"
for i in {1..10}; do
  status=$(curl -s -o /dev/null -w "%{http_code}" "http://localhost:8080/?failureRate=0.3")
  echo "  Request $i: HTTP $status"
done

# Test 4: Slow responses
echo "4. Testing slow responses"
time curl -s "http://localhost:8080/?responseTime=2s&message=Slow" > /dev/null

echo "Resilience tests completed!"
```

### Test Load Handling
```bash
#!/bin/bash
# test-load.sh

echo "Testing application under load..."

# Start multiple background requests
for i in {1..50}; do
  curl -s "http://localhost:8080/?responseTime=random&id=$i" > /dev/null &
done

# Wait for all to complete
wait

echo "Load test completed!"
```

## Usage in Test Suites

### Go Testing
```go
// integration_test.go
package main

import (
    "net/http"
    "testing"
    "time"
)

func TestExternalAPIIntegration(t *testing.T) {
    // Use dummy responder to test your HTTP client
    client := &http.Client{Timeout: 5 * time.Second}
    
    tests := []struct {
        name           string
        url            string
        expectedStatus int
    }{
        {"success", "http://localhost:8080/?responseCode=200", 200},
        {"not found", "http://localhost:8080/?responseCode=404", 404},
        {"server error", "http://localhost:8080/?responseCode=500", 500},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            resp, err := client.Get(tt.url)
            if err != nil {
                t.Fatalf("Request failed: %v", err)
            }
            defer resp.Body.Close()
            
            if resp.StatusCode != tt.expectedStatus {
                t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
            }
        })
    }
}
```

### Node.js Testing
```javascript
// integration.test.js
const axios = require('axios');

describe('External API Integration', () => {
  const baseURL = 'http://localhost:8080';
  
  test('should handle successful responses', async () => {
    const response = await axios.get(`${baseURL}/?responseCode=200`);
    expect(response.status).toBe(200);
  });
  
  test('should handle errors gracefully', async () => {
    try {
      await axios.get(`${baseURL}/?responseCode=500`);
    } catch (error) {
      expect(error.response.status).toBe(500);
    }
  });
  
  test('should handle timeouts', async () => {
    const client = axios.create({ timeout: 1000 });
    
    try {
      await client.get(`${baseURL}/?responseTime=2s`);
    } catch (error) {
      expect(error.code).toBe('ECONNABORTED');
    }
  });
});
```

The dummy responder makes it easy to test various scenarios without depending on external services! 🎯
