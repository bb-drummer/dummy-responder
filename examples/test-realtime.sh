#!/bin/bash

# 🌐 WebSocket & SSE Testing Script
# Run these after starting the service with: go run main.go

echo "🚀 Starting WebSocket & SSE Tests..."
echo "Make sure the service is running on localhost:8080"
echo ""

# Check if service is running
echo "1️⃣ Health check:"
if curl -f -s "http://localhost:8080/health" > /dev/null 2>&1; then
    echo "✅ Service is running"
else
    echo "❌ Service is not running. Start with: go run main.go"
    exit 1
fi
echo ""

# Test SSE endpoint
echo "2️⃣ Testing SSE endpoint (will run for 10 seconds):"
echo "📡 Starting SSE stream with 2s interval..."
timeout 10s curl -N "http://localhost:8080/sse?sseInterval=2s&message=Test%20SSE" || echo "⏰ SSE test completed"
echo ""
echo ""

# Test basic WebSocket (if wscat is available)
echo "3️⃣ Testing WebSocket availability:"
if command -v wscat &> /dev/null; then
    echo "📡 Testing WebSocket connection (will run for 5 seconds)..."
    timeout 5s wscat -c "ws://localhost:8080/ws?wsInterval=1s&message=Test%20WebSocket" || echo "⏰ WebSocket test completed"
else
    echo "📝 wscat not available. Install with: npm install -g wscat"
    echo "   Or test manually with: wscat -c 'ws://localhost:8080/ws?wsInterval=2s&message=Hello'"
fi
echo ""

# Test built-in test page
echo "4️⃣ Built-in test page:"
echo "🧪 Interactive test page available at: http://localhost:8080/test"
echo "   Open this URL in your browser to test WebSocket and SSE interactively"
echo ""

# Show example URLs
echo "5️⃣ Example URLs for testing:"
echo ""
echo "HTTP Examples:"
echo "  curl 'http://localhost:8080/?responseCode=200&message=Hello'"
echo "  curl 'http://localhost:8080/?responseCode=random&failureRate=0.3'"
echo "  curl 'http://localhost:8080/?responseTime=2s&contentType=text/plain'"
echo ""
echo "WebSocket Examples (with wscat):"
echo "  wscat -c 'ws://localhost:8080/ws?message=Hello&wsInterval=3s'"
echo "  wscat -c 'ws://localhost:8080/ws?message=Fast%20Updates&wsInterval=500ms'"
echo ""
echo "SSE Examples:"
echo "  curl -N 'http://localhost:8080/sse?message=Event&sseInterval=1s'"
echo "  curl -N 'http://localhost:8080/events?message=Slow%20Events&sseInterval=5s'"
echo ""

echo "✅ WebSocket & SSE tests completed!"
echo ""
echo "💡 Pro tips:"
echo "   - Use the /test page for interactive testing"
echo "   - Install wscat for command-line WebSocket testing: npm install -g wscat"
echo "   - Use curl -N for SSE to see streaming output"
echo "   - Try different intervals (100ms, 1s, 5s, etc.)"
