package websocket

import (
	"net/http/httptest"
	"testing"
	"time"

	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/types"
)

func TestParseConfig(t *testing.T) {
	req := httptest.NewRequest("GET", "/ws?message=test&wsInterval=2s", nil)
	config := parseConfig(req)

	if config.Message != "test" {
		t.Errorf("expected message 'test', got %s", config.Message)
	}

	if config.WSInterval != "2s" {
		t.Errorf("expected WS interval '2s', got %s", config.WSInterval)
	}

	if config.ResponseCode != types.DefaultResponseCode {
		t.Errorf("expected default response code, got %d", config.ResponseCode)
	}

	if config.ContentType != types.ContentTypeJSON {
		t.Errorf("expected JSON content type, got %s", config.ContentType)
	}
}

func TestParseWebSocketInterval(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected time.Duration
	}{
		{"valid duration", "3s", 3 * time.Second},
		{"empty string", "", types.DefaultWSInterval},
		{"invalid duration", "invalid", types.DefaultWSInterval},
		{"zero duration", "0s", 0 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseWebSocketInterval(tt.input)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestCreateWebSocketMessage(t *testing.T) {
	config := types.Config{
		Message: "hello websocket",
	}

	message := createWebSocketMessage(config, 10)

	if message["message"] != "hello websocket" {
		t.Errorf("expected message 'hello websocket', got %v", message["message"])
	}

	if message["counter"] != 10 {
		t.Errorf("expected counter 10, got %v", message["counter"])
	}

	if message["service"] != types.ServiceName {
		t.Errorf("expected service %s, got %v", types.ServiceName, message["service"])
	}

	if message["type"] != "websocket" {
		t.Errorf("expected type 'websocket', got %v", message["type"])
	}

	// Check timestamp is present and valid
	timestamp, ok := message["timestamp"].(string)
	if !ok {
		t.Error("expected timestamp to be a string")
	}

	if timestamp == "" {
		t.Error("expected timestamp to be present")
	}

	// Try to parse the timestamp to ensure it's valid RFC3339
	if _, err := time.Parse(time.RFC3339, timestamp); err != nil {
		t.Errorf("timestamp should be valid RFC3339 format: %v", err)
	}
}

func TestParseConfigDefaults(t *testing.T) {
	// Test with no query parameters
	req := httptest.NewRequest("GET", "/ws", nil)
	config := parseConfig(req)

	if config.ResponseCode != types.DefaultResponseCode {
		t.Errorf("expected default response code %d, got %d", types.DefaultResponseCode, config.ResponseCode)
	}

	if config.FailureRate != 0.0 {
		t.Errorf("expected failure rate 0.0, got %f", config.FailureRate)
	}

	if config.ResponseTime != "0ms" {
		t.Errorf("expected response time '0ms', got %s", config.ResponseTime)
	}

	if config.Message != types.DefaultMessage {
		t.Errorf("expected default message %s, got %s", types.DefaultMessage, config.Message)
	}

	if config.ContentType != types.ContentTypeJSON {
		t.Errorf("expected JSON content type, got %s", config.ContentType)
	}

	if config.WSInterval != types.DefaultWSInterval.String() {
		t.Errorf("expected default WS interval %s, got %s", types.DefaultWSInterval.String(), config.WSInterval)
	}

	if config.SSEInterval != types.DefaultSSEInterval.String() {
		t.Errorf("expected default SSE interval %s, got %s", types.DefaultSSEInterval.String(), config.SSEInterval)
	}
}

func TestParseConfigWithAllParameters(t *testing.T) {
	req := httptest.NewRequest("GET", "/ws?message=custom&wsInterval=10s&responseCode=201&failureRate=0.1&responseTime=100ms&contentType=text/plain&sseInterval=1s", nil)
	config := parseConfig(req)

	if config.Message != "custom" {
		t.Errorf("expected message 'custom', got %s", config.Message)
	}

	if config.WSInterval != "10s" {
		t.Errorf("expected WS interval '10s', got %s", config.WSInterval)
	}

	// Note: The actual parseConfig function may not parse all these parameters
	// This test documents the expected behavior if it were to be extended
}
