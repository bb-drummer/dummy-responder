// Package main Dummy Responder Service
//
// A lightweight HTTP service for testing and development with WebSocket and SSE support.
// Perfect for mocking APIs, simulating network conditions, and testing real-time communication.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	httpSwagger "github.com/swaggo/http-swagger"
	"golang.org/x/net/websocket"
	"gopkg.in/yaml.v3"

	_ "gitlab.bjoernbartels.earth/devops/dummy-responder/docs" // This line is necessary for go-swagger to find your docs!
)

const (
	ContentTypeJSON     = "application/json"
	ContentTypePlain    = "text/plain"
	ContentTypeHTML     = "text/html"
	ContentTypeSSE      = "text/event-stream"
	HeaderContentType   = "Content-Type"
	HeaderCacheControl  = "Cache-Control"
	ServiceName         = "dummy-responder"
	DefaultPort         = "8080"
	DefaultResponseCode = 200
	DefaultMessage      = "OK"
	DefaultWSInterval   = 5 * time.Second
	DefaultSSEInterval  = 3 * time.Second
	DefaultConfigFile   = "config.yml"

	// Random delay constraints
	MinRandomDelayMs = 50
	MaxRandomDelayMs = 2000
)

// ServerConfig represents the overall server configuration
type ServerConfig struct {
	Server    ServerSettings    `yaml:"server" json:"server" description:"Server configuration"`
	Defaults  DefaultSettings   `yaml:"defaults" json:"defaults" description:"Default response settings"`
	WebSocket WebSocketSettings `yaml:"websocket" json:"websocket" description:"WebSocket configuration"`
	SSE       SSESettings       `yaml:"sse" json:"sse" description:"Server-Sent Events configuration"`
	Logging   LoggingSettings   `yaml:"logging" json:"logging" description:"Logging configuration"`
}

// ServerSettings represents server-level configuration
type ServerSettings struct {
	Port            string `yaml:"port" json:"port" example:"8080" description:"Port to listen on"`
	Host            string `yaml:"host" json:"host" example:"localhost" description:"Host to bind to"`
	ReadTimeout     int    `yaml:"readTimeout" json:"readTimeout" example:"30" description:"HTTP read timeout in seconds"`
	WriteTimeout    int    `yaml:"writeTimeout" json:"writeTimeout" example:"30" description:"HTTP write timeout in seconds"`
	MaxConnections  int    `yaml:"maxConnections" json:"maxConnections" example:"1000" description:"Maximum concurrent connections"`
	EnableProfiling bool   `yaml:"enableProfiling" json:"enableProfiling" example:"false" description:"Enable pprof endpoints"`
}

// DefaultSettings represents default response behavior
type DefaultSettings struct {
	ResponseCode int     `yaml:"responseCode" json:"responseCode" example:"200" description:"Default HTTP status code"`
	Message      string  `yaml:"message" json:"message" example:"Hello, World!" description:"Default response message"`
	ContentType  string  `yaml:"contentType" json:"contentType" example:"text/plain" description:"Default content type"`
	Delay        string  `yaml:"delay" json:"delay" example:"0s" description:"Default response delay"`
	FailureRate  float64 `yaml:"failureRate" json:"failureRate" example:"0.0" description:"Default failure rate (0-1)"`
	FailureCode  int     `yaml:"failureCode" json:"failureCode" example:"500" description:"Default failure status code"`
}

// WebSocketSettings represents WebSocket configuration
type WebSocketSettings struct {
	Enabled         bool   `yaml:"enabled" json:"enabled" example:"true" description:"Enable WebSocket endpoints"`
	MessageDelay    string `yaml:"messageDelay" json:"messageDelay" example:"5s" description:"Delay between automatic messages"`
	MaxClients      int    `yaml:"maxClients" json:"maxClients" example:"100" description:"Maximum WebSocket clients"`
	PingInterval    string `yaml:"pingInterval" json:"pingInterval" example:"30s" description:"WebSocket ping interval"`
	EnableEcho      bool   `yaml:"enableEcho" json:"enableEcho" example:"true" description:"Enable message echoing"`
	EnableBroadcast bool   `yaml:"enableBroadcast" json:"enableBroadcast" example:"true" description:"Enable message broadcasting"`
}

