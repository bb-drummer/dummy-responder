package websocket

import (
	"log"
	"net/http"
	"time"

	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/types"
	"golang.org/x/net/websocket"
)

// HandleWebSocket godoc
//
//	@Summary		WebSocket endpoint for real-time messaging
//	@Description	Establishes a WebSocket connection and streams JSON messages at configurable intervals
//	@Tags			WebSocket
//	@Accept			json
//	@Produce		json
//	@Param			message		query	string	false	"Custom message content"		example(Hello WebSocket)
//	@Param			wsInterval	query	string	false	"Message interval (e.g., '2s')"	example(5s)
//	@Success		101			{object}	types.WebSocketMessage	"WebSocket connection established"
//	@Router			/ws [get]
func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	config := parseConfig(r)
	interval := parseWebSocketInterval(config.WSInterval)

	websocket.Handler(func(ws *websocket.Conn) {
		handleWebSocketConnection(ws, config, interval)
	}).ServeHTTP(w, r)
}

// parseConfig extracts configuration from HTTP request query parameters
func parseConfig(r *http.Request) types.Config {
	query := r.URL.Query()

	config := types.Config{
		ResponseCode: types.DefaultResponseCode,
		FailureRate:  0.0,
		ResponseTime: "0ms",
		Message:      types.DefaultMessage,
		ContentType:  types.ContentTypeJSON,
		WSInterval:   types.DefaultWSInterval.String(),
		SSEInterval:  types.DefaultSSEInterval.String(),
	}

	if msg := query.Get("message"); msg != "" {
		config.Message = msg
	}

	if wsInterval := query.Get("wsInterval"); wsInterval != "" {
		config.WSInterval = wsInterval
	}

	return config
}

// parseWebSocketInterval parses the WebSocket interval from configuration
func parseWebSocketInterval(wsInterval string) time.Duration {
	if wsInterval == "" {
		return types.DefaultWSInterval
	}

	if parsed, err := time.ParseDuration(wsInterval); err == nil {
		return parsed
	}

	return types.DefaultWSInterval
}

// handleWebSocketConnection manages a single WebSocket connection
func handleWebSocketConnection(ws *websocket.Conn, config types.Config, interval time.Duration) {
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
func createWebSocketMessage(config types.Config, counter int) map[string]interface{} {
	return map[string]interface{}{
		"message":   config.Message,
		"counter":   counter,
		"timestamp": time.Now().Format(time.RFC3339),
		"service":   types.ServiceName,
		"type":      "websocket",
	}
}
