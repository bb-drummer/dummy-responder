package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/types"
	"gopkg.in/yaml.v3"
)

// LoadDefaultConfig returns a default configuration
func LoadDefaultConfig() *types.ServerConfig {
	return &types.ServerConfig{
		Server: types.ServerSettings{
			Port:            types.DefaultPort,
			Host:            "0.0.0.0",
			ReadTimeout:     30,
			WriteTimeout:    30,
			MaxConnections:  1000,
			EnableProfiling: false,
		},
		HTTPS: types.HTTPS{
			Enabled:  false,
			CertFile: "./certs/cert.pem",
			KeyFile:  "./certs/key.pem",
		},
		Defaults: types.DefaultSettings{
			ResponseCode: types.DefaultResponseCode,
			Message:      "Hello, World!",
			ContentType:  types.ContentTypePlain,
			Delay:        "0s",
			FailureRate:  0.0,
			FailureCode:  500,
		},
		WebSocket: types.WebSocketSettings{
			Enabled:         true,
			MessageDelay:    "5s",
			MaxClients:      100,
			PingInterval:    "30s",
			EnableEcho:      true,
			EnableBroadcast: true,
		},
		SSE: types.SSESettings{
			Enabled:      true,
			EventDelay:   "3s",
			MaxClients:   100,
			KeepAlive:    "30s",
			EnableEvents: true,
		},
		Logging: types.LoggingSettings{
			Level:       "INFO",
			Format:      "text",
			Timestamp:   true,
			RequestLog:  true,
			ColorOutput: true,
		},
	}
}

// LoadConfigFromFile loads configuration from a YAML file
func LoadConfigFromFile(filename string) (*types.ServerConfig, error) {
	config := LoadDefaultConfig()

	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return config, nil
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", filename, err)
	}

	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", filename, err)
	}

	log.Printf("✅ Configuration loaded from %s", filename)
	return config, nil
}

// ApplyEnvironmentOverrides applies environment variable overrides to config
func ApplyEnvironmentOverrides(config *types.ServerConfig) {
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

// ApplyCLIOverrides applies command-line flag overrides to config
func ApplyCLIOverrides(config *types.ServerConfig, port *string) {
	if port != nil && *port != "" {
		config.Server.Port = *port
	}
}

// ValidateConfig validates the configuration
func ValidateConfig(config *types.ServerConfig) error {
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

// FileExists checks if a file exists
func FileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}

// GenerateExampleConfig generates an example configuration file
func GenerateExampleConfig(filename string) error {
	config := LoadDefaultConfig()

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

// LoadAndValidateConfig loads configuration from file and applies overrides
func LoadAndValidateConfig(configFile string, port *string) (*types.ServerConfig, error) {
	config, err := LoadConfigFromFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	ApplyEnvironmentOverrides(config)
	ApplyCLIOverrides(config, port)

	if err := ValidateConfig(config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}
