#!/bin/bash

# 🤖 Dummy Responder - Usage Examples
# Run these after starting the service with one of these commands:
#   go run main.go                    # Default port 8080
#   go run main.go -port 9090         # Custom port via CLI flag
#   PORT=3000 go run main.go          # Custom port via environment variable
#
# If using a different port, update the URLs below accordingly.

echo "🚀 Starting Dummy Responder Examples..."
echo "Make sure the service is running on localhost:8080"
echo "💡 Tip: If using a different port, update the URLs in this script"
echo ""

# Basic tests
echo "1️⃣ Basic health check:"
curl -s "http://localhost:8080/health" | jq .
echo ""

echo "2️⃣ Simple OK response:"
curl -s "http://localhost:8080/" | jq .
echo ""

echo "3️⃣ Custom response code:"
curl -s "http://localhost:8080/?responseCode=404" | jq .
echo ""

echo "4️⃣ Random response code:"
curl -s "http://localhost:8080/?responseCode=random" | jq .
echo ""

# Advanced scenarios
echo "5️⃣ Simulate slow API (2 second delay):"
time curl -s "http://localhost:8080/?responseTime=2s&message=Slow%20API" | jq .
echo ""

echo "6️⃣ Simulate unreliable service (50% failure rate):"
for i in {1..5}; do
  echo "  Request $i:"
  curl -s "http://localhost:8080/?failureRate=0.5&message=Unreliable" | jq '.config.responseCode'
done
echo ""

echo "7️⃣ Random network conditions:"
curl -s "http://localhost:8080/?responseCode=random&responseTime=random&failureRate=0.2" | jq .
echo ""

# Different content types
echo "8️⃣ Plain text response:"
curl -s "http://localhost:8080/?contentType=text/plain&message=Hello%20World"
echo ""
echo ""

echo "9️⃣ HTML response:"
curl -s "http://localhost:8080/?contentType=text/html&message=HTML%20Response"
echo ""
echo ""

# Real-world testing scenarios
echo "🔟 Testing timeout handling (should timeout after 1s):"
timeout 1 curl "http://localhost:8080/?responseTime=5s" || echo "Request timed out as expected"
echo ""

echo "✅ Examples completed!"
echo ""
echo "💡 Try your own combinations:"
echo "   curl 'http://localhost:8080/?responseCode=500&failureRate=0.3&responseTime=1s&message=Custom'"
