// Package main Dummy Responder Service
//
// A lightweight HTTP service for testing and development with WebSocket and SSE support.
// Perfect for mocking APIs, simulating network conditions, and testing real-time communication.
//
//	@title			Dummy Responder API
//	@version		1.0
//	@description	A configurable HTTP service for testing with WebSocket and SSE support
//	@termsOfService	http://swagger.io/terms/
//
//	@contact.name	API Support
//	@contact.url	https://github.com/your-org/dummy-responder
//	@contact.email	support@example.com
//
//	@license.name	MIT
//	@license.url	https://opensource.org/licenses/MIT
//
//	@host		localhost:8080
//	@basePath	/
//
//	@schemes	http ws
//
//	@tag.name			Health
//	@tag.description	Health check endpoints
//	@tag.name			HTTP
//	@tag.description	Configurable HTTP response endpoints
//	@tag.name			WebSocket
//	@tag.description	Real-time WebSocket messaging
//	@tag.name			SSE
//	@tag.description	Server-Sent Events streaming
//	@tag.name			Testing
//	@tag.description	Interactive testing pages
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	httpSwagger "github.com/swaggo/http-swagger"
	"golang.org/x/net/websocket"

	_ "gitlab.bjoernbartels.earth/devops/dummy-responder/docs" // This line is necessary for go-swagger to find your docs!
)

const (
	ContentTypeJSON     = "application/json"
	ContentTypePlain    = "text/plain"
	ContentTypeHTML     = "text/html"
	ContentTypeSSE      = "text/event-stream"
	HeaderContentType   = "Content-Type"
	ServiceName         = "dummy-responder"
	DefaultPort         = "8080"
	DefaultResponseCode = 200
	DefaultMessage      = "OK"
	DefaultWSInterval   = 5 * time.Second
	DefaultSSEInterval  = 3 * time.Second
)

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

func main() {
	http.HandleFunc("/", handleRequest)
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/ws", handleWebSocket)
	http.HandleFunc("/sse", handleSSE)
	http.HandleFunc("/events", handleSSE) // Alternative SSE endpoint
	http.HandleFunc("/test", handleTestPage)

	// Swagger UI
	http.HandleFunc("/swagger/", httpSwagger.WrapHandler)

	port := DefaultPort
	fmt.Printf("🤖 Dummy Responder starting on port %s\n", port)
	fmt.Printf("📖 Usage: http://localhost:%s/?responseCode=200&failureRate=0.1&responseTime=500ms\n", port)
	fmt.Printf("🔗 Example: http://localhost:%s/?responseCode=random&failureRate=0.2&responseTime=random\n", port)
	fmt.Printf("🌐 WebSocket: ws://localhost:%s/ws?wsInterval=2s&message=Hello\n", port)
	fmt.Printf("📡 SSE: http://localhost:%s/sse?sseInterval=1s&message=Event\n", port)
	fmt.Printf("🧪 Test Page: http://localhost:%s/test\n", port)
	fmt.Printf("📚 API Docs: http://localhost:%s/swagger/\n", port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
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
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "healthy",
		"service":   ServiceName,
		"timestamp": time.Now().Format(time.RFC3339),
	})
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
		WSInterval:   DefaultWSInterval.String(),
		SSEInterval:  DefaultSSEInterval.String(),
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

	// Parse WebSocket interval
	interval := DefaultWSInterval
	if config.WSInterval != "" {
		if parsed, err := time.ParseDuration(config.WSInterval); err == nil {
			interval = parsed
		}
	}

	// WebSocket handler
	websocket.Handler(func(ws *websocket.Conn) {
		defer ws.Close()

		counter := 0
		for {
			counter++

			// Create WebSocket message
			message := map[string]interface{}{
				"message":   config.Message,
				"counter":   counter,
				"timestamp": time.Now().Format(time.RFC3339),
				"service":   ServiceName,
				"type":      "websocket",
			}

			// Send JSON message
			if err := websocket.JSON.Send(ws, message); err != nil {
				log.Printf("WebSocket send error: %v", err)
				return
			}

			time.Sleep(interval)
		}
	}).ServeHTTP(w, r)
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

	// Parse SSE interval
	interval := DefaultSSEInterval
	if config.SSEInterval != "" {
		if parsed, err := time.ParseDuration(config.SSEInterval); err == nil {
			interval = parsed
		}
	}

	// Set SSE headers
	w.Header().Set(HeaderContentType, ContentTypeSSE)
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Cache-Control")

	// Get the flusher
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	// Create a channel to handle client disconnection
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

			// Create SSE event data
			eventData := map[string]interface{}{
				"message":   config.Message,
				"counter":   counter,
				"timestamp": time.Now().Format(time.RFC3339),
				"service":   ServiceName,
				"type":      "sse",
			}

			jsonData, _ := json.Marshal(eventData)

			// Send SSE event
			fmt.Fprintf(w, "id: %d\n", counter)
			fmt.Fprintf(w, "event: message\n")
			fmt.Fprintf(w, "data: %s\n\n", jsonData)

			flusher.Flush()
		}
	}
}

func init() {
	// rand.Seed is deprecated in Go 1.20+, no need to seed anymore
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
