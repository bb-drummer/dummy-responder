package types

import (
	"encoding/json"
	"testing"
	"time"
)

const expectedServiceError = "expected service %s, got %s"

func TestServerConfigJSONSerialization(t *testing.T) {
	config := &ServerConfig{
		Server: ServerSettings{
			Port:            "8080",
			Host:            "localhost",
			ReadTimeout:     30,
			WriteTimeout:    30,
			MaxConnections:  1000,
			EnableProfiling: false,
		},
		Defaults: DefaultSettings{
			ResponseCode: 200,
			Message:      "Test Message",
			ContentType:  ContentTypeJSON,
			Delay:        "1s",
			FailureRate:  0.1,
			FailureCode:  500,
		},
		WebSocket: WebSocketSettings{
			Enabled:         true,
			MessageDelay:    "5s",
			MaxClients:      100,
			PingInterval:    "30s",
			EnableEcho:      true,
			EnableBroadcast: true,
		},
		SSE: SSESettings{
			Enabled:      true,
			EventDelay:   "3s",
			MaxClients:   100,
			KeepAlive:    "30s",
			EnableEvents: true,
		},
		Logging: LoggingSettings{
			Level:       "INFO",
			Format:      "text",
			Timestamp:   true,
			RequestLog:  true,
			ColorOutput: true,
		},
	}

	// Test JSON marshaling
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("failed to marshal config: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaled ServerConfig
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Fatalf("failed to unmarshal config: %v", err)
	}

	// Verify key fields
	if unmarshaled.Server.Port != "8080" {
		t.Errorf("expected port 8080, got %s", unmarshaled.Server.Port)
	}

	if unmarshaled.Defaults.Message != "Test Message" {
		t.Errorf("expected message 'Test Message', got %s", unmarshaled.Defaults.Message)
	}

	if !unmarshaled.WebSocket.Enabled {
		t.Error("expected WebSocket to be enabled")
	}
}

func TestConfigDefaultValues(t *testing.T) {
	config := Config{
		ResponseCode: DefaultResponseCode,
		FailureRate:  0.0,
		ResponseTime: "0s",
		Message:      DefaultMessage,
		ContentType:  ContentTypeJSON,
		WSInterval:   DefaultWSInterval.String(),
		SSEInterval:  DefaultSSEInterval.String(),
	}

	if config.ResponseCode != 200 {
		t.Errorf("expected response code 200, got %d", config.ResponseCode)
	}

	if config.Message != DefaultMessage {
		t.Errorf("expected message %s, got %s", DefaultMessage, config.Message)
	}

	if config.ContentType != ContentTypeJSON {
		t.Errorf("expected content type %s, got %s", ContentTypeJSON, config.ContentType)
	}
}

func TestResponseStructure(t *testing.T) {
	now := time.Now()
	config := Config{
		ResponseCode: 200,
		Message:      "Test",
		ContentType:  ContentTypeJSON,
	}

	response := Response{
		Message: "Hello World",
		RequestInfo: map[string]string{
			"method": "GET",
			"path":   "/test",
		},
		Timestamp: now,
		Config:    config,
	}

	// Test JSON serialization
	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}

	var unmarshaled Response
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if unmarshaled.Message != "Hello World" {
		t.Errorf("expected message 'Hello World', got %s", unmarshaled.Message)
	}

	if unmarshaled.RequestInfo["method"] != "GET" {
		t.Errorf("expected method GET, got %s", unmarshaled.RequestInfo["method"])
	}

	if unmarshaled.Config.ResponseCode != 200 {
		t.Errorf("expected response code 200, got %d", unmarshaled.Config.ResponseCode)
	}
}

func TestHealthResponseJSONSerialization(t *testing.T) {
	health := HealthResponse{
		Status:    "healthy",
		Service:   ServiceName,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	data, err := json.Marshal(health)
	if err != nil {
		t.Fatalf("failed to marshal health response: %v", err)
	}

	var unmarshaled HealthResponse
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Fatalf("failed to unmarshal health response: %v", err)
	}

	if unmarshaled.Status != "healthy" {
		t.Errorf("expected status 'healthy', got %s", unmarshaled.Status)
	}

	if unmarshaled.Service != ServiceName {
		t.Errorf("expected service %s, got %s", ServiceName, unmarshaled.Service)
	}
}

func TestWebSocketMessageStructure(t *testing.T) {
	message := WebSocketMessage{
		Message:   "Hello WebSocket",
		Counter:   1,
		Timestamp: time.Now().Format(time.RFC3339),
		Service:   ServiceName,
		Type:      "websocket",
	}

	data, err := json.Marshal(message)
	if err != nil {
		t.Fatalf("failed to marshal WebSocket message: %v", err)
	}

	var unmarshaled WebSocketMessage
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Fatalf("failed to unmarshal WebSocket message: %v", err)
	}

	if unmarshaled.Message != "Hello WebSocket" {
		t.Errorf("expected message 'Hello WebSocket', got %s", unmarshaled.Message)
	}

	if unmarshaled.Counter != 1 {
		t.Errorf("expected counter 1, got %d", unmarshaled.Counter)
	}

	if unmarshaled.Type != "websocket" {
		t.Errorf("expected type 'websocket', got %s", unmarshaled.Type)
	}

	if unmarshaled.Service != ServiceName {
		t.Errorf("expected service %s, got %s", ServiceName, unmarshaled.Service)
	}
}