// SSESettings represents Server-Sent Events configuration
type SSESettings struct {
	Enabled      bool   `yaml:"enabled" json:"enabled" example:"true" description:"Enable SSE endpoints"`
	EventDelay   string `yaml:"eventDelay" json:"eventDelay" example:"3s" description:"Delay between SSE events"`
	MaxClients   int    `yaml:"maxClients" json:"maxClients" example:"100" description:"Maximum SSE clients"`
	KeepAlive    string `yaml:"keepAlive" json:"keepAlive" example:"30s" description:"SSE keep-alive interval"`
	EnableEvents bool   `yaml:"enableEvents" json:"enableEvents" example:"true" description:"Enable automatic events"`
}

// LoggingSettings represents logging configuration
type LoggingSettings struct {
	Level       string `yaml:"level" json:"level" example:"INFO" description:"Log level (DEBUG, INFO, WARN, ERROR)"`
	Format      string `yaml:"format" json:"format" example:"text" description:"Log format (text, json)"`
	Timestamp   bool   `yaml:"timestamp" json:"timestamp" example:"true" description:"Include timestamps in logs"`
	RequestLog  bool   `yaml:"requestLog" json:"requestLog" example:"true" description:"Log HTTP requests"`
	ColorOutput bool   `yaml:"colorOutput" json:"colorOutput" example:"true" description:"Enable colored log output"`
}

// Config represents the configuration parameters for the dummy responder
type Config struct {
	ResponseCode int     `json:"responseCode" example:"200" description:"HTTP status code to return"`
	FailureRate  float64 `json:"failureRate" example:"0.1" description:"Probability of returning error (0-1)"`
	ResponseTime string  `json:"responseTime" example:"1s" description:"Delay before response"`
	Message      string  `json:"message" example:"Hello World" description:"Custom response message"`
	ContentType  string  `json:"contentType" example:"application/json" description:"Response content type"`
	WSInterval   string  `json:"wsInterval" example:"5s" description:"WebSocket message interval"`
	SSEInterval  string  `json:"sseInterval" example:"3s" description:"SSE event interval"`
}

