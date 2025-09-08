// Package main Dummy Responder Service
//
// A lightweight HTTP service for testing and development with WebSocket and SSE support.
// Perfect for mocking APIs, simulating network conditions, and testing real-time communication.
//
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
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	httpSwagger "github.com/swaggo/http-swagger"

	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/config"
	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/handlers"
	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/sse"
	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/types"
	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/websocket"

	_ "gitlab.bjoernbartels.earth/devops/dummy-responder/docs" // This line is necessary for go-swagger to find your docs!
)

const VERSION = "<VERSION>"

// main starts the dummy responder HTTP service with configurable behavior.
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
func parseCommandLineAndConfig() (*types.ServerConfig, bool) {
	var (
		port       = flag.String("port", "", "Port to listen on (overrides config file and environment)")
		configFile = flag.String("config", types.DefaultConfigFile, "Path to configuration file")
		help       = flag.Bool("help", false, "Show help message")
		version    = flag.Bool("version", false, "Show version information")
		genConfig  = flag.Bool("gen-config", false, "Generate example configuration file")
	)

	flag.Usage = createUsageFunc()
	flag.Parse()

	if *version {
		fmt.Printf("%s\n", VERSION)
		return nil, true
	}

	if *help {
		flag.Usage()
		return nil, true
	}

	if *genConfig {
		if err := config.GenerateExampleConfig(*configFile); err != nil {
			log.Fatalf("❌ Failed to generate config file: %v", err)
		}
		fmt.Printf("✅ Example configuration file generated: %s\n", *configFile)
		fmt.Printf("💡 Edit the file and restart the service to use the new configuration\n")
		return nil, true
	}

	cfg, err := config.LoadAndValidateConfig(*configFile, port)
	if err != nil {
		log.Fatalf("❌ Configuration error: %v", err)
	}

	return cfg, false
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
		fmt.Fprintf(os.Stderr, "  3. Configuration file (%s)\n", types.DefaultConfigFile)
		fmt.Fprintf(os.Stderr, "  4. Built-in defaults\n")
		fmt.Fprintf(os.Stderr, "\nEnvironment Variables:\n")
		fmt.Fprintf(os.Stderr, "  PORT         Port to listen on (default: %s)\n", types.DefaultPort)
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

// setupRoutes configures all HTTP routes
func setupRoutes(config *types.ServerConfig) {
	http.HandleFunc("/", handlers.HandleRequest)
	http.HandleFunc("/health", handlers.HandleHealth)
	http.HandleFunc("/config", func(w http.ResponseWriter, r *http.Request) {
		handlers.HandleConfigEndpoint(w, r, config)
	})
	http.HandleFunc("/ws", websocket.HandleWebSocket)
	http.HandleFunc("/sse", sse.HandleSSE)
	http.HandleFunc("/events", sse.HandleSSE) // Alternative SSE endpoint
	http.HandleFunc("/test", handlers.HandleTestPage)

	// Swagger UI
	http.HandleFunc("/swagger/", httpSwagger.WrapHandler)
}

// printStartupInfo displays configuration and endpoint information
func printStartupInfo(config *types.ServerConfig) {
	var httpProtocol string = "http"
	if config.HTTPS.Enabled {
		httpProtocol = "https"
	}
	var wsProtocol string = "ws"
	if config.HTTPS.Enabled {
		wsProtocol = "wss"
	}

	fmt.Printf("🤖 Dummy Responder starting with configuration:\n")
	fmt.Printf("   📡 Server: %s:%s\n", config.Server.Host, config.Server.Port)
	fmt.Printf("   📝 Log level: %s\n", config.Logging.Level)
	fmt.Printf("   🔗 Max connections: %d\n", config.Server.MaxConnections)
	if config.HTTPS.Enabled {
		fmt.Printf("   🔒 HTTPS: Enabled (Cert: %s, Key: %s)\n", config.HTTPS.CertFile, config.HTTPS.KeyFile)
	} else {
		fmt.Printf("   🔒 HTTPS: Disabled\n")
	}
	fmt.Printf("   ⚙️  Defaults: Code=%d, Msg=\"%s\", Type=%s, Delay=%s, FailureRate=%.2f, FailureCode=%d\n",
		config.Defaults.ResponseCode, config.Defaults.Message, config.Defaults.ContentType,
		config.Defaults.Delay, config.Defaults.FailureRate, config.Defaults.FailureCode)
	fmt.Printf("   🌐 WebSocket: Enabled=%t, MsgDelay=%s, MaxClients=%d, PingInterval=%s, Echo=%t, Broadcast=%t\n",
		config.WebSocket.Enabled, config.WebSocket.MessageDelay,
		config.WebSocket.MaxClients, config.WebSocket.PingInterval,
		config.WebSocket.EnableEcho, config.WebSocket.EnableBroadcast)
	fmt.Printf("   📡 SSE: Enabled=%t, EventDelay=%s, MaxClients=%d, KeepAlive=%s, AutoEvents=%t\n",
		config.SSE.Enabled, config.SSE.EventDelay,
		config.SSE.MaxClients, config.SSE.KeepAlive, config.SSE.EnableEvents)
	fmt.Println()
	fmt.Printf("🚀 Server is running! Access the following endpoints:\n\n")

	fmt.Printf("📖 Usage: %s://localhost:%s/?responseCode=200&failureRate=0.1&responseTime=500ms\n", httpProtocol, config.Server.Port)
	fmt.Printf("🔗 Example: %s://localhost:%s/?responseCode=random&failureRate=0.2&responseTime=random\n", httpProtocol, config.Server.Port)
	fmt.Printf("🌐 WebSocket: %s://localhost:%s/ws?wsInterval=2s&message=Hello\n", wsProtocol, config.Server.Port)
	fmt.Printf("📡 SSE: %s://localhost:%s/sse?sseInterval=1s&message=Event\n", httpProtocol, config.Server.Port)
	fmt.Printf("🧪 Test Page: %s://localhost:%s/test\n", httpProtocol, config.Server.Port)
	fmt.Printf("📚 API Docs: %s://localhost:%s/swagger/\n", httpProtocol, config.Server.Port)
	fmt.Printf("⚙️  Config: %s://localhost:%s/config\n", httpProtocol, config.Server.Port)
}

// startServer starts the HTTP server with the given configuration
func startServer(config *types.ServerConfig) {
	serverAddr := ":" + config.Server.Port
	log.Printf("🚀 Starting server on %s", serverAddr)
	if config.HTTPS.Enabled {
		log.Printf("🔒 HTTPS enabled with cert: %s and key: %s", config.HTTPS.CertFile, config.HTTPS.KeyFile)
		log.Fatal(http.ListenAndServeTLS(serverAddr, config.HTTPS.CertFile, config.HTTPS.KeyFile, nil))
		return
	}
	// Default to HTTP if HTTPS is not enabled
	log.Fatal(http.ListenAndServe(serverAddr, nil))
}
