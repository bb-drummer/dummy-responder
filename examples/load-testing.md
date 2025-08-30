# Dummy Responder - Load Testing Example
# Use with tools like k6, hey, or ab

# Example 1: Basic load test with k6
# Save as load-test.js and run with: k6 run load-test.js
```js
import http from 'k6/http';
import { check } from 'k6';

export let options = {
  stages: [
    { duration: '30s', target: 10 },  // Ramp up
    { duration: '1m', target: 50 },   // Stay at 50 users
    { duration: '30s', target: 0 },   // Ramp down
  ],
};

export default function() {
  // Test different scenarios
  let scenarios = [
    '/?responseCode=200&responseTime=100ms',
    '/?responseCode=random&failureRate=0.1',
    '/?responseTime=random&message=LoadTest',
  ];
  
  let url = 'http://localhost:8080' + scenarios[Math.floor(Math.random() * scenarios.length)];
  
  let response = http.get(url);
  
  check(response, {
    'status is not 0': (r) => r.status !== 0,
    'response time < 2000ms': (r) => r.timings.duration < 2000,
  });
}
```

# Example 2: Using hey (HTTP load testing tool)
# Install: go install github.com/rakyll/hey@latest

# Test 1000 requests with 50 concurrent workers
```bash
hey -n 1000 -c 50 "http://localhost:8080/?responseCode=200"
```

# Test with random delays
```bash
hey -n 500 -c 25 "http://localhost:8080/?responseTime=random&responseCode=random"

# Test failure scenarios
```bash
hey -n 200 -c 10 "http://localhost:8080/?failureRate=0.3"
```

# Example 3: Using Apache Bench (ab)
# Test 1000 requests with 10 concurrent
```bash
ab -n 1000 -c 10 "http://localhost:8080/?message=AB%20Test"
```

# Example 4: Simple bash loop for testing
```bash
for i in {1..100}; do
  curl -s "http://localhost:8080/?responseCode=random&id=$i" > /dev/null
  echo "Request $i completed"
done
```
