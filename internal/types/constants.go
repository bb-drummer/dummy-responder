package types

import "time"

// HTTP Content Types and Headers
const (
	ContentTypeJSON    = "application/json"
	ContentTypePlain   = "text/plain"
	ContentTypeHTML    = "text/html"
	ContentTypeSSE     = "text/event-stream"
	HeaderContentType  = "Content-Type"
	HeaderCacheControl = "Cache-Control"
)

// Service configuration
const (
	ServiceName         = "dummy-responder"
	DefaultPort         = "8080"
	DefaultResponseCode = 200
	DefaultMessage      = "OK"
	DefaultWSInterval   = 5 * time.Second
	DefaultSSEInterval  = 3 * time.Second
	DefaultConfigFile   = "config.yml"
)

// Random delay constraints
const (
	MinRandomDelayMs = 50
	MaxRandomDelayMs = 2000
)
