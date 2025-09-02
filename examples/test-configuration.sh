#!/bin/bash
# test-configuration.sh
# 
# Comprehensive configuration testing script for Dummy Responder
# Tests all configuration methods and priority order

set -e

echo "🧪 Testing Dummy Responder Configuration System..."
echo "=================================================="

BINARY="./dummy-responder"
TEST_CONFIG="test-config.yml"
ORIGINAL_CONFIG_BACKUP=""

# Ensure binary exists
if [ ! -f "$BINARY" ]; then
    echo "❌ Binary '$BINARY' not found. Run 'make build' first."
    exit 1
fi

# Backup existing config if it exists
if [ -f "$TEST_CONFIG" ]; then
    ORIGINAL_CONFIG_BACKUP="${TEST_CONFIG}.backup.$(date +%s)"
    cp "$TEST_CONFIG" "$ORIGINAL_CONFIG_BACKUP"
    echo "📦 Backed up existing config to $ORIGINAL_CONFIG_BACKUP"
fi

cleanup() {
    echo "🧹 Cleaning up..."
    # Kill any running processes
    pkill -f dummy-responder || true
    sleep 1
    
    # Remove test config
    rm -f "$TEST_CONFIG"
    
    # Restore original config if it existed
    if [ -n "$ORIGINAL_CONFIG_BACKUP" ] && [ -f "$ORIGINAL_CONFIG_BACKUP" ]; then
        mv "$ORIGINAL_CONFIG_BACKUP" "$TEST_CONFIG"
        echo "🔄 Restored original config file"
    fi
}

trap cleanup EXIT

wait_for_service() {
    local port=$1
    local max_attempts=10
    local attempt=1
    
    while [ $attempt -le $max_attempts ]; do
        if curl -s "http://localhost:${port}/health" > /dev/null 2>&1; then
            return 0
        fi
        echo "  ⏳ Waiting for service on port $port (attempt $attempt/$max_attempts)..."
        sleep 1
        ((attempt++))
    done
    
    echo "❌ Service did not start on port $port within $max_attempts seconds"
    return 1
}

test_config_generation() {
    echo ""
    echo "📄 Test 1: Config file generation"
    echo "--------------------------------"
    
    # Test config generation
    $BINARY -gen-config -config "$TEST_CONFIG"
    
    if [ -f "$TEST_CONFIG" ]; then
        echo "✅ Config file generated successfully"
        
        # Verify it contains expected sections
        if grep -q "server:" "$TEST_CONFIG" && \
           grep -q "defaults:" "$TEST_CONFIG" && \
           grep -q "websocket:" "$TEST_CONFIG" && \
           grep -q "sse:" "$TEST_CONFIG" && \
           grep -q "logging:" "$TEST_CONFIG"; then
            echo "✅ Config file contains all expected sections"
        else
            echo "❌ Config file missing required sections"
            return 1
        fi
    else
        echo "❌ Config file generation failed"
        return 1
    fi
}

