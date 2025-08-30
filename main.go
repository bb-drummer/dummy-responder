package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/net/websocket"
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

type Config struct {
	ResponseCode int     `json:"responseCode"`
	FailureRate  float64 `json:"failureRate"`
	ResponseTime string  `json:"responseTime"`
	Message      string  `json:"message"`
	ContentType  string  `json:"contentType"`
	WSInterval   string  `json:"wsInterval"`
	SSEInterval  string  `json:"sseInterval"`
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
	http.HandleFunc("/ws", handleWebSocket)
	http.HandleFunc("/sse", handleSSE)
	http.HandleFunc("/events", handleSSE) // Alternative SSE endpoint
	http.HandleFunc("/test", handleTestPage)

	port := DefaultPort
	fmt.Printf("🤖 Dummy Responder starting on port %s\n", port)
	fmt.Printf("📖 Usage: http://localhost:%s/?responseCode=200&failureRate=0.1&responseTime=500ms\n", port)
	fmt.Printf("🔗 Example: http://localhost:%s/?responseCode=random&failureRate=0.2&responseTime=random\n", port)
	fmt.Printf("🌐 WebSocket: ws://localhost:%s/ws?wsInterval=2s&message=Hello\n", port)
	fmt.Printf("📡 SSE: http://localhost:%s/sse?sseInterval=1s&message=Event\n", port)
	fmt.Printf("🧪 Test Page: http://localhost:%s/test\n", port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(HeaderContentType, ContentTypeJSON)
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "healthy",
		"service":   ServiceName,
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
