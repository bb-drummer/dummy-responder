package sse

import (
	"net/http/httptest"
	"strings"
	"testing"

	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/types"
)

func TestParseConfig(t *testing.T) {
	req := httptest.NewRequest("GET", "/sse?message=test&sseInterval=1s", nil)
	config := parseConfig(req)

	if config.Message != "test" {
		t.Errorf("expected message 'test', got %s", config.Message)
	}

	if config.SSEInterval != "1s" {
		t.Errorf("expected SSE interval '1s', got %s", config.SSEInterval)
	}

	if config.ResponseCode != types.DefaultResponseCode {
		t.Errorf("expected default response code, got %d", config.ResponseCode)
	}
}

func TestParseSSEInterval(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"valid duration", "2s", "2s"},
		{"empty string", "", types.DefaultSSEInterval.String()},
		{"invalid duration", "invalid", types.DefaultSSEInterval.String()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseSSEInterval(tt.input)
			if result.String() != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result.String())
			}
		})
	}
}

func TestSetupSSEHeaders(t *testing.T) {
	w := httptest.NewRecorder()

	result := setupSSEHeaders(w)

	if !result {
		t.Error("setupSSEHeaders should return true")
	}

	// Check required SSE headers
	if w.Header().Get(types.HeaderContentType) != types.ContentTypeSSE {
		t.Errorf("expected content type %s, got %s", types.ContentTypeSSE, w.Header().Get(types.HeaderContentType))
	}

	if w.Header().Get(types.HeaderCacheControl) != "no-cache" {
		t.Error("expected no-cache header")
	}

	if w.Header().Get("Connection") != "keep-alive" {
		t.Error("expected keep-alive connection header")
	}

	// Check CORS headers
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("expected CORS headers to be set")
	}
}

func TestCreateSSEEventData(t *testing.T) {
	config := types.Config{
		Message: "test message",
	}

	eventData := createSSEEventData(config, 5)

	if eventData["message"] != "test message" {
		t.Errorf("expected message 'test message', got %v", eventData["message"])
	}

	if eventData["counter"] != 5 {
		t.Errorf("expected counter 5, got %v", eventData["counter"])
	}

	if eventData["service"] != types.ServiceName {
		t.Errorf("expected service %s, got %v", types.ServiceName, eventData["service"])
	}

	if eventData["type"] != "sse" {
		t.Errorf("expected type 'sse', got %v", eventData["type"])
	}

	// Check timestamp is present
	if eventData["timestamp"] == "" {
		t.Error("expected timestamp to be present")
	}
}

func TestHandleSSEHeaders(t *testing.T) {
	w := httptest.NewRecorder()

	// Test setupSSEHeaders directly
	success := setupSSEHeaders(w)
	if !success {
		t.Error("setupSSEHeaders should return true")
	}

	// Check headers were set correctly
	if w.Header().Get(types.HeaderContentType) != types.ContentTypeSSE {
		t.Errorf("expected SSE content type, got %s", w.Header().Get(types.HeaderContentType))
	}

	if w.Header().Get(types.HeaderCacheControl) != "no-cache" {
		t.Error("expected cache control header to be set")
	}

	if w.Header().Get("Connection") != "keep-alive" {
		t.Error("expected connection header to be set")
	}
}

func TestHandleSSEWithParameters(t *testing.T) {
	req := httptest.NewRequest("GET", "/sse?message=hello&sseInterval=100ms", nil)

	// Test parameter parsing without starting the actual handler
	config := parseConfig(req)

	if config.Message != "hello" {
		t.Errorf("expected message 'hello', got %s", config.Message)
	}

	if config.SSEInterval != "100ms" {
		t.Errorf("expected SSE interval '100ms', got %s", config.SSEInterval)
	}
}

func TestSendSSEEvent(t *testing.T) {
	w := httptest.NewRecorder()

	eventData := map[string]interface{}{
		"message": "test",
		"counter": 1,
		"service": types.ServiceName,
	}

	// Create a simple flusher implementation for testing
	type testFlusher struct {
		*httptest.ResponseRecorder
	}

	tf := testFlusher{w}
	sendSSEEvent(w, tf, eventData, 1)

	body := w.Body.String()

	// Check SSE format
	if !strings.Contains(body, "id: 1") {
		t.Error("expected SSE event to contain id")
	}

	if !strings.Contains(body, "event: message") {
		t.Error("expected SSE event to contain event type")
	}

	if !strings.Contains(body, "data: ") {
		t.Error("expected SSE event to contain data")
	}

	if !strings.Contains(body, "test") {
		t.Error("expected SSE event to contain message data")
	}
}

// testFlusher implements http.Flusher for testing
type testFlusher struct {
	*httptest.ResponseRecorder
}

func (tf testFlusher) Flush() {
	// Test implementation - does nothing
}
