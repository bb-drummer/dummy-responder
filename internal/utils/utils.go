package utils

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/types"
)

// ApplyDelay applies the configured response delay
func ApplyDelay(responseTime string) {
	if responseTime == "random" {
		// Random delay between MinRandomDelayMs and MaxRandomDelayMs
		delayRange := types.MaxRandomDelayMs - types.MinRandomDelayMs
		delay := time.Duration(rand.Intn(delayRange)+types.MinRandomDelayMs) * time.Millisecond
		time.Sleep(delay)
		return
	}

	if duration, err := time.ParseDuration(responseTime); err == nil {
		time.Sleep(duration)
	}
}

// ApplyCORS sets Cross-Origin Resource Sharing headers
func ApplyCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// ShouldFail determines if a request should fail based on failure rate
func ShouldFail(failureRate float64) bool {
	return rand.Float64() < failureRate
}

// GetRandomResponseCode returns a random HTTP status code
func GetRandomResponseCode() int {
	codes := []int{200, 201, 202, 204, 301, 302, 400, 401, 403, 404, 500, 502, 503}
	return codes[rand.Intn(len(codes))]
}

// GetRandomErrorCode returns a random error HTTP status code
func GetRandomErrorCode() int {
	errorCodes := []int{400, 401, 403, 404, 429, 500, 502, 503, 504}
	return errorCodes[rand.Intn(len(errorCodes))]
}

// PrettyJSON formats a value as indented JSON
func PrettyJSON(v interface{}) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}

// GetClientIP extracts the real client IP from request headers, handling proxies and load balancers
func GetClientIP(r *http.Request) string {
	// Check for X-Forwarded-For header (most common)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For can contain multiple IPs, the first one is the original client
		if idx := strings.Index(xff, ","); idx != -1 {
			return strings.TrimSpace(xff[:idx])
		}
		return strings.TrimSpace(xff)
	}

	// Check for X-Real-IP header (used by some proxies)
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}

	// Check for CF-Connecting-IP header (Cloudflare)
	if cfip := r.Header.Get("CF-Connecting-IP"); cfip != "" {
		return strings.TrimSpace(cfip)
	}

	// Check for X-Client-IP header (some proxies)
	if xcip := r.Header.Get("X-Client-IP"); xcip != "" {
		return strings.TrimSpace(xcip)
	}

	// Fall back to RemoteAddr if no proxy headers found
	return r.RemoteAddr
}

// ParseResponseCode parses response code from string, handling "random" case
func ParseResponseCode(code string) int {
	if code == "random" {
		return GetRandomResponseCode()
	}

	if parsed, err := strconv.Atoi(code); err == nil {
		return parsed
	}

	return types.DefaultResponseCode
}
