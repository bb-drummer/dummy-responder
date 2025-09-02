package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/types"
)

func TestHandleHealth(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	HandleHealth(w, req)

	// Check status code
	if w.Code != http.StatusOK {
		t.Errorf("expected status code 200, got %d", w.Code)
	}

	// Check content type
	expectedContentType := types.ContentTypeJSON
	actualContentType := w.Header().Get(types.HeaderContentType)
	if actualContentType != expectedContentType {
		t.Errorf("expected content type %s, got %s", expectedContentType, actualContentType)
	}

	// Check CORS headers
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("expected CORS headers to be set")
	}

	// Parse response body
	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Check response fields
	if response["status"] != "healthy" {
		t.Errorf("expected status 'healthy', got %s", response["status"])
	}

	if response["service"] != types.ServiceName {
		t.Errorf("expected service %s, got %s", types.ServiceName, response["service"])
	}

	if response["timestamp"] == "" {
		t.Error("expected timestamp to be present")
	}
}

func TestHandleConfigEndpoint(t *testing.T) {
	config := &types.ServerConfig{
		Server: types.ServerSettings{
			Port: "8080",
			Host: "localhost",
		},
		Defaults: types.DefaultSettings{
			ResponseCode: 200,
			Message:      "Test",
		},
	}

	req := httptest.NewRequest("GET", "/config", nil)
	w := httptest.NewRecorder()

	HandleConfigEndpoint(w, req, config)

	// Check status code
	if w.Code != http.StatusOK {
		t.Errorf("expected status code 200, got %d", w.Code)
	}

	// Check content type
	if w.Header().Get(types.HeaderContentType) != types.ContentTypeJSON {
		t.Error("expected JSON content type")
	}

	// Check cache control header
	if w.Header().Get(types.HeaderCacheControl) != "no-cache" {
		t.Error("expected no-cache header")
	}

	// Parse response
	var returnedConfig types.ServerConfig
	if err := json.NewDecoder(w.Body).Decode(&returnedConfig); err != nil {
		t.Fatalf("failed to decode config response: %v", err)
	}

	// Verify config values
	if returnedConfig.Server.Port != "8080" {
		t.Errorf("expected port 8080, got %s", returnedConfig.Server.Port)
	}

	if returnedConfig.Defaults.Message != "Test" {
		t.Errorf("expected message 'Test', got %s", returnedConfig.Defaults.Message)
	}
}

func TestHandleRequest_BasicGET(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	HandleRequest(w, req)

	// Check status code
	if w.Code != http.StatusOK {
		t.Errorf("expected status code 200, got %d", w.Code)
	}

	// Parse response
	var response types.Response
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Check response structure
	if response.Message != types.DefaultMessage {
		t.Errorf("expected default message %s, got %s", types.DefaultMessage, response.Message)
	}

	if response.Config.ResponseCode != types.DefaultResponseCode {
		t.Errorf("expected default response code %d, got %d", types.DefaultResponseCode, response.Config.ResponseCode)
	}

	// Check request info
	if response.RequestInfo["method"] != "GET" {
		t.Errorf("expected method GET, got %s", response.RequestInfo["method"])
	}

	if response.RequestInfo["path"] != "/" {
		t.Errorf("expected path /, got %s", response.RequestInfo["path"])
	}
}

func TestHandleRequest_WithParameters(t *testing.T) {
	req := httptest.NewRequest("GET", "/?responseCode=404&message=Not+Found&failureRate=0.0", nil)
	w := httptest.NewRecorder()

	HandleRequest(w, req)

	// Check status code
	if w.Code != http.StatusNotFound {
		t.Errorf("expected status code 404, got %d", w.Code)
	}

	// Parse response
	var response types.Response
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Check configured values
	if response.Config.ResponseCode != 404 {
		t.Errorf("expected response code 404, got %d", response.Config.ResponseCode)
	}

	if response.Message != "Not Found" {
		t.Errorf("expected message 'Not Found', got %s", response.Message)
	}
}

