# Project Structure

This document explains the refactored project structure for the Dummy Responder Service.

## Overview

The project has been refactored from a single large `main.go` file into a well-organized modular structure following Go best practices.

## Directory Structure

```
dummy-responder/
├── cmd/
│   └── dummy-responder/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── handlers/
│   │   ├── http.go              # HTTP request handlers
│   │   └── test.go              # Test page handler
│   ├── sse/
│   │   └── sse.go               # Server-Sent Events handlers
│   ├── types/
│   │   ├── constants.go         # Constants and defaults
│   │   └── types.go             # Type definitions
│   ├── utils/
│   │   └── utils.go             # Utility functions
│   └── websocket/
│       └── websocket.go         # WebSocket handlers
├── docs/                        # Auto-generated Swagger documentation
├── examples/                    # Example scripts and configs
├── website/                     # VitePress documentation
├── Dockerfile                   # Docker build configuration
├── Makefile                     # Build and development tasks
├── go.mod                       # Go module definition
├── config.yml                   # Default configuration file
└── README.md                    # Main project documentation
```

## Package Organization

### `cmd/dummy-responder/`
Contains the application entry point (`main.go`) with:
- CLI flag parsing and validation
- Configuration loading and management
- HTTP route setup
- Server startup logic

### `internal/config/`
Handles all configuration-related functionality:
- Default configuration generation
- YAML file parsing
- Environment variable overrides
- CLI argument processing
- Configuration validation

### `internal/types/`
Defines all data structures and constants:
- **`constants.go`**: Service constants, defaults, and HTTP headers
- **`types.go`**: All struct definitions for configs, requests, and responses

### `internal/handlers/`
HTTP request handlers for the main API endpoints:
- **`http.go`**: Main HTTP endpoints (/, /health, /config)
- **`test.go`**: Interactive test page for WebSocket and SSE testing

### `internal/websocket/`
WebSocket functionality:
- WebSocket connection handling
- Message broadcasting
- Configuration parsing for WebSocket-specific parameters

### `internal/sse/`
Server-Sent Events functionality:
- SSE stream management
- Event formatting and sending
- Client connection lifecycle management

### `internal/utils/`
Utility functions used across the application:
- HTTP helper functions (CORS, client IP detection)
- Response formatting (JSON, HTML)
- Random number generation
- Delay and timing utilities

## Benefits of This Structure

1. **Modularity**: Each package has a single, well-defined responsibility
2. **Testability**: Individual packages can be unit tested in isolation
3. **Maintainability**: Easier to locate and modify specific functionality
4. **Reusability**: Internal packages can be imported and reused
5. **Go Conventions**: Follows standard Go project layout patterns
6. **Separation of Concerns**: Clear boundaries between different aspects of the application

## Building and Running

The refactored structure maintains full backward compatibility:

```bash
# Build the application
make build

# Run with default settings
./dummy-responder

# Run with custom port
./dummy-responder -port 9090

# Generate example configuration
./dummy-responder -gen-config

# View help
./dummy-responder -help
```

## Development Workflow

1. **Code Organization**: Place new functionality in the appropriate internal package
2. **Types**: Add new data structures to `internal/types/`
3. **Configuration**: Configuration changes go in `internal/config/`
4. **HTTP Handlers**: New endpoints should be added to `internal/handlers/`
5. **Testing**: Each package should have corresponding `*_test.go` files
6. **Documentation**: Update Swagger annotations and run `make docs`

## Migration Notes

- The original `main.go` has been backed up as `main.go.backup`
- All functionality remains exactly the same from a user perspective
- Docker builds and Makefile targets have been updated for the new structure
- Swagger documentation generation now points to the new entry point

This modular structure provides a solid foundation for future development while maintaining the simplicity and effectiveness of the original service.
