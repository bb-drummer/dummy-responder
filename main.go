package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

const (
	ContentTypeJSON     = "application/json"
	ContentTypePlain    = "text/plain"
	ContentTypeHTML     = "text/html"
	DefaultPort         = "8080"
	DefaultResponseCode = 200
	DefaultMessage      = "OK"
)

type Config struct {
	ResponseCode int     `json:"responseCode"`
	FailureRate  float64 `json:"failureRate"`
	ResponseTime string  `json:"responseTime"`
	Message      string  `json:"message"`
	ContentType  string  `json:"contentType"`
}

type Response struct {
	Message     string            `json:"message"`
	RequestInfo map[string]string `json:"requestInfo"`
	Timestamp   time.Time         `json:"timestamp"`
	Config      Config            `json:"config"`
}

func main() {
	http.HandleFunc("/", handleRequest)
	http.HandleFunc("/health", handleHealth)

	port := DefaultPort
	fmt.Printf("🤖 Dummy Responder starting on port %s\n", port)
	fmt.Printf("📖 Usage: http://localhost:%s/?responseCode=200&failureRate=0.1&responseTime=500ms\n", port)
	fmt.Printf("🔗 Example: http://localhost:%s/?responseCode=random&failureRate=0.2&responseTime=random\n", port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", ContentTypeJSON)
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "healthy",
		"service":   "dummy-responder",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	// Parse configuration from query parameters
	config := parseConfig(r)

	// Apply response delay
	applyDelay(config.ResponseTime)

	// Apply failure rate
	if shouldFail(config.FailureRate) {
		config.ResponseCode = getRandomErrorCode()
	}

	// Set response code
	responseCode := config.ResponseCode
	if responseCode == 0 {
		responseCode = 200 // default
	}

	// Determine content type
	contentType := config.ContentType
	if contentType == "" {
		contentType = ContentTypeJSON
	}

	// Build response
	response := Response{
		Message: config.Message,
		RequestInfo: map[string]string{
			"method":     r.Method,
			"path":       r.URL.Path,
			"userAgent":  r.UserAgent(),
			"remoteAddr": r.RemoteAddr,
			"query":      r.URL.RawQuery,
		},
		Timestamp: time.Now(),
		Config:    config,
	}

	// Set headers
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Dummy-Responder", "true")
	w.WriteHeader(responseCode)

	// Send response based on content type
	switch contentType {
	case ContentTypeJSON:
		json.NewEncoder(w).Encode(response)
	case ContentTypePlain:
		fmt.Fprintf(w, "Dummy Response: %s (Code: %d)", response.Message, responseCode)
	case ContentTypeHTML:
		fmt.Fprintf(w, `
			<html>
				<body>
					<h1>🤖 Dummy Responder</h1>
					<p><strong>Message:</strong> %s</p>
					<p><strong>Response Code:</strong> %d</p>
					<p><strong>Timestamp:</strong> %s</p>
					<pre>%s</pre>
				</body>
			</html>
		`, response.Message, responseCode, response.Timestamp.Format(time.RFC3339), prettyJSON(response))
	default:
		json.NewEncoder(w).Encode(response)
	}
}

func parseConfig(r *http.Request) Config {
	query := r.URL.Query()

	config := Config{
		ResponseCode: DefaultResponseCode,
		FailureRate:  0.0,
		ResponseTime: "0ms",
		Message:      DefaultMessage,
		ContentType:  ContentTypeJSON,
	}

	// Parse response code
	if code := query.Get("responseCode"); code != "" {
		if code == "random" {
			config.ResponseCode = getRandomResponseCode()
		} else if parsed, err := strconv.Atoi(code); err == nil {
			config.ResponseCode = parsed
		}
	}

	// Parse failure rate
	if rate := query.Get("failureRate"); rate != "" {
		if parsed, err := strconv.ParseFloat(rate, 64); err == nil {
			config.FailureRate = parsed
		}
	}

	// Parse response time
	if time := query.Get("responseTime"); time != "" {
		config.ResponseTime = time
	}

	// Parse custom message
	if msg := query.Get("message"); msg != "" {
		config.Message = msg
	}

	// Parse content type
	if ct := query.Get("contentType"); ct != "" {
		config.ContentType = ct
	}

	return config
}

func applyDelay(responseTime string) {
	if responseTime == "random" {
		// Random delay between 50ms and 2s
		delay := time.Duration(rand.Intn(1950)+50) * time.Millisecond
		time.Sleep(delay)
		return
	}

	if duration, err := time.ParseDuration(responseTime); err == nil {
		time.Sleep(duration)
	}
}

func shouldFail(failureRate float64) bool {
	return rand.Float64() < failureRate
}

func getRandomResponseCode() int {
	codes := []int{200, 201, 202, 204, 301, 302, 400, 401, 403, 404, 500, 502, 503}
	return codes[rand.Intn(len(codes))]
}

func getRandomErrorCode() int {
	errorCodes := []int{400, 401, 403, 404, 429, 500, 502, 503, 504}
	return errorCodes[rand.Intn(len(errorCodes))]
}

func prettyJSON(v interface{}) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
