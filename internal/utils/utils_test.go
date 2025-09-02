package utils

import (
	"math/rand"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/types"
)

const (
	testIP1             = "192.168.1.100"
	testIP2             = "203.0.113.1"
	testIP3             = "198.51.100.1"
	testRemoteAddr      = "10.0.0.1:8080"
	headerXForwardedFor = "X-Forwarded-For"
)

func TestApplyDelay(t *testing.T) {
	t.Run("zero delay", func(t *testing.T) {
		start := time.Now()
		ApplyDelay("0s")
		elapsed := time.Since(start)

		if elapsed > 10*time.Millisecond {
			t.Errorf("expected minimal delay, got %v", elapsed)
		}
	})

	t.Run("fixed delay", func(t *testing.T) {
		start := time.Now()
		ApplyDelay("100ms")
		elapsed := time.Since(start)

		if elapsed < 90*time.Millisecond || elapsed > 150*time.Millisecond {
			t.Errorf("expected ~100ms delay, got %v", elapsed)
		}
	})

	t.Run("random delay", func(t *testing.T) {
		start := time.Now()
		ApplyDelay("random")
		elapsed := time.Since(start)

		minExpected := time.Duration(types.MinRandomDelayMs) * time.Millisecond
		maxExpected := time.Duration(types.MaxRandomDelayMs) * time.Millisecond

		if elapsed < minExpected || elapsed > maxExpected+50*time.Millisecond {
			t.Errorf("random delay %v outside expected range [%v, %v]",
				elapsed, minExpected, maxExpected)
		}
	})

	t.Run("invalid duration", func(t *testing.T) {
		start := time.Now()
		ApplyDelay("invalid")
		elapsed := time.Since(start)

		if elapsed > 10*time.Millisecond {
			t.Errorf("invalid duration should result in no delay, got %v", elapsed)
		}
	})
}

func TestApplyCORS(t *testing.T) {
	w := httptest.NewRecorder()
	ApplyCORS(w)

	expectedHeaders := map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type",
	}

	for header, expectedValue := range expectedHeaders {
		actualValue := w.Header().Get(header)
		if actualValue != expectedValue {
			t.Errorf("expected header %s = %s, got %s", header, expectedValue, actualValue)
		}
	}
}

func TestShouldFailNever(t *testing.T) {
	failures := 0
	iterations := 100
	for i := 0; i < iterations; i++ {
		if ShouldFail(0.0) {
			failures++
		}
	}

	if failures != 0 {
		t.Errorf("expected 0 failures with rate 0.0, got %d", failures)
	}
}

func TestShouldFailAlways(t *testing.T) {
	failures := 0
	iterations := 100
	for i := 0; i < iterations; i++ {
		if ShouldFail(1.0) {
			failures++
		}
	}

	if failures != iterations {
		t.Errorf("expected all failures with rate 1.0, got %d/%d", failures, iterations)
	}
}

func TestShouldFailSometimes(t *testing.T) {
	failures := 0
	iterations := 1000
	failureRate := 0.5

	for i := 0; i < iterations; i++ {
		if ShouldFail(failureRate) {
			failures++
		}
	}

	actualRate := float64(failures) / float64(iterations)
	tolerance := 0.1

	if actualRate < failureRate-tolerance || actualRate > failureRate+tolerance {
		t.Errorf("failure rate %.2f outside expected range [%.2f, %.2f]",
			actualRate, failureRate-tolerance, failureRate+tolerance)
	}
}

func TestGetRandomResponseCode(t *testing.T) {
	validCodes := map[int]bool{
		200: true, 201: true, 202: true, 204: true, 301: true, 302: true,
		400: true, 401: true, 403: true, 404: true, 500: true, 502: true, 503: true,
	}

	// Test multiple random codes to ensure they're all valid
	for i := 0; i < 50; i++ {
		code := GetRandomResponseCode()
		if !validCodes[code] {
			t.Errorf("GetRandomResponseCode returned invalid code: %d", code)
		}
	}
}

func TestGetRandomErrorCode(t *testing.T) {
	validErrorCodes := map[int]bool{
		400: true, 401: true, 403: true, 404: true, 429: true,
		500: true, 502: true, 503: true, 504: true,
	}

	// Test multiple random error codes
	for i := 0; i < 50; i++ {
		code := GetRandomErrorCode()
		if !validErrorCodes[code] {
			t.Errorf("GetRandomErrorCode returned invalid error code: %d", code)
		}
	}
}

func TestPrettyJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		contains []string
	}{
		{
			name:     "simple object",
			input:    map[string]interface{}{"name": "test", "value": 42},
			contains: []string{"\"name\": \"test\"", "\"value\": 42"},
		},
		{
			name:     "array",
			input:    []string{"one", "two", "three"},
			contains: []string{"\"one\"", "\"two\"", "\"three\""},
		},
		{
			name:     "nil value",
			input:    nil,
			contains: []string{"null"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PrettyJSON(tt.input)

			for _, expected := range tt.contains {
				if !strings.Contains(result, expected) {
					t.Errorf("PrettyJSON result should contain %s, got: %s", expected, result)
				}
			}

			// Check indentation
			if tt.input != nil && !strings.Contains(result, "  ") {
				t.Error("PrettyJSON should include indentation")
			}
		})
	}
}

func TestGetClientIP(t *testing.T) {
	tests := []struct {
		name       string
		headers    map[string]string
		remoteAddr string
		expectedIP string
	}{
		{
			name:       "X-Forwarded-For single IP",
			headers:    map[string]string{headerXForwardedFor: testIP1},
			remoteAddr: testRemoteAddr,
			expectedIP: testIP1,
		},
		{
			name:       "X-Forwarded-For multiple IPs",
			headers:    map[string]string{headerXForwardedFor: testIP1 + ", 10.0.0.1, 172.16.0.1"},
			remoteAddr: testRemoteAddr,
			expectedIP: testIP1,
		},
		{
			name:       "X-Real-IP header",
			headers:    map[string]string{"X-Real-IP": testIP2},
			remoteAddr: testRemoteAddr,
			expectedIP: testIP2,
		},
		{
			name:       "CF-Connecting-IP header",
			headers:    map[string]string{"CF-Connecting-IP": testIP3},
			remoteAddr: testRemoteAddr,
			expectedIP: testIP3,
		},
		{
			name:       "X-Client-IP header",
			headers:    map[string]string{"X-Client-IP": "203.0.113.50"},
			remoteAddr: testRemoteAddr,
			expectedIP: "203.0.113.50",
		},
		{
			name:       "no proxy headers",
			headers:    map[string]string{},
			remoteAddr: "192.168.1.100:55432",
			expectedIP: "192.168.1.100:55432",
		},
		{
			name: "X-Forwarded-For takes precedence",
			headers: map[string]string{
				headerXForwardedFor: testIP1,
				"X-Real-IP":         testIP2,
				"CF-Connecting-IP":  testIP3,
			},
			remoteAddr: testRemoteAddr,
			expectedIP: testIP1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			req.RemoteAddr = tt.remoteAddr

			for header, value := range tt.headers {
				req.Header.Set(header, value)
			}

			actualIP := GetClientIP(req)
			if actualIP != tt.expectedIP {
				t.Errorf("expected IP %s, got %s", tt.expectedIP, actualIP)
			}
		})
	}
}

func TestParseResponseCode(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected func(int) bool
	}{
		{
			name:  "valid code",
			input: "404",
			expected: func(code int) bool {
				return code == 404
			},
		},
		{
			name:  "random code",
			input: "random",
			expected: func(code int) bool {
				// Should be one of the valid random codes
				validCodes := []int{200, 201, 202, 204, 301, 302, 400, 401, 403, 404, 500, 502, 503}
				for _, valid := range validCodes {
					if code == valid {
						return true
					}
				}
				return false
			},
		},
		{
			name:  "invalid code",
			input: "abc",
			expected: func(code int) bool {
				return code == types.DefaultResponseCode
			},
		},
		{
			name:  "empty string",
			input: "",
			expected: func(code int) bool {
				return code == types.DefaultResponseCode
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use local random generator for reproducible tests
			rnd := rand.New(rand.NewSource(1))

			result := ParseResponseCode(tt.input)
			if !tt.expected(result) {
				t.Errorf("ParseResponseCode(%s) = %d, validation failed", tt.input, result)
			}
			_ = rnd // Use the random generator if needed
		})
	}
}
