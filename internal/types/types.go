package types

import "time"

// ServerConfig represents the overall server configuration
type ServerConfig struct {
	Server    ServerSettings    `yaml:"server" json:"server" description:"Server configuration"`
	HTTPS     HTTPS             `yaml:"https" json:"https" description:"HTTPS configuration"`
	Defaults  DefaultSettings   `yaml:"defaults" json:"defaults" description:"Default response settings"`
	WebSocket WebSocketSettings `yaml:"websocket" json:"websocket" description:"WebSocket configuration"`
	SSE       SSESettings       `yaml:"sse" json:"sse" description:"Server-Sent Events configuration"`
	Logging   LoggingSettings   `yaml:"logging" json:"logging" description:"Logging configuration"`
}

// HTTPS settings for enabling HTTPS
type HTTPS struct {
	Enabled  bool   `yaml:"enabled" json:"enabled" example:"false" description:"Enable HTTPS"`
	CertFile string `yaml:"certFile" json:"certFile" example:"./certs/cert.pem" description:"Path to the TLS certificate file"`
	KeyFile  string `yaml:"keyFile" json:"keyFile" example:"./certs/key.pem" description:"Path to the TLS key file"`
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

// RequestInfo represents comprehensive information about the incoming request
type RequestInfo struct {
	Method        string                 `json:"method" example:"GET" description:"HTTP method"`
	Path          string                 `json:"path" example:"/api/test" description:"Request path"`
	UserAgent     string                 `json:"userAgent" example:"curl/7.68.0" description:"User agent string"`
	ClientIP      string                 `json:"clientIP" example:"192.168.1.100" description:"Client IP address"`
	RemoteAddr    string                 `json:"remoteAddr" example:"192.168.1.100:12345" description:"Remote address"`
	Query         string                 `json:"query" example:"param1=value1&param2=value2" description:"Query string"`
	XForwardedFor string                 `json:"xForwardedFor" example:"203.0.113.1" description:"X-Forwarded-For header"`
	XRealIP       string                 `json:"xRealIP" example:"203.0.113.1" description:"X-Real-IP header"`
	Host          string                 `json:"host" example:"api.example.com" description:"Host header"`
	Headers       map[string]interface{} `json:"headers" description:"All request headers"`
	Body          interface{}            `json:"body" description:"Request body (parsed as JSON if valid, otherwise as string)"`
	ContentLength int64                  `json:"contentLength" example:"1024" description:"Content length in bytes"`
	ContentType   string                 `json:"contentType" example:"application/json" description:"Request content type"`
}

// Response represents the standard HTTP response format
type Response struct {
	Message     string      `json:"message" example:"Hello World" description:"Response message"`
	RequestInfo RequestInfo `json:"requestInfo" description:"Comprehensive information about the request"`
	Timestamp   time.Time   `json:"timestamp" example:"2025-08-30T09:17:30Z" description:"Response timestamp"`
	Config      Config      `json:"config" description:"Configuration used for this response"`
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
