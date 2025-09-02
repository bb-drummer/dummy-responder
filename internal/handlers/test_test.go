package handlers

import (
	"net/http/httptest"
	"strings"
	"testing"

	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/types"
)

func TestHandleTestPage(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	HandleTestPage(w, req)

	// Check status code
	if w.Code != 200 {
		t.Errorf("expected status code 200, got %d", w.Code)
	}

	// Check content type
	if w.Header().Get(types.HeaderContentType) != types.ContentTypeHTML {
		t.Errorf("expected HTML content type, got %s", w.Header().Get(types.HeaderContentType))
	}

	body := w.Body.String()

	// Check for basic HTML structure
	if !strings.Contains(body, "<!DOCTYPE html>") {
		t.Error("expected HTML doctype")
	}

	if !strings.Contains(body, "<html") {
		t.Error("expected HTML tag")
	}

	if !strings.Contains(body, "</html>") {
		t.Error("expected closing HTML tag")
	}

	// Check for title
	if !strings.Contains(body, "<title>") {
		t.Error("expected HTML title")
	}

	// Check for specific content related to testing
	if !strings.Contains(body, "Dummy Responder") {
		t.Error("expected page to mention Dummy Responder")
	}

	if !strings.Contains(body, "WebSocket") {
		t.Error("expected page to mention WebSocket")
	}

	if !strings.Contains(body, "SSE") || !strings.Contains(body, "Server-Sent Events") {
		t.Error("expected page to mention SSE/Server-Sent Events")
	}

	// Check for JavaScript functionality
	if !strings.Contains(body, "<script") {
		t.Error("expected JavaScript code for interactivity")
	}

	// Check for CSS styling
	if !strings.Contains(body, "<style") {
		t.Error("expected CSS styling")
	}

	// Check for form controls or interactive elements
	if !strings.Contains(body, "<button") {
		t.Error("expected interactive buttons")
	}

	if !strings.Contains(body, "<input") {
		t.Error("expected input fields")
	}
}

func TestHandleTestPageContentStructure(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	HandleTestPage(w, req)

	body := w.Body.String()

	// Check for test sections
	expectedSections := []string{
		"WebSocket Test",
		"Server-Sent Events",
		"Real-time Testing",
	}

	for _, section := range expectedSections {
		if !strings.Contains(body, section) {
			t.Errorf("expected page to contain section: %s", section)
		}
	}

	// Check for output areas (typically divs or pre tags for displaying results)
	if !strings.Contains(body, "output") {
		t.Error("expected page to have output display areas")
	}

	// Check for connection controls
	expectedControls := []string{
		"connect", "disconnect", "send",
	}

	controlsFound := 0
	for _, control := range expectedControls {
		if strings.Contains(strings.ToLower(body), control) {
			controlsFound++
		}
	}

	if controlsFound < 2 {
		t.Error("expected page to have connection control buttons")
	}
}

func TestHandleTestPageHTTPMethods(t *testing.T) {
	methods := []string{"GET", "POST", "PUT", "DELETE"}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/test", nil)
			w := httptest.NewRecorder()

			HandleTestPage(w, req)

			// The test page should respond to all methods with the same HTML
			if w.Code != 200 {
				t.Errorf("method %s should return 200, got %d", method, w.Code)
			}

			if !strings.Contains(w.Body.String(), "<!DOCTYPE html>") {
				t.Errorf("method %s should return HTML", method)
			}
		})
	}
}

func TestHandleTestPageHeaders(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	HandleTestPage(w, req)

	// Should set proper content type
	contentType := w.Header().Get(types.HeaderContentType)
	if contentType != types.ContentTypeHTML {
		t.Errorf("expected content type %s, got %s", types.ContentTypeHTML, contentType)
	}

	// Check if other important headers are not interfering
	cacheControl := w.Header().Get(types.HeaderCacheControl)
	if cacheControl != "" && cacheControl == "no-cache" {
		// This is okay for a test page, but not required
		t.Logf("test page has cache control: %s", cacheControl)
	}
}
