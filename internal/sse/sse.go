package sse

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/types"
	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/utils"
)

// HandleSSE godoc
//
//	@Summary		Server-Sent Events endpoint
//	@Description	Streams Server-Sent Events with JSON data at configurable intervals
//	@Tags			SSE
//	@Accept			json
//	@Produce		text/event-stream
//	@Param			message		query	string	false	"Custom event message"			example(Hello SSE)
//	@Param			sseInterval	query	string	false	"Event interval (e.g., '1s')"	example(3s)
//	@Success		200			{object}	types.SSEEvent	"SSE stream established"
//	@Router			/sse [get]
//	@Router			/events [get]
func HandleSSE(w http.ResponseWriter, r *http.Request) {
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

	if sseInterval := query.Get("sseInterval"); sseInterval != "" {
		config.SSEInterval = sseInterval
	}

	return config
}

// parseSSEInterval parses the SSE interval from configuration
func parseSSEInterval(sseInterval string) time.Duration {
	if sseInterval == "" {
		return types.DefaultSSEInterval
	}

	if parsed, err := time.ParseDuration(sseInterval); err == nil {
		return parsed
	}

	return types.DefaultSSEInterval
}

// setupSSEHeaders configures the necessary headers for SSE
func setupSSEHeaders(w http.ResponseWriter) bool {
	w.Header().Set(types.HeaderContentType, types.ContentTypeSSE)
	w.Header().Set(types.HeaderCacheControl, "no-cache")
	w.Header().Set("Connection", "keep-alive")
	utils.ApplyCORS(w)
	return true
}

// streamSSEEvents handles the SSE event streaming loop
func streamSSEEvents(w http.ResponseWriter, r *http.Request, flusher http.Flusher, config types.Config, interval time.Duration) {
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
func createSSEEventData(config types.Config, counter int) map[string]interface{} {
	return map[string]interface{}{
		"message":   config.Message,
		"counter":   counter,
		"timestamp": time.Now().Format(time.RFC3339),
		"service":   types.ServiceName,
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