func TestHandleRequest_RandomResponseCode(t *testing.T) {
	req := httptest.NewRequest("GET", "/?responseCode=random", nil)
	w := httptest.NewRecorder()

	HandleRequest(w, req)

	// The response code should be one of the valid random codes
	validCodes := map[int]bool{
		200: true, 201: true, 202: true, 204: true, 301: true, 302: true,
		400: true, 401: true, 403: true, 404: true, 500: true, 502: true, 503: true,
	}

	if !validCodes[w.Code] {
		t.Errorf("random response code %d not in valid set", w.Code)
	}
}

func TestHandleRequest_FailureRate(t *testing.T) {
	// Test with 100% failure rate
	req := httptest.NewRequest("GET", "/?failureRate=1.0", nil)
	w := httptest.NewRecorder()

	HandleRequest(w, req)

	// Should be an error code (400-599)
	if w.Code < 400 || w.Code >= 600 {
		t.Errorf("expected error status code with 100%% failure rate, got %d", w.Code)
	}
}

func TestHandleRequest_ContentTypes(t *testing.T) {
	tests := []struct {
		name           string
		contentType    string
		expectedHeader string
		checkBody      func(string) bool
	}{
		{
			name:           "JSON content type",
			contentType:    "application/json",
			expectedHeader: types.ContentTypeJSON,
			checkBody: func(body string) bool {
				// Should be valid JSON
				var response types.Response
				return json.Unmarshal([]byte(body), &response) == nil
			},
		},
		{
			name:           "Plain text content type",
			contentType:    "text/plain",
			expectedHeader: types.ContentTypePlain,
			checkBody: func(body string) bool {
				return body != "" && !strings.HasPrefix(body, "{")
			},
		},
		{
			name:           "HTML content type",
			contentType:    "text/html",
			expectedHeader: types.ContentTypeHTML,
			checkBody: func(body string) bool {
				return strings.Contains(body, "<") && strings.Contains(body, ">")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/?contentType="+tt.contentType, nil)
			w := httptest.NewRecorder()

			HandleRequest(w, req)

			// Check content type header
			if w.Header().Get(types.HeaderContentType) != tt.expectedHeader {
				t.Errorf("expected content type %s, got %s", tt.expectedHeader, w.Header().Get(types.HeaderContentType))
			}

			// Check body format
			body := w.Body.String()
			if !tt.checkBody(body) {
				t.Errorf("body format validation failed for %s: %s", tt.contentType, body)
			}
		})
	}
}

func TestHandleRequest_Methods(t *testing.T) {
	methods := []string{"GET", "POST", "PUT", "DELETE", "PATCH"}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/", nil)
			w := httptest.NewRecorder()

			HandleRequest(w, req)

			// Should accept all methods
			if w.Code != http.StatusOK {
				t.Errorf("method %s should be accepted, got status %d", method, w.Code)
			}

			// Parse response to check method is recorded
			var response types.Response
			if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
				t.Fatalf("failed to decode response for %s: %v", method, err)
			}

			if response.RequestInfo["method"] != method {
				t.Errorf("expected method %s in request info, got %s", method, response.RequestInfo["method"])
			}
		})
	}
}

func TestHandleRequest_WithHeaders(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("User-Agent", "Test-Agent")
	req.Header.Set("X-Custom-Header", "custom-value")

	w := httptest.NewRecorder()

	HandleRequest(w, req)

	// Parse response to check headers are recorded
	var response types.Response
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Check that user agent is captured
	if response.RequestInfo["userAgent"] != "Test-Agent" {
		t.Errorf("expected user agent 'Test-Agent', got %s", response.RequestInfo["userAgent"])
	}
}

func TestHandleRequest_ResponseTime(t *testing.T) {
	// Test with minimal delay to avoid slowing down tests
	req := httptest.NewRequest("GET", "/?responseTime=1ms", nil)
	w := httptest.NewRecorder()

	HandleRequest(w, req)

	// Should complete successfully
	if w.Code != http.StatusOK {
		t.Errorf("expected status code 200, got %d", w.Code)
	}

	// Parse response
	var response types.Response
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Check that response time config is preserved
	if response.Config.ResponseTime != "1ms" {
		t.Errorf("expected response time '1ms', got %s", response.Config.ResponseTime)
	}
}