test_config_file_loading() {
    echo ""
    echo "📄 Test 2: Config file loading"
    echo "------------------------------"
    
    # Start service with config file
    timeout 5s $BINARY -config "$TEST_CONFIG" &
    local pid=$!
    
    if wait_for_service 8080; then
        # Check if config endpoint returns expected values
        local config_response=$(curl -s http://localhost:8080/config)
        local port=$(echo "$config_response" | jq -r '.server.port')
        
        if [ "$port" = "8080" ]; then
            echo "✅ Config file loaded correctly (port: $port)"
        else
            echo "❌ Config file loading failed (expected port 8080, got: $port)"
            kill $pid 2>/dev/null || true
            return 1
        fi
    else
        echo "❌ Service failed to start with config file"
        kill $pid 2>/dev/null || true
        return 1
    fi
    
    kill $pid 2>/dev/null || true
    sleep 1
}

test_env_override() {
    echo ""
    echo "🌍 Test 3: Environment variable override"
    echo "---------------------------------------"
    
    # Start service with environment variable override
    PORT=10090 timeout 5s $BINARY -config "$TEST_CONFIG" &
    local pid=$!
    
    if wait_for_service 10090; then
        # Check if config endpoint shows environment override
        local config_response=$(curl -s http://localhost:10090/config)
        local port=$(echo "$config_response" | jq -r '.server.port')
        
        if [ "$port" = "10090" ]; then
            echo "✅ Environment variable override works (port: $port)"
        else
            echo "❌ Environment variable override failed (expected port 10090, got: $port)"
            kill $pid 2>/dev/null || true
            return 1
        fi
    else
        echo "❌ Service failed to start with environment override"
        kill $pid 2>/dev/null || true
        return 1
    fi
    
    kill $pid 2>/dev/null || true
    sleep 1
}

test_cli_override() {
    echo ""
    echo "🚩 Test 4: CLI flag override (highest priority)"
    echo "----------------------------------------------"
    
    # Start service with CLI flag override (should override both config and env)
    PORT=10090 timeout 5s $BINARY -config "$TEST_CONFIG" -port 10070 &
    local pid=$!
    
    if wait_for_service 10070; then
        # Check if config endpoint shows CLI override
        local config_response=$(curl -s http://localhost:10070/config)
        local port=$(echo "$config_response" | jq -r '.server.port')
        
        if [ "$port" = "10070" ]; then
            echo "✅ CLI flag override works (highest priority, port: $port)"
        else
            echo "❌ CLI flag override failed (expected port 10070, got: $port)"
            kill $pid 2>/dev/null || true
            return 1
        fi
    else
        echo "❌ Service failed to start with CLI override"
        kill $pid 2>/dev/null || true
        return 1
    fi
    
    kill $pid 2>/dev/null || true
    sleep 1
}

test_config_endpoint() {
    echo ""
    echo "🔍 Test 5: Config endpoint structure"
    echo "-----------------------------------"
    
    # Start service with defaults (use unique port to avoid conflicts)
    timeout 5s $BINARY -port 10060 &
    local pid=$!
    
    if wait_for_service 10060; then
        # Test config endpoint response structure
        local config_response=$(curl -s http://localhost:10060/config)
        
        # Check if all required sections are present
        if echo "$config_response" | jq -e '.server.port and .defaults.responseCode and .websocket.enabled and .sse.enabled and .logging.level' > /dev/null; then
            echo "✅ Config endpoint returns complete structure"
            
            # Show sample of the configuration
            echo "📊 Sample configuration data:"
            echo "$config_response" | jq '{
                server: {port: .server.port, host: .server.host}, 
                defaults: {responseCode: .defaults.responseCode, message: .defaults.message},
                websocket: {enabled: .websocket.enabled, maxClients: .websocket.maxClients},
                sse: {enabled: .sse.enabled, maxClients: .sse.maxClients},
                logging: {level: .logging.level, format: .logging.format}
            }'
        else
            echo "❌ Config endpoint missing required fields"
            echo "Response: $config_response"
            kill $pid 2>/dev/null || true
            return 1
        fi
    else
        echo "❌ Service failed to start for config endpoint test"
        kill $pid 2>/dev/null || true
        return 1
    fi
    
    kill $pid 2>/dev/null || true
    sleep 1
}

test_help_output() {
    echo ""
    echo "📖 Test 6: Help output and CLI options"
    echo "-------------------------------------"
    
    local help_output=$($BINARY -help 2>&1)
    
    if echo "$help_output" | grep -q "Configuration Priority" && \
       echo "$help_output" | grep -q "\-port" && \
       echo "$help_output" | grep -q "\-config" && \
       echo "$help_output" | grep -q "\-gen-config"; then
        echo "✅ Help output contains all expected options and priority information"
    else
        echo "❌ Help output missing expected content"
        echo "Help output:"
        echo "$help_output"
        return 1
    fi
}

# Run all tests
echo "Starting comprehensive configuration tests..."

test_config_generation
test_config_file_loading
test_env_override
test_cli_override
test_config_endpoint
test_help_output

echo ""
echo "🎉 All configuration tests passed!"
echo "================================="
echo ""
echo "💡 Summary of tested features:"
echo "  • Config file generation (-gen-config)"
echo "  • YAML config file loading"
echo "  • Environment variable override"
echo "  • CLI flag override (highest priority)"
echo "  • Configuration endpoint (/config)"
echo "  • Help documentation (-help)"
echo ""
echo "📖 For complete configuration documentation, see:"
echo "   website/docs/configuration.md"
echo ""
