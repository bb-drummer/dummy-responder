package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/types"
	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/utils"
)

// HandleHealth godoc
//
//	@Summary		Health check endpoint
//	@Description	Returns the service health status
//	@Tags			Health
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	types.HealthResponse
//	@Router			/health [get]
func HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(types.HeaderContentType, types.ContentTypeJSON)
	utils.ApplyCORS(w)
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "healthy",
		"service":   types.ServiceName,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// HandleConfigEndpoint godoc
//
//	@Summary		Get current configuration
//	@Description	Returns the current server configuration in JSON format
//	@Tags			Config
//	@Produce		json
//	@Success		200	{object}	types.ServerConfig	"Current configuration"
//	@Router			/config [get]
func HandleConfigEndpoint(w http.ResponseWriter, r *http.Request, config *types.ServerConfig) {
	w.Header().Set(types.HeaderContentType, types.ContentTypeJSON)
	w.Header().Set(types.HeaderCacheControl, "no-cache")
	utils.ApplyCORS(w)

	if err := json.NewEncoder(w).Encode(config); err != nil {
		http.Error(w, "Failed to encode configuration", http.StatusInternalServerError)
		return
	}
}

// HandleRequest godoc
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
//	@Success		200				{object}	types.Response	"Successful response"
//	@Success		400				{object}	types.Response	"Bad request (if configured)"
//	@Success		404				{object}	types.Response	"Not found (if configured)"
//	@Success		500				{object}	types.Response	"Server error (if configured)"
//	@Router			/ [get]
//	@Router			/ [post]
//	@Router			/ [put]
//	@Router			/ [delete]
func HandleRequest(w http.ResponseWriter, r *http.Request) {
	config := parseConfig(r)

	utils.ApplyDelay(config.ResponseTime)

	if utils.ShouldFail(config.FailureRate) {
		config.ResponseCode = utils.GetRandomErrorCode()
	}

	response := buildResponse(r, config)
	sendResponse(w, response, config)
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

	if code := query.Get("responseCode"); code != "" {
		config.ResponseCode = utils.ParseResponseCode(code)
	}

	if rate := query.Get("failureRate"); rate != "" {
		if parsed, err := strconv.ParseFloat(rate, 64); err == nil {
			config.FailureRate = parsed
		}
	}

	if responseTime := query.Get("responseTime"); responseTime != "" {
		config.ResponseTime = responseTime
	}

	if msg := query.Get("message"); msg != "" {
		config.Message = msg
	}

	if ct := query.Get("contentType"); ct != "" {
		config.ContentType = ct
	}

	if wsInterval := query.Get("wsInterval"); wsInterval != "" {
		config.WSInterval = wsInterval
	}

	if sseInterval := query.Get("sseInterval"); sseInterval != "" {
		config.SSEInterval = sseInterval
	}

	return config
}

// buildResponse creates the standard response structure
func buildResponse(r *http.Request, config types.Config) types.Response {
	return types.Response{
		Message: config.Message,
		RequestInfo: map[string]string{
			"method":        r.Method,
			"path":          r.URL.Path,
			"userAgent":     r.UserAgent(),
			"clientIP":      utils.GetClientIP(r),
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
func sendResponse(w http.ResponseWriter, response types.Response, config types.Config) {
	responseCode := config.ResponseCode
	if responseCode == 0 {
		responseCode = types.DefaultResponseCode
	}

	contentType := config.ContentType
	if contentType == "" {
		contentType = types.ContentTypeJSON
	}

	utils.ApplyCORS(w)
	w.Header().Set(types.HeaderContentType, contentType)
	w.Header().Set("X-Dummy-Responder", "true")
	w.WriteHeader(responseCode)

	switch contentType {
	case types.ContentTypeJSON:
		json.NewEncoder(w).Encode(response)
	case types.ContentTypePlain:
		fmt.Fprintf(w, "Dummy Response: %s (Code: %d)", response.Message, responseCode)
	case types.ContentTypeHTML:
		sendHTMLResponse(w, response, responseCode)
	default:
		json.NewEncoder(w).Encode(response)
	}
}

// sendHTMLResponse sends an HTML formatted response
func sendHTMLResponse(w http.ResponseWriter, response types.Response, responseCode int) {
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
	`, response.Message, responseCode, response.Timestamp.Format(time.RFC3339), utils.PrettyJSON(response))
}