func TestSSEEventStructure(t *testing.T) {
	event := SSEEvent{
		Message:   "Hello SSE",
		Counter:   1,
		Timestamp: time.Now().Format(time.RFC3339),
		Service:   ServiceName,
		Type:      "sse",
	}

	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("failed to marshal SSE event: %v", err)
	}

	var unmarshaled SSEEvent
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Fatalf("failed to unmarshal SSE event: %v", err)
	}

	if unmarshaled.Message != "Hello SSE" {
		t.Errorf("expected message 'Hello SSE', got %s", unmarshaled.Message)
	}

	if unmarshaled.Counter != 1 {
		t.Errorf("expected counter 1, got %d", unmarshaled.Counter)
	}

	if unmarshaled.Type != "sse" {
		t.Errorf("expected type 'sse', got %s", unmarshaled.Type)
	}

	if unmarshaled.Service != ServiceName {
		t.Errorf("expected service %s, got %s", ServiceName, unmarshaled.Service)
	}
}

func TestConstants(t *testing.T) {
	// Test content type constants
	expectedContentTypes := map[string]string{
		"ContentTypeJSON":  "application/json",
		"ContentTypePlain": "text/plain",
		"ContentTypeHTML":  "text/html",
		"ContentTypeSSE":   "text/event-stream",
	}

	if ContentTypeJSON != expectedContentTypes["ContentTypeJSON"] {
		t.Errorf("expected ContentTypeJSON %s, got %s", expectedContentTypes["ContentTypeJSON"], ContentTypeJSON)
	}

	if ContentTypePlain != expectedContentTypes["ContentTypePlain"] {
		t.Errorf("expected ContentTypePlain %s, got %s", expectedContentTypes["ContentTypePlain"], ContentTypePlain)
	}

	if ContentTypeHTML != expectedContentTypes["ContentTypeHTML"] {
		t.Errorf("expected ContentTypeHTML %s, got %s", expectedContentTypes["ContentTypeHTML"], ContentTypeHTML)
	}

	if ContentTypeSSE != expectedContentTypes["ContentTypeSSE"] {
		t.Errorf("expected ContentTypeSSE %s, got %s", expectedContentTypes["ContentTypeSSE"], ContentTypeSSE)
	}

	// Test service constants
	if ServiceName != "dummy-responder" {
		t.Errorf("expected ServiceName 'dummy-responder', got %s", ServiceName)
	}

	if DefaultPort != "8080" {
		t.Errorf("expected DefaultPort '8080', got %s", DefaultPort)
	}

	if DefaultResponseCode != 200 {
		t.Errorf("expected DefaultResponseCode 200, got %d", DefaultResponseCode)
	}

	if DefaultMessage != "OK" {
		t.Errorf("expected DefaultMessage 'OK', got %s", DefaultMessage)
	}

	// Test interval constants
	if DefaultWSInterval != 5*time.Second {
		t.Errorf("expected DefaultWSInterval 5s, got %v", DefaultWSInterval)
	}

	if DefaultSSEInterval != 3*time.Second {
		t.Errorf("expected DefaultSSEInterval 3s, got %v", DefaultSSEInterval)
	}

	// Test delay constants
	if MinRandomDelayMs != 50 {
		t.Errorf("expected MinRandomDelayMs 50, got %d", MinRandomDelayMs)
	}

	if MaxRandomDelayMs != 2000 {
		t.Errorf("expected MaxRandomDelayMs 2000, got %d", MaxRandomDelayMs)
	}
}

func TestServerSettingsValidation(t *testing.T) {
	settings := ServerSettings{
		Port:            "8080",
		Host:            "localhost",
		ReadTimeout:     30,
		WriteTimeout:    30,
		MaxConnections:  1000,
		EnableProfiling: false,
	}

	// Basic validation that all fields can be set and retrieved
	if settings.Port != "8080" {
		t.Errorf("expected port 8080, got %s", settings.Port)
	}

	if settings.MaxConnections != 1000 {
		t.Errorf("expected max connections 1000, got %d", settings.MaxConnections)
	}

	if settings.EnableProfiling {
		t.Error("expected profiling to be disabled")
	}
}

func TestDefaultSettingsFailureRateValidation(t *testing.T) {
	tests := []struct {
		name        string
		failureRate float64
		valid       bool
	}{
		{"valid rate 0.0", 0.0, true},
		{"valid rate 0.5", 0.5, true},
		{"valid rate 1.0", 1.0, true},
		{"invalid negative rate", -0.1, false},
		{"invalid high rate", 1.1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := DefaultSettings{
				FailureRate: tt.failureRate,
			}

			// This is just checking the structure, actual validation is in config package
			if settings.FailureRate != tt.failureRate {
				t.Errorf("expected failure rate %f, got %f", tt.failureRate, settings.FailureRate)
			}
		})
	}
}
