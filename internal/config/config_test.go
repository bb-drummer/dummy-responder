package config

import (
	"os"
	"strings"
	"testing"

	"gitlab.bjoernbartels.earth/devops/dummy-responder/internal/types"
)

const (
	nilConfigError = "config returned nil"
)

func TestLoadDefaultConfig(t *testing.T) {
	config := LoadDefaultConfig()

	if config == nil {
		t.Fatal(nilConfigError)
	}

	// Test server settings
	if config.Server.Port != types.DefaultPort {
		t.Errorf("expected port %s, got %s", types.DefaultPort, config.Server.Port)
	}

	if config.Server.Host != "0.0.0.0" {
		t.Errorf("expected host 0.0.0.0, got %s", config.Server.Host)
	}

	if config.Server.ReadTimeout != 30 {
		t.Errorf("expected read timeout 30, got %d", config.Server.ReadTimeout)
	}

	if config.Server.WriteTimeout != 30 {
		t.Errorf("expected write timeout 30, got %d", config.Server.WriteTimeout)
	}

	// Test default settings
	if config.Defaults.ResponseCode != types.DefaultResponseCode {
		t.Errorf("expected response code %d, got %d", types.DefaultResponseCode, config.Defaults.ResponseCode)
	}

	if config.Defaults.Message != "Hello, World!" {
		t.Errorf("expected message 'Hello, World!', got %s", config.Defaults.Message)
	}

	if config.Defaults.ContentType != types.ContentTypePlain {
		t.Errorf("expected content type %s, got %s", types.ContentTypePlain, config.Defaults.ContentType)
	}

	// Test WebSocket settings
	if !config.WebSocket.Enabled {
		t.Error("expected WebSocket to be enabled")
	}

	if config.WebSocket.MessageDelay != "5s" {
		t.Errorf("expected WebSocket message delay 5s, got %s", config.WebSocket.MessageDelay)
	}

	// Test SSE settings
	if !config.SSE.Enabled {
		t.Error("expected SSE to be enabled")
	}

	if config.SSE.EventDelay != "3s" {
		t.Errorf("expected SSE event delay 3s, got %s", config.SSE.EventDelay)
	}
}

func TestLoadConfigFromFileValidFile(t *testing.T) {
	// Create a temporary config file
	content := `
server:
  port: "9090"
  host: "127.0.0.1"
defaults:
  responseCode: 201
  message: "Test Message"
websocket:
  enabled: false
sse:
  enabled: false
`
	tmpFile := createTempFile(t, "test-config-*.yml", content)
	defer os.Remove(tmpFile)

	config, err := LoadConfigFromFile(tmpFile)
	if err != nil {
		t.Fatalf("LoadConfigFromFile failed: %v", err)
	}

	if config.Server.Port != "9090" {
		t.Errorf("expected port 9090, got %s", config.Server.Port)
	}

	if config.Server.Host != "127.0.0.1" {
		t.Errorf("expected host 127.0.0.1, got %s", config.Server.Host)
	}

	if config.Defaults.ResponseCode != 201 {
		t.Errorf("expected response code 201, got %d", config.Defaults.ResponseCode)
	}

	if config.Defaults.Message != "Test Message" {
		t.Errorf("expected message 'Test Message', got %s", config.Defaults.Message)
	}
}

func TestLoadConfigFromFileNonexistentFile(t *testing.T) {
	config, err := LoadConfigFromFile("nonexistent.yml")
	if err != nil {
		t.Fatalf("expected no error for nonexistent file, got: %v", err)
	}
	if config == nil {
		t.Fatal(nilConfigError)
	}
	// Should return default config for nonexistent file
	if config.Server.Port != types.DefaultPort {
		t.Errorf("expected default port for nonexistent file")
	}
}