// Response represents the standard HTTP response format
type Response struct {
	Message     string            `json:"message" example:"Hello World" description:"Response message"`
	RequestInfo map[string]string `json:"requestInfo" description:"Information about the request"`
	Timestamp   time.Time         `json:"timestamp" example:"2025-08-30T09:17:30Z" description:"Response timestamp"`
	Config      Config            `json:"config" description:"Configuration used for this response"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string `json:"status" example:"healthy" description:"Service status"`
	Service   string `json:"service" example:"dummy-responder" description:"Service name"`
	Timestamp string `json:"timestamp" example:"2025-08-30T09:17:30Z" description:"Health check timestamp"`
}

// WebSocketMessage represents a WebSocket message format
type WebSocketMessage struct {
	Message   string `json:"message" example:"Hello WebSocket" description:"Message content"`
	Counter   int    `json:"counter" example:"1" description:"Message counter"`
	Timestamp string `json:"timestamp" example:"2025-08-30T09:17:30Z" description:"Message timestamp"`
	Service   string `json:"service" example:"dummy-responder" description:"Service name"`
	Type      string `json:"type" example:"websocket" description:"Message type"`
}

// SSEEvent represents a Server-Sent Event format
type SSEEvent struct {
	Message   string `json:"message" example:"Hello SSE" description:"Event message"`
	Counter   int    `json:"counter" example:"1" description:"Event counter"`
	Timestamp string `json:"timestamp" example:"2025-08-30T09:17:30Z" description:"Event timestamp"`
	Service   string `json:"service" example:"dummy-responder" description:"Service name"`
	Type      string `json:"type" example:"sse" description:"Event type"`
}

// loadDefaultConfig returns a default configuration
func loadDefaultConfig() *ServerConfig {
	return &ServerConfig{
		Server: ServerSettings{
			Port:            DefaultPort,
			Host:            "0.0.0.0",
			ReadTimeout:     30, // x * time.Second,
			WriteTimeout:    30, // x * time.Second,
			MaxConnections:  1000,
			EnableProfiling: false,
		},
		Defaults: DefaultSettings{
			ResponseCode: DefaultResponseCode,
			Message:      "Hello, World!",
			ContentType:  ContentTypePlain,
			Delay:        "0s",
			FailureRate:  0.0,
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
}

// loadConfigFromFile loads configuration from a YAML file
func loadConfigFromFile(filename string) (*ServerConfig, error) {
	// Start with defaults
	config := loadDefaultConfig()

	// Check if file exists
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return config, nil // Return defaults if file doesn't exist
	}

	// Read file
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", filename, err)
	}

	// Parse YAML
	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", filename, err)
	}

	log.Printf("✅ Configuration loaded from %s", filename)
	return config, nil
}

// applyEnvironmentOverrides applies environment variable overrides to config
func applyEnvironmentOverrides(config *ServerConfig) {
	if port := os.Getenv("PORT"); port != "" {
		config.Server.Port = port
	}
	if host := os.Getenv("HOST"); host != "" {
		config.Server.Host = host
	}
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		config.Logging.Level = logLevel
	}
	if maxConn := os.Getenv("MAX_CONNECTIONS"); maxConn != "" {
		if val, err := strconv.Atoi(maxConn); err == nil {
			config.Server.MaxConnections = val
		}
	}
}

// applyCLIOverrides applies command-line flag overrides to config
func applyCLIOverrides(config *ServerConfig, port *string) {
	if port != nil && *port != "" {
		config.Server.Port = *port
	}
}

// validateConfig validates the configuration
func validateConfig(config *ServerConfig) error {
	if config.Server.Port == "" {
		return fmt.Errorf("server port cannot be empty")
	}
	if config.Server.MaxConnections <= 0 {
		return fmt.Errorf("max connections must be positive")
	}
	if config.Defaults.FailureRate < 0 || config.Defaults.FailureRate > 1 {
		return fmt.Errorf("failure rate must be between 0 and 1")
	}
	return nil
}

// fileExists checks if a file exists
func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}

// generateExampleConfig generates an example configuration file
func generateExampleConfig(filename string) error {
	config := loadDefaultConfig()

	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	header := `# Dummy Responder Configuration File
# This is an example configuration with all available options
# Uncomment and modify values as needed

`

	fullContent := header + string(data)

	if err := os.WriteFile(filename, []byte(fullContent), 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// @title			Dummy Responder API
// @version		1.0
// @description	A configurable HTTP service for testing with WebSocket and SSE support
// @termsOfService	http://swagger.io/terms/
//
// @contact.name	API Support
// @contact.url	https://gitlab.bjoernbartels.earth/devops/dummy-responder
// @contact.email	info@bjoernbartels.earth
//
// @license.name	MIT
// @license.url	https://opensource.org/licenses/MIT
//
// @host	api.responder.bjoernbartels.tech
// @basePath	/
//
// @schemes	https ws
//
// @tag.name			Health
// @tag.description	Health check endpoints
// @tag.name			HTTP
// @tag.description	Configurable HTTP response endpoints
// @tag.name			WebSocket
// @tag.description	Real-time WebSocket messaging
// @tag.name			SSE
// @tag.description	Server-Sent Events streaming
// @tag.name			Testing
// @tag.description	Interactive testing pages
func main() {
	config, shouldExit := parseCommandLineAndConfig()
	if shouldExit {
		return
	}

	setupRoutes(config)
	printStartupInfo(config)
	startServer(config)
}

// parseCommandLineAndConfig handles CLI parsing and configuration loading
func parseCommandLineAndConfig() (*ServerConfig, bool) {
	// Define CLI flags
	var (
		port       = flag.String("port", "", "Port to listen on (overrides config file and environment)")
		configFile = flag.String("config", DefaultConfigFile, "Path to configuration file")
		help       = flag.Bool("help", false, "Show help message")
		genConfig  = flag.Bool("gen-config", false, "Generate example configuration file")
	)

	// Custom usage message
	flag.Usage = createUsageFunc()

	// Parse command line flags
	flag.Parse()

	// Show help if requested
	if *help {
		flag.Usage()
		return nil, true
	}

	// Generate config file if requested
	if *genConfig {
		if err := generateExampleConfig(*configFile); err != nil {
			log.Fatalf("❌ Failed to generate config file: %v", err)
		}
		fmt.Printf("✅ Example configuration file generated: %s\n", *configFile)
		fmt.Printf("💡 Edit the file and restart the service to use the new configuration\n")
		return nil, true
	}

	// Load and validate configuration
	config, err := loadAndValidateConfig(*configFile, port)
	if err != nil {
		log.Fatalf("❌ Configuration error: %v", err)
	}

	return config, false
}

// createUsageFunc returns the custom usage function for CLI help
func createUsageFunc() func() {
	return func() {
		fmt.Fprintf(os.Stderr, "Dummy Responder - Configurable Mock Service\n\n")
		fmt.Fprintf(os.Stderr, "Usage: %s [OPTIONS]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nConfiguration Priority (highest to lowest):\n")
		fmt.Fprintf(os.Stderr, "  1. Command-line flags\n")
		fmt.Fprintf(os.Stderr, "  2. Environment variables\n")
		fmt.Fprintf(os.Stderr, "  3. Configuration file (%s)\n", DefaultConfigFile)
		fmt.Fprintf(os.Stderr, "  4. Built-in defaults\n")
		fmt.Fprintf(os.Stderr, "\nEnvironment Variables:\n")
		fmt.Fprintf(os.Stderr, "  PORT         Port to listen on (default: %s)\n", DefaultPort)
		fmt.Fprintf(os.Stderr, "  HOST         Host to bind to (default: 0.0.0.0)\n")
		fmt.Fprintf(os.Stderr, "  LOG_LEVEL    Log level (DEBUG, INFO, WARN, ERROR)\n")
		fmt.Fprintf(os.Stderr, "  MAX_CONNECTIONS  Maximum concurrent connections\n")
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s                           # Use config.yml if exists, otherwise defaults\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -port 9090                # Override port via CLI\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -config custom.yml        # Use custom config file\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -gen-config               # Generate example config.yml\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  PORT=3000 %s                 # Override port via env var\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nAPI Endpoints:\n")
		fmt.Fprintf(os.Stderr, "  GET  /                HTTP responses with configurable parameters\n")
		fmt.Fprintf(os.Stderr, "  GET  /health          Health check endpoint\n")
		fmt.Fprintf(os.Stderr, "  GET  /config          Current configuration (JSON)\n")
		fmt.Fprintf(os.Stderr, "  WS   /ws              WebSocket endpoint\n")
		fmt.Fprintf(os.Stderr, "  GET  /sse, /events    Server-Sent Events endpoint\n")
		fmt.Fprintf(os.Stderr, "  GET  /test            Interactive test page\n")
		fmt.Fprintf(os.Stderr, "  GET  /swagger/        API documentation\n")
	}
}

// loadAndValidateConfig loads configuration from file and applies overrides
func loadAndValidateConfig(configFile string, port *string) (*ServerConfig, error) {
	config, err := loadConfigFromFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	// Apply overrides in priority order
	applyEnvironmentOverrides(config)
	applyCLIOverrides(config, port)

	// Validate configuration
	if err := validateConfig(config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}

// setupRoutes configures all HTTP routes
func setupRoutes(config *ServerConfig) {
	http.HandleFunc("/", handleRequest)
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/config", func(w http.ResponseWriter, r *http.Request) {
		handleConfigEndpoint(w, r, config)
	})
	http.HandleFunc("/ws", handleWebSocket)
	http.HandleFunc("/sse", handleSSE)
	http.HandleFunc("/events", handleSSE) // Alternative SSE endpoint
	http.HandleFunc("/test", handleTestPage)

	// Swagger UI
	http.HandleFunc("/swagger/", httpSwagger.WrapHandler)
}

// printStartupInfo displays configuration and endpoint information
func printStartupInfo(config *ServerConfig) {
	fmt.Printf("🤖 Dummy Responder starting with configuration:\n")
	fmt.Printf("   📡 Server: %s:%s\n", config.Server.Host, config.Server.Port)
	fmt.Printf("   📝 Log level: %s\n", config.Logging.Level)
	fmt.Printf("   🔗 Max connections: %d\n", config.Server.MaxConnections)

	fmt.Printf("📖 Usage: http://localhost:%s/?responseCode=200&failureRate=0.1&responseTime=500ms\n", config.Server.Port)
	fmt.Printf("🔗 Example: http://localhost:%s/?responseCode=random&failureRate=0.2&responseTime=random\n", config.Server.Port)
	fmt.Printf("🌐 WebSocket: ws://localhost:%s/ws?wsInterval=2s&message=Hello\n", config.Server.Port)
	fmt.Printf("📡 SSE: http://localhost:%s/sse?sseInterval=1s&message=Event\n", config.Server.Port)
	fmt.Printf("🧪 Test Page: http://localhost:%s/test\n", config.Server.Port)
	fmt.Printf("📚 API Docs: http://localhost:%s/swagger/\n", config.Server.Port)
	fmt.Printf("⚙️  Config: http://localhost:%s/config\n", config.Server.Port)
}

// startServer starts the HTTP server with the given configuration
func startServer(config *ServerConfig) {
	serverAddr := ":" + config.Server.Port
	log.Printf("🚀 Starting server on %s", serverAddr)
	log.Fatal(http.ListenAndServe(serverAddr, nil))
}

// handleHealth godoc
//
//	@Summary		Health check endpoint
//	@Description	Returns the service health status
//	@Tags			Health
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	HealthResponse
//	@Router			/health [get]
func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(HeaderContentType, ContentTypeJSON)
	applyCORS(w)
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "healthy",
		"service":   ServiceName,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// handleConfigEndpoint godoc
//
//	@Summary		Get current configuration
//	@Description	Returns the current server configuration in JSON format
//	@Tags			Config
//	@Produce		json
//	@Success		200	{object}	ServerConfig	"Current configuration"
//	@Router			/config [get]
func handleConfigEndpoint(w http.ResponseWriter, r *http.Request, config *ServerConfig) {
	w.Header().Set(HeaderContentType, ContentTypeJSON)
	w.Header().Set(HeaderCacheControl, "no-cache")
	applyCORS(w)

	if err := json.NewEncoder(w).Encode(config); err != nil {
		http.Error(w, "Failed to encode configuration", http.StatusInternalServerError)
		return
	}
}

// handleRequest godoc
//
//	@Summary		Configurable HTTP response endpoint
//	@Description	Returns configurable HTTP responses with delays, status codes, and failure simulation
//	@Tags			HTTP
//	@Accept			json
//	@Produce		json,plain,html
//	@Param			responseCode	query	string	false	"HTTP status code (number or 'random')"	example(200)
//	@Param			failureRate		query	number	false	"Probability of error (0-1)"				example(0.1)
//	@Param			responseTime	query	string	false	"Response delay (e.g., '1s', 'random')"	example(500ms)
//	@Param			message			query	string	false	"Custom response message"					example(Hello World)
//	@Param			contentType		query	string	false	"Response content type"						example(application/json)
//	@Success		200				{object}	Response	"Successful response"
//	@Success		400				{object}	Response	"Bad request (if configured)"
//	@Success		404				{object}	Response	"Not found (if configured)"
//	@Success		500				{object}	Response	"Server error (if configured)"
//	@Router			/ [get]
//	@Router			/ [post]
//	@Router			/ [put]
//	@Router			/ [delete]
func handleRequest(w http.ResponseWriter, r *http.Request) {
	// Parse configuration from query parameters
	config := parseConfig(r)

	// Apply response delay
	applyDelay(config.ResponseTime)

	// Apply failure rate simulation
	if shouldFail(config.FailureRate) {
		config.ResponseCode = getRandomErrorCode()
	}

	// Build and send response
	response := buildResponse(r, config)
	sendResponse(w, response, config)
}

// buildResponse creates the standard response structure
func buildResponse(r *http.Request, config Config) Response {
	return Response{
		Message: config.Message,
		RequestInfo: map[string]string{
			"method":        r.Method,
			"path":          r.URL.Path,
			"userAgent":     r.UserAgent(),
			"clientIP":      getClientIP(r),
			"remoteAddr":    r.RemoteAddr,
			"query":         r.URL.RawQuery,
			"xForwardedFor": r.Header.Get("X-Forwarded-For"),
			"xRealIP":       r.Header.Get("X-Real-IP"),
			"host":          r.Host,
		},
		Timestamp: time.Now(),
		Config:    config,
	}
}

// sendResponse sends the HTTP response based on configuration
func sendResponse(w http.ResponseWriter, response Response, config Config) {
	responseCode := config.ResponseCode
	if responseCode == 0 {
		responseCode = DefaultResponseCode
	}

	contentType := config.ContentType
	if contentType == "" {
		contentType = ContentTypeJSON
	}

	// Set headers
	applyCORS(w)
	w.Header().Set(HeaderContentType, contentType)
	w.Header().Set("X-Dummy-Responder", "true")
	w.WriteHeader(responseCode)

	// Send response based on content type
	switch contentType {
	case ContentTypeJSON:
		json.NewEncoder(w).Encode(response)
	case ContentTypePlain:
		fmt.Fprintf(w, "Dummy Response: %s (Code: %d)", response.Message, responseCode)
	case ContentTypeHTML:
		sendHTMLResponse(w, response, responseCode)
	default:
		json.NewEncoder(w).Encode(response)
	}
}

// sendHTMLResponse sends an HTML formatted response
func sendHTMLResponse(w http.ResponseWriter, response Response, responseCode int) {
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
}

// parseConfig extracts configuration from HTTP request query parameters
func parseConfig(r *http.Request) Config {
	query := r.URL.Query()

	config := Config{
		ResponseCode: DefaultResponseCode,
		FailureRate:  0.0,
		ResponseTime: "0ms",
		Message:      DefaultMessage,
		ContentType:  ContentTypeJSON,
		WSInterval:   DefaultWSInterval.String(),
		SSEInterval:  DefaultSSEInterval.String(),
	}

	// Parse response code
	if code := query.Get("responseCode"); code != "" {
		config.ResponseCode = parseResponseCode(code)
	}

	// Parse failure rate
	if rate := query.Get("failureRate"); rate != "" {
		if parsed, err := strconv.ParseFloat(rate, 64); err == nil {
			config.FailureRate = parsed
		}
	}

	// Parse response time
	if responseTime := query.Get("responseTime"); responseTime != "" {
		config.ResponseTime = responseTime
	}

	// Parse custom message
	if msg := query.Get("message"); msg != "" {
		config.Message = msg
	}

	// Parse content type
	if ct := query.Get("contentType"); ct != "" {
		config.ContentType = ct
	}

	// Parse WebSocket interval
	if wsInterval := query.Get("wsInterval"); wsInterval != "" {
		config.WSInterval = wsInterval
	}

	// Parse SSE interval
	if sseInterval := query.Get("sseInterval"); sseInterval != "" {
		config.SSEInterval = sseInterval
	}

	return config
}

// parseResponseCode parses response code from string, handling "random" case
func parseResponseCode(code string) int {
	if code == "random" {
		return getRandomResponseCode()
	}

	if parsed, err := strconv.Atoi(code); err == nil {
		return parsed
	}

	return DefaultResponseCode
}

// applyDelay applies the configured response delay
func applyDelay(responseTime string) {
	if responseTime == "random" {
		// Random delay between MinRandomDelayMs and MaxRandomDelayMs
		delayRange := MaxRandomDelayMs - MinRandomDelayMs
		delay := time.Duration(rand.Intn(delayRange)+MinRandomDelayMs) * time.Millisecond
		time.Sleep(delay)
		return
	}

	if duration, err := time.ParseDuration(responseTime); err == nil {
		time.Sleep(duration)
	}
}

// applyCORS sets Cross-Origin Resource Sharing headers
func applyCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// shouldFail determines if a request should fail based on failure rate
func shouldFail(failureRate float64) bool {
	return rand.Float64() < failureRate
}

// getRandomResponseCode returns a random HTTP status code
func getRandomResponseCode() int {
	codes := []int{200, 201, 202, 204, 301, 302, 400, 401, 403, 404, 500, 502, 503}
	return codes[rand.Intn(len(codes))]
}

// getRandomErrorCode returns a random error HTTP status code
func getRandomErrorCode() int {
	errorCodes := []int{400, 401, 403, 404, 429, 500, 502, 503, 504}
	return errorCodes[rand.Intn(len(errorCodes))]
}

// prettyJSON formats a value as indented JSON
func prettyJSON(v interface{}) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}

// getClientIP extracts the real client IP from request headers, handling proxies and load balancers
func getClientIP(r *http.Request) string {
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

// handleWebSocket godoc
//
//	@Summary		WebSocket endpoint for real-time messaging
//	@Description	Establishes a WebSocket connection and streams JSON messages at configurable intervals
//	@Tags			WebSocket
//	@Accept			json
//	@Produce		json
//	@Param			message		query	string	false	"Custom message content"		example(Hello WebSocket)
//	@Param			wsInterval	query	string	false	"Message interval (e.g., '2s')"	example(5s)
//	@Success		101			{object}	WebSocketMessage	"WebSocket connection established"
//	@Router			/ws [get]
func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	config := parseConfig(r)
	interval := parseWebSocketInterval(config.WSInterval)

	websocket.Handler(func(ws *websocket.Conn) {
		handleWebSocketConnection(ws, config, interval)
	}).ServeHTTP(w, r)
}

// parseWebSocketInterval parses the WebSocket interval from configuration
func parseWebSocketInterval(wsInterval string) time.Duration {
	if wsInterval == "" {
		return DefaultWSInterval
	}

	if parsed, err := time.ParseDuration(wsInterval); err == nil {
		return parsed
	}

	return DefaultWSInterval
}

// handleWebSocketConnection manages a single WebSocket connection
func handleWebSocketConnection(ws *websocket.Conn, config Config, interval time.Duration) {
	defer ws.Close()

	counter := 0
	for {
		counter++

		message := createWebSocketMessage(config, counter)
		if err := websocket.JSON.Send(ws, message); err != nil {
			log.Printf("WebSocket send error: %v", err)
			return
		}

		time.Sleep(interval)
	}
}

// createWebSocketMessage creates a WebSocket message structure
func createWebSocketMessage(config Config, counter int) map[string]interface{} {
	return map[string]interface{}{
		"message":   config.Message,
		"counter":   counter,
		"timestamp": time.Now().Format(time.RFC3339),
		"service":   ServiceName,
		"type":      "websocket",
	}
}

// handleSSE godoc
//
//	@Summary		Server-Sent Events endpoint
//	@Description	Streams Server-Sent Events with JSON data at configurable intervals
//	@Tags			SSE
//	@Accept			json
//	@Produce		text/event-stream
//	@Param			message		query	string	false	"Custom event message"			example(Hello SSE)
//	@Param			sseInterval	query	string	false	"Event interval (e.g., '1s')"	example(3s)
//	@Success		200			{object}	SSEEvent	"SSE stream established"
//	@Router			/sse [get]
//	@Router			/events [get]
func handleSSE(w http.ResponseWriter, r *http.Request) {
	config := parseConfig(r)
	interval := parseSSEInterval(config.SSEInterval)

	if !setupSSEHeaders(w) {
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	streamSSEEvents(w, r, flusher, config, interval)
}

// parseSSEInterval parses the SSE interval from configuration
func parseSSEInterval(sseInterval string) time.Duration {
	if sseInterval == "" {
		return DefaultSSEInterval
	}

	if parsed, err := time.ParseDuration(sseInterval); err == nil {
		return parsed
	}

	return DefaultSSEInterval
}

// setupSSEHeaders configures the necessary headers for SSE
func setupSSEHeaders(w http.ResponseWriter) bool {
	w.Header().Set(HeaderContentType, ContentTypeSSE)
	w.Header().Set(HeaderCacheControl, "no-cache")
	w.Header().Set("Connection", "keep-alive")
	applyCORS(w)
	return true
}

// streamSSEEvents handles the SSE event streaming loop
func streamSSEEvents(w http.ResponseWriter, r *http.Request, flusher http.Flusher, config Config, interval time.Duration) {
	ctx := r.Context()
	counter := 0
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("SSE client disconnected")
			return
		case <-ticker.C:
			counter++

			eventData := createSSEEventData(config, counter)
			sendSSEEvent(w, flusher, eventData, counter)
		}
	}
}

// createSSEEventData creates the data structure for SSE events
func createSSEEventData(config Config, counter int) map[string]interface{} {
	return map[string]interface{}{
		"message":   config.Message,
		"counter":   counter,
		"timestamp": time.Now().Format(time.RFC3339),
		"service":   ServiceName,
		"type":      "sse",
	}
}

// sendSSEEvent sends a single SSE event
func sendSSEEvent(w http.ResponseWriter, flusher http.Flusher, eventData map[string]interface{}, counter int) {
	jsonData, _ := json.Marshal(eventData)

	fmt.Fprintf(w, "id: %d\n", counter)
	fmt.Fprintf(w, "event: message\n")
	fmt.Fprintf(w, "data: %s\n\n", jsonData)

	flusher.Flush()
}

// handleTestPage godoc
//
//	@Summary		Interactive test page
//	@Description	Serves an HTML page for testing WebSocket and SSE functionality
//	@Tags			Testing
//	@Accept			json
//	@Produce		html
//	@Success		200	{string}	string	"HTML test page"
//	@Router			/test [get]
func handleTestPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(HeaderContentType, ContentTypeHTML)

	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>🤖 Dummy Responder - Test Page</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; max-width: 1200px; margin: 0 auto; padding: 20px; background: #f5f5f5; }
        .container { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-top: 20px; }
        .panel { background: white; border-radius: 8px; padding: 20px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .output { height: 300px; overflow-y: auto; border: 1px solid #ddd; padding: 10px; background: #f9f9f9; font-family: monospace; font-size: 12px; }
        .controls { margin-bottom: 15px; }
        .controls input, .controls button { margin: 5px; padding: 8px 12px; border: 1px solid #ddd; border-radius: 4px; }
        .controls button { background: #007bff; color: white; border: none; cursor: pointer; }
        .controls button:hover { background: #0056b3; }
        .controls button:disabled { background: #6c757d; cursor: not-allowed; }
        .status { padding: 8px; border-radius: 4px; margin: 10px 0; font-weight: bold; }
        .status.connected { background: #d4edda; color: #155724; }
        .status.disconnected { background: #f8d7da; color: #721c24; }
        .status.connecting { background: #fff3cd; color: #856404; }
    </style>
</head>
<body>
    <h1>🤖 Dummy Responder - Real-time Testing</h1>
    <p>Test WebSocket and Server-Sent Events functionality.</p>
    
    <div class="container">
        <div class="panel">
            <h2>🌐 WebSocket Test</h2>
            <div class="controls">
                <input type="text" id="wsMessage" placeholder="Message" value="Hello WebSocket">
                <input type="text" id="wsInterval" placeholder="Interval" value="2s">
                <button id="wsConnect">Connect</button>
                <button id="wsDisconnect" disabled>Disconnect</button>
            </div>
            <div id="wsStatus" class="status disconnected">Disconnected</div>
            <div id="wsOutput" class="output"></div>
        </div>
        
        <div class="panel">
            <h2>📡 Server-Sent Events Test</h2>
            <div class="controls">
                <input type="text" id="sseMessage" placeholder="Message" value="Hello SSE">
                <input type="text" id="sseInterval" placeholder="Interval" value="1s">
                <button id="sseConnect">Connect</button>
                <button id="sseDisconnect" disabled>Disconnect</button>
            </div>
            <div id="sseStatus" class="status disconnected">Disconnected</div>
            <div id="sseOutput" class="output"></div>
        </div>
    </div>

    <script>
        let ws = null, eventSource = null;

        document.getElementById('wsConnect').addEventListener('click', () => {
            const message = document.getElementById('wsMessage').value;
            const interval = document.getElementById('wsInterval').value;
            const wsUrl = ` + "`ws://localhost:8080/ws?message=${encodeURIComponent(message)}&wsInterval=${encodeURIComponent(interval)}`" + `;
            
            document.getElementById('wsStatus').textContent = 'Connecting...';
            document.getElementById('wsStatus').className = 'status connecting';
            
            ws = new WebSocket(wsUrl);
            ws.onopen = () => {
                document.getElementById('wsStatus').textContent = 'Connected';
                document.getElementById('wsStatus').className = 'status connected';
                document.getElementById('wsConnect').disabled = true;
                document.getElementById('wsDisconnect').disabled = false;
            };
            ws.onmessage = (event) => {
                const data = JSON.parse(event.data);
                document.getElementById('wsOutput').innerHTML += ` + "`<div>[${new Date().toLocaleTimeString()}] ${JSON.stringify(data)}</div>`" + `;
            };
            ws.onclose = () => {
                document.getElementById('wsStatus').textContent = 'Disconnected';
                document.getElementById('wsStatus').className = 'status disconnected';
                document.getElementById('wsConnect').disabled = false;
                document.getElementById('wsDisconnect').disabled = true;
            };
        });

        document.getElementById('wsDisconnect').addEventListener('click', () => {
            if (ws) ws.close();
        });

        document.getElementById('sseConnect').addEventListener('click', () => {
            const message = document.getElementById('sseMessage').value;
            const interval = document.getElementById('sseInterval').value;
            const sseUrl = ` + "`http://localhost:8080/sse?message=${encodeURIComponent(message)}&sseInterval=${encodeURIComponent(interval)}`" + `;
            
            document.getElementById('sseStatus').textContent = 'Connecting...';
            document.getElementById('sseStatus').className = 'status connecting';
            
            eventSource = new EventSource(sseUrl);
            eventSource.onopen = () => {
                document.getElementById('sseStatus').textContent = 'Connected';
                document.getElementById('sseStatus').className = 'status connected';
                document.getElementById('sseConnect').disabled = true;
                document.getElementById('sseDisconnect').disabled = false;
            };
            eventSource.onmessage = (event) => {
                const data = JSON.parse(event.data);
                document.getElementById('sseOutput').innerHTML += ` + "`<div>[${new Date().toLocaleTimeString()}] ${JSON.stringify(data)}</div>`" + `;
            };
            eventSource.onerror = () => {
                document.getElementById('sseStatus').textContent = 'Error';
                document.getElementById('sseStatus').className = 'status disconnected';
                document.getElementById('sseConnect').disabled = false;
                document.getElementById('sseDisconnect').disabled = true;
            };
        });

        document.getElementById('sseDisconnect').addEventListener('click', () => {
            if (eventSource) {
                eventSource.close();
                document.getElementById('sseStatus').textContent = 'Disconnected';
                document.getElementById('sseStatus').className = 'status disconnected';
                document.getElementById('sseConnect').disabled = false;
                document.getElementById('sseDisconnect').disabled = true;
            }
        });
    </script>
</body>
</html>`

	fmt.Fprint(w, html)
}