func TestLoadConfigFromFileInvalidYAML(t *testing.T) {
	// Create a temporary invalid config file
	content := `
invalid: yaml: content:
  - this is not valid
`
	tmpFile := createTempFile(t, "test-config-invalid-*.yml", content)
	defer os.Remove(tmpFile)

	_, err := LoadConfigFromFile(tmpFile)
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestLoadAndValidateConfig(t *testing.T) {
	t.Run("valid config", func(t *testing.T) {
		content := `
server:
  port: "7777"
`
		tmpFile := createTempFile(t, "test-config-load-*.yml", content)
		defer os.Remove(tmpFile)

		port := "8888"
		config, err := LoadAndValidateConfig(tmpFile, &port)
		if err != nil {
			t.Fatalf("LoadAndValidateConfig failed: %v", err)
		}

		if config == nil {
			t.Fatal(nilConfigError)
		}

		// CLI override should take precedence
		if config.Server.Port != "8888" {
			t.Errorf("expected port 8888 (CLI override), got %s", config.Server.Port)
		}
	})

	t.Run("nonexistent file", func(t *testing.T) {
		config, err := LoadAndValidateConfig("nonexistent-file.yml", nil)
		if err != nil {
			t.Fatalf("expected no error for nonexistent file, got: %v", err)
		}
		if config == nil {
			t.Fatal(nilConfigError)
		}
	})
}

func TestApplyCLIOverrides(t *testing.T) {
	config := LoadDefaultConfig()
	port := "9999"

	ApplyCLIOverrides(config, &port)

	if config.Server.Port != "9999" {
		t.Errorf("expected port 9999, got %s", config.Server.Port)
	}

	// Test with nil port
	ApplyCLIOverrides(config, nil)
	// Port should remain unchanged
	if config.Server.Port != "9999" {
		t.Errorf("port should remain unchanged when nil pointer passed")
	}
}

func TestValidateConfig(t *testing.T) {
	t.Run("valid config", func(t *testing.T) {
		config := LoadDefaultConfig()
		if err := ValidateConfig(config); err != nil {
			t.Errorf("valid config should not return error: %v", err)
		}
	})

	t.Run("empty port", func(t *testing.T) {
		config := LoadDefaultConfig()
		config.Server.Port = ""
		if err := ValidateConfig(config); err == nil {
			t.Error("expected error for empty port")
		}
	})

	t.Run("invalid max connections", func(t *testing.T) {
		config := LoadDefaultConfig()
		config.Server.MaxConnections = -1
		if err := ValidateConfig(config); err == nil {
			t.Error("expected error for negative max connections")
		}
	})

	t.Run("invalid failure rate", func(t *testing.T) {
		config := LoadDefaultConfig()
		config.Defaults.FailureRate = 1.5
		if err := ValidateConfig(config); err == nil {
			t.Error("expected error for failure rate > 1")
		}

		config.Defaults.FailureRate = -0.1
		if err := ValidateConfig(config); err == nil {
			t.Error("expected error for negative failure rate")
		}
	})
}

func TestFileExists(t *testing.T) {
	// Test existing file
	tmpFile := createTempFile(t, "test-exists-*.tmp", "content")
	defer os.Remove(tmpFile)

	if !FileExists(tmpFile) {
		t.Error("FileExists should return true for existing file")
	}

	// Test nonexistent file
	if FileExists("definitely-does-not-exist.tmp") {
		t.Error("FileExists should return false for nonexistent file")
	}
}

func TestGenerateExampleConfig(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test-generate-*.yml")
	if err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	if err := GenerateExampleConfig(tmpFile.Name()); err != nil {
		t.Fatalf("GenerateExampleConfig failed: %v", err)
	}

	// Verify file was created and has content
	data, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("failed to read generated config: %v", err)
	}

	content := string(data)
	if len(content) == 0 {
		t.Error("generated config file is empty")
	}

	// Should contain header comment
	if !strings.Contains(content, "# Dummy Responder Configuration File") {
		t.Error("generated config should contain header comment")
	}

	// Should contain YAML content
	if !strings.Contains(content, "server:") {
		t.Error("generated config should contain server section")
	}
}

// Helper function to create temporary files
func createTempFile(t *testing.T, pattern, content string) string {
	t.Helper()
	tmpFile, err := os.CreateTemp("", pattern)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	return tmpFile.Name()
}

func TestLoadConfig(t *testing.T) {
	t.Run("loads default config when no file specified", func(t *testing.T) {
		config, err := LoadConfigFromFile("")
		if err != nil {
			t.Fatal(err)
		}

		// Should be default config
		if config.Server.Port != types.DefaultPort {
			t.Errorf("expected default port %s, got %s", types.DefaultPort, config.Server.Port)
		}
	})

	t.Run("loads from file when specified", func(t *testing.T) {
		// Create a temporary config file
		content := `
server:
  port: "7777"
`
		tmpFile, err := os.CreateTemp("", "test-config-load-*.yml")
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(tmpFile.Name())

		if _, err := tmpFile.WriteString(content); err != nil {
			t.Fatal(err)
		}
		tmpFile.Close()

		config, err := LoadConfigFromFile(tmpFile.Name())
		if err != nil {
			t.Fatal(err)
		}

		if config.Server.Port != "7777" {
			t.Errorf("expected port 7777, got %s", config.Server.Port)
		}
	})

	t.Run("falls back to default when file load fails", func(t *testing.T) {
		config, err := LoadConfigFromFile("nonexistent-file.yml")
		if err != nil {
			t.Fatal("LoadConfig returned nil")
		}

		// Should fall back to default config
		if config.Server.Port != types.DefaultPort {
			t.Errorf("expected default port %s, got %s", types.DefaultPort, config.Server.Port)
		}
	})
}

func TestApplyEnvironmentOverrides(t *testing.T) {
	tests := []struct {
		name     string
		envKey   string
		envValue string
		check    func(*types.ServerConfig) bool
		cleanup  func()
	}{
		{
			name:     "PORT override",
			envKey:   "PORT",
			envValue: "3000",
			check: func(config *types.ServerConfig) bool {
				return config.Server.Port == "3000"
			},
			cleanup: func() { os.Unsetenv("PORT") },
		},
		{
			name:     "HOST override",
			envKey:   "HOST",
			envValue: "localhost",
			check: func(config *types.ServerConfig) bool {
				return config.Server.Host == "localhost"
			},
			cleanup: func() { os.Unsetenv("HOST") },
		},
		{
			name:     "LOG_LEVEL override",
			envKey:   "LOG_LEVEL",
			envValue: "DEBUG",
			check: func(config *types.ServerConfig) bool {
				return config.Logging.Level == "DEBUG"
			},
			cleanup: func() { os.Unsetenv("LOG_LEVEL") },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer tt.cleanup()

			os.Setenv(tt.envKey, tt.envValue)
			config := LoadDefaultConfig()
			ApplyEnvironmentOverrides(config)

			if !tt.check(config) {
				t.Errorf("environment override for %s failed", tt.envKey)
			}
		})
	}
}
